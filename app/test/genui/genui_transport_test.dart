import 'dart:convert';

import 'package:f_1ztrip/genui/genui_transport.dart';
import 'package:f_1ztrip/services/api_service.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:genui/genui.dart';

void main() {
  test('builds server text from trip search UI interaction', () {
    final transport = GenuiTransport(
      apiService: ApiService(),
      conversationId: 'conv-123',
    );
    addTearDown(transport.dispose);

    final interaction = jsonEncode({
      'version': 'v0.9',
      'action': {
        'name': 'submit_trip_search',
        'sourceComponentId': 'root',
        'surfaceId': 'trip_form',
        'timestamp': '2026-06-30T10:00:00.000',
        'context': {
          'fromCity': '北京',
          'toCity': '杭州',
          'date': '周五',
          'passengers': '3',
        },
      },
    });

    final body = transport.debugBuildRequestBody(
      ChatMessage.user('', parts: [UiInteractionPart.create(interaction)]),
    );

    expect(body['conversation_id'], 'conv-123');
    final messages = body['messages'] as List;
    final content = (messages.single as Map)['content'] as String;
    expect(content, contains('用户提交了旅行搜索表单'));
    expect(content, contains('北京'));
    expect(content, contains('杭州'));
    expect(content, contains('周五'));
    expect(content, contains('3'));
  });
}
