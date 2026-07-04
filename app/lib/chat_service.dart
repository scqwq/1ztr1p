import 'package:flutter/foundation.dart';
import 'package:f_1ztrip/logging/app_logger.dart';
import 'package:openai_dart/openai_dart.dart';

class ChatService {
  static final _log = AppLogger.forModule('Chat');

  final client = OpenAIClient(
    config: OpenAIConfig(baseUrl: "http://10.0.2.2:18080/v1"),
  );

  final ValueNotifier<bool> isLoading = ValueNotifier(false);

  Stream<String?> chat(String message) async* {
    isLoading.value = true;
    _log.info('Starting chat stream');
    try {
      final stream = client.chat.completions.createStream(
        ChatCompletionCreateRequest.fromJson({
          "model": "step-3.6",
          "messages": [
            {"role": "user", "content": message},
          ],
        }),
      );
      await for (final delta in stream.textDeltas()) {
        yield delta;
      }
      _log.info('Chat stream finished');
    } catch (e, stackTrace) {
      _log.severe('Chat stream failed', e, stackTrace);
      rethrow;
    } finally {
      isLoading.value = false;
    }
  }
}

