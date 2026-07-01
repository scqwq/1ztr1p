import 'package:flutter/foundation.dart';
import 'package:openai_dart/openai_dart.dart';

class ChatService {
  final client = OpenAIClient(
    config: OpenAIConfig(baseUrl: "http://10.0.2.2:18080/v1"),
  );

  final ValueNotifier<bool> isLoading = ValueNotifier(false);

  Stream<String?> chat(String message) async* {
    isLoading.value = true;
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
    } catch (e) {
      if (kDebugMode) {
        debugPrint('$e');
      }
      rethrow;
    } finally {
      isLoading.value = false;
    }
  }
}
