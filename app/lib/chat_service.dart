import 'package:openai_dart/openai_dart.dart';

class ChatService {
  final client = OpenAIClient(
    config: OpenAIConfig(baseUrl: "http://10.0.2.2:8080/v1"),
  );

  Stream<String?> chat(String message) async* {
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
      print(e);
    }
  }
}
