import 'dart:convert';

import 'package:f_1ztrip/services/api_error.dart';

class SseLineDecoder {
  final List<int> _buffer = [];

  Iterable<String> add(List<int> chunk) sync* {
    _buffer.addAll(chunk);
    var newlineIndex = _buffer.indexOf(10);
    while (newlineIndex >= 0) {
      final lineBytes = _buffer.sublist(0, newlineIndex);
      _buffer.removeRange(0, newlineIndex + 1);
      if (lineBytes.isNotEmpty && lineBytes.last == 13) {
        lineBytes.removeLast();
      }
      final line = utf8.decode(lineBytes).trim();
      if (line.isNotEmpty) {
        yield line;
      }
      newlineIndex = _buffer.indexOf(10);
    }
  }

  Iterable<String> close() sync* {
    final line = utf8.decode(_buffer).trim();
    _buffer.clear();
    if (line.isNotEmpty) {
      yield line;
    }
  }
}

String? sseDataFromLine(String line) {
  final trimmed = line.trim();
  if (!trimmed.startsWith('data:')) {
    return null;
  }
  return trimmed.substring(5).trim();
}

abstract class ChatSseEvent {
  const ChatSseEvent();
}

class ChatSseDone extends ChatSseEvent {
  const ChatSseDone();
}

class ChatSseDelta extends ChatSseEvent {
  final String? conversationId;
  final String? content;
  final List<ChatToolCallDelta> toolCalls;

  const ChatSseDelta({
    this.conversationId,
    this.content,
    this.toolCalls = const [],
  });
}

class ChatToolCallDelta {
  final String name;
  final String arguments;

  const ChatToolCallDelta({required this.name, required this.arguments});
}

ChatSseEvent? parseChatSseData(String data) {
  if (data == '[DONE]') {
    return const ChatSseDone();
  }

  final decoded = _decodeMap(data);
  final errcode = decoded['errcode'];
  if (errcode is int && errcode != 0) {
    throw ApiEnvelopeException(
      errcode: errcode,
      errmsg: decoded['errmsg'] as String? ?? 'request failed',
      data: decoded['data'],
    );
  }

  final choices = decoded['choices'] as List?;
  if (choices == null || choices.isEmpty) {
    return ChatSseDelta(conversationId: decoded['conversation_id'] as String?);
  }

  final firstChoice = choices.first;
  if (firstChoice is! Map<String, dynamic>) {
    throw const ChatStreamProtocolException('Invalid chat stream choice');
  }

  final delta = firstChoice['delta'];
  if (delta == null) {
    return ChatSseDelta(conversationId: decoded['conversation_id'] as String?);
  }
  if (delta is! Map<String, dynamic>) {
    throw const ChatStreamProtocolException('Invalid chat stream delta');
  }

  return ChatSseDelta(
    conversationId: decoded['conversation_id'] as String?,
    content: delta['content'] as String?,
    toolCalls: _parseToolCalls(delta['tool_calls']),
  );
}

Map<String, dynamic> _decodeMap(String data) {
  try {
    final decoded = jsonDecode(data);
    if (decoded is Map<String, dynamic>) {
      return decoded;
    }
  } on FormatException catch (error) {
    throw ChatStreamProtocolException(
      'Invalid chat stream JSON: ${error.message}',
    );
  }
  throw const ChatStreamProtocolException('Invalid chat stream event');
}

List<ChatToolCallDelta> _parseToolCalls(Object? value) {
  if (value is! List) {
    return const [];
  }

  final toolCalls = <ChatToolCallDelta>[];
  for (final item in value) {
    if (item is! Map<String, dynamic>) {
      continue;
    }
    final function = item['function'];
    if (function is! Map<String, dynamic>) {
      continue;
    }
    toolCalls.add(
      ChatToolCallDelta(
        name: function['name'] as String? ?? '',
        arguments: function['arguments'] as String? ?? '{}',
      ),
    );
  }
  return toolCalls;
}
