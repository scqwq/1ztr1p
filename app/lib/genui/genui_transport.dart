import 'dart:async';
import 'dart:convert';

import 'package:dio/dio.dart';
import 'package:genui/genui.dart';
import 'package:f_1ztrip/services/api_service.dart';
import 'package:f_1ztrip/services/api_error.dart';
import 'package:f_1ztrip/services/chat_sse_decoder.dart';
import 'package:f_1ztrip/genui/catalog_items.dart';
import 'package:f_1ztrip/genui/a2ui_helpers.dart';

class GenuiTransport {
  final ApiService _apiService;
  String? _conversationId;
  final void Function(String conversationId)? onConversationId;
  late final A2uiTransportAdapter _adapter;

  GenuiTransport({
    required ApiService apiService,
    String? conversationId,
    this.onConversationId,
  }) : _apiService = apiService,
       _conversationId = conversationId {
    _adapter = A2uiTransportAdapter(onSend: _handleSend);
  }

  A2uiTransportAdapter get adapter => _adapter;
  String? get conversationId => _conversationId;

  String _buildSystemPrompt() {
    final catalog = travelCatalog();
    final prompt = PromptBuilder.chat(
      catalog: catalog,
      systemPromptFragments: [
        'You are the 1zTrip travel assistant. Answer normal questions with concise text.',
        'When an interactive travel UI would help, emit A2UI v0.9 JSON messages in addition to concise text.',
        'For weather requests, create a WeatherCard.',
        'For train or ticket requests, create a TicketCard.',
        'For trip planning requests, create a TripSearchForm.',
        PromptFragments.requireAtLeastOneSubmitElement(),
        'Use the catalogId "com.1ztrip.travel_catalog" for createSurface messages.',
        'A surface must be created with createSurface first, then populated with updateComponents.',
        'Never put components inside createSurface.',
        'TripSearchForm includes its own submit action. The submitted payload contains fromCity, toCity, date, and passengers.',
      ],
    ).systemPromptJoined();

    return '''$prompt

Travel component examples:

Weather UI:
```json
{"version":"v0.9","createSurface":{"surfaceId":"weather_beijing","catalogId":"com.1ztrip.travel_catalog","sendDataModel":true}}
```
```json
{"version":"v0.9","updateComponents":{"surfaceId":"weather_beijing","components":[{"id":"root","component":"WeatherCard","city":"Beijing","temperature":"26 C","condition":"Sunny","humidity":"45%","wind":"NE 12 km/h","icon":"sunny"}]}}
```

Ticket UI:
```json
{"version":"v0.9","createSurface":{"surfaceId":"ticket_shanghai_hangzhou","catalogId":"com.1ztrip.travel_catalog","sendDataModel":true}}
```
```json
{"version":"v0.9","updateComponents":{"surfaceId":"ticket_shanghai_hangzhou","components":[{"id":"root","component":"TicketCard","trainNumber":"G7301","departure":"Shanghai Hongqiao","arrival":"Hangzhou East","departureTime":"08:00","arrivalTime":"08:45","duration":"45 min","price":"CNY 73","seatsAvailable":"Second class available"}]}}
```

Trip form UI:
```json
{"version":"v0.9","createSurface":{"surfaceId":"trip_form","catalogId":"com.1ztrip.travel_catalog","sendDataModel":true}}
```
```json
{"version":"v0.9","updateComponents":{"surfaceId":"trip_form","components":[{"id":"root","component":"TripSearchForm","fromCity":"","toCity":"","date":"","passengers":"1"}]}}
```

When the user taps the TripSearchForm submit button, the client sends a UI interaction action named "submit_trip_search" with context fields fromCity, toCity, date, and passengers. Treat that as the user's completed form and continue planning.
''';
  }

  Future<void> _handleSend(ChatMessage message) async {
    final body = debugBuildRequestBody(message);

    final response = await _apiService.dio.post<ResponseBody>(
      '/agent/v1/chat/completions/genui',
      data: body,
      options: Options(
        responseType: ResponseType.stream,
        headers: {'Accept': 'text/event-stream'},
      ),
    );

    final headerConvId = response.headers.value('X-Conversation-Id');
    if (headerConvId != null) {
      _conversationId = headerConvId;
      onConversationId?.call(headerConvId);
    }

    final stream = response.data?.stream;
    if (stream == null) {
      throw const ChatStreamProtocolException('Chat stream response is empty');
    }
    final decoder = SseLineDecoder();
    var sawDone = false;

    await for (final chunk in stream) {
      if (_handleStreamLines(decoder.add(chunk))) {
        sawDone = true;
        return;
      }
    }

    if (_handleStreamLines(decoder.close())) {
      sawDone = true;
    }
    if (!sawDone) {
      throw const ChatStreamProtocolException(
        'Chat stream closed before done marker',
      );
    }
  }

  Map<String, dynamic> debugBuildRequestBody(ChatMessage message) {
    return {
      'model': 'default',
      'stream': true,
      'use_tools': false,
      'messages': [
        {'role': 'user', 'content': _messageContentForServer(message)},
      ],
      'system_prompt': _buildSystemPrompt(),
      if (_conversationId != null) 'conversation_id': _conversationId,
    };
  }

  String _messageContentForServer(ChatMessage message) {
    final text = message.text.trim();
    final interactions = message.parts
        .whereType<DataPart>()
        .where((part) => part.mimeType == UiPartConstants.interactionMimeType)
        .map(_decodeUiInteractionPart)
        .whereType<Map<String, dynamic>>()
        .toList();

    if (interactions.isEmpty) {
      return text;
    }

    final interactionText = interactions.map(_describeUiInteraction).join('\n');
    if (text.isEmpty) {
      return interactionText;
    }
    return '$text\n\n$interactionText';
  }

  Map<String, dynamic>? _decodeUiInteractionPart(DataPart part) {
    try {
      final envelope = jsonDecode(utf8.decode(part.bytes));
      if (envelope is! Map<String, dynamic>) return null;
      final rawInteraction = envelope['interaction'];
      if (rawInteraction is! String) return null;
      final interaction = jsonDecode(rawInteraction);
      if (interaction is Map<String, dynamic>) {
        return interaction;
      }
    } catch (_) {
      return null;
    }
    return null;
  }

  String _describeUiInteraction(Map<String, dynamic> interaction) {
    final action = interaction['action'];
    if (action is Map<String, dynamic>) {
      final name = action['name'] as String? ?? 'unknown_action';
      final context = action['context'];
      final payload = const JsonEncoder.withIndent('  ').convert(context ?? {});
      if (name == 'submit_trip_search') {
        return '用户提交了旅行搜索表单：$payload';
      }
      return '用户触发了界面操作 $name：$payload';
    }

    final error = interaction['error'];
    if (error is Map<String, dynamic>) {
      return '客户端渲染 GenUI 时报告错误：${jsonEncode(error)}';
    }

    return '用户界面交互：${jsonEncode(interaction)}';
  }

  bool _handleStreamLines(Iterable<String> lines) {
    for (final line in lines) {
      final data = sseDataFromLine(line);
      if (data == null) {
        continue;
      }
      final event = parseChatSseData(data);
      if (event is ChatSseDone) {
        return true;
      }
      if (event is! ChatSseDelta) {
        continue;
      }

      final content = event.content;
      if (content != null && content.isNotEmpty) {
        _adapter.addChunk(content);
      }

      for (final toolCall in event.toolCalls) {
        _handleToolCall(toolCall.name, toolCall.arguments);
      }
    }
    return false;
  }

  void _handleToolCall(String name, String argsStr) {
    final message = a2uiMessageFromToolCall(name, argsStr);
    if (message != null) {
      _adapter.addMessage(message);
    }
  }

  void dispose() {
    _adapter.dispose();
  }
}
