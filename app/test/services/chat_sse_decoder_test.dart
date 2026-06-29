import 'package:flutter_test/flutter_test.dart';
import 'package:f_1ztrip/services/api_error.dart';
import 'package:f_1ztrip/services/chat_sse_decoder.dart';

void main() {
  test('parses OpenAI-compatible content delta', () {
    final event = parseChatSseData(
      '{"conversation_id":"conv-1","choices":[{"delta":{"content":"hello"}}]}',
    );

    expect(event, isA<ChatSseDelta>());
    final delta = event as ChatSseDelta;
    expect(delta.conversationId, 'conv-1');
    expect(delta.content, 'hello');
  });

  test('throws backend envelope errors from stream payloads', () {
    expect(
      () => parseChatSseData(
        '{"errcode":60001,"errmsg":"llm service error","data":null}',
      ),
      throwsA(
        isA<ApiEnvelopeException>()
            .having((error) => error.errcode, 'errcode', 60001)
            .having((error) => error.errmsg, 'errmsg', 'llm service error'),
      ),
    );
  });

  test('parses done marker', () {
    expect(parseChatSseData('[DONE]'), isA<ChatSseDone>());
  });

  test('throws protocol error for malformed JSON payloads', () {
    expect(
      () => parseChatSseData('{bad json'),
      throwsA(isA<ChatStreamProtocolException>()),
    );
  });

  test('decodes split SSE lines', () {
    final decoder = SseLineDecoder();

    expect(decoder.add('data: {"choices"'.codeUnits), isEmpty);
    expect(
      decoder.add(':[{"delta":{"content":"hi"}}]}\n\n'.codeUnits).toList(),
      ['data: {"choices":[{"delta":{"content":"hi"}}]}'],
    );
    expect(decoder.close(), isEmpty);
  });
}
