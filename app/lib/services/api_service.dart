import 'package:dio/dio.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:f_1ztrip/services/api_error.dart';
import 'package:f_1ztrip/services/chat_sse_decoder.dart';

class ApiService {
  static const _tokenKey = 'auth_token';
  static const _baseUrl = 'http://10.0.2.2:18080';

  late final Dio _dio;
  String? _token;

  Dio get dio => _dio;

  ApiService() {
    _dio = Dio(BaseOptions(baseUrl: _baseUrl));
    _dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) {
          if (_token != null) {
            options.headers['Authorization'] = 'Bearer $_token';
          }
          handler.next(options);
        },
      ),
    );
  }

  String? get token => _token;

  Future<void> loadToken() async {
    final prefs = await SharedPreferences.getInstance();
    _token = prefs.getString(_tokenKey);
  }

  Future<void> _saveToken(String token) async {
    _token = token;
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(_tokenKey, token);
  }

  Future<void> clearToken() async {
    _token = null;
    final prefs = await SharedPreferences.getInstance();
    await prefs.remove(_tokenKey);
  }

  bool get isAuthenticated => _token != null;

  Future<Map<String, dynamic>> register(
    String username,
    String password,
  ) async {
    final resp = await _dio.post(
      '/auth/register',
      data: {'username': username, 'password': password},
    );
    final data = resp.data['data'];
    await _saveToken(data['token']);
    return data;
  }

  Future<Map<String, dynamic>> login(String username, String password) async {
    final resp = await _dio.post(
      '/auth/login',
      data: {'username': username, 'password': password},
    );
    final data = resp.data['data'];
    await _saveToken(data['token']);
    return data;
  }

  Future<void> refresh() async {
    final resp = await _dio.post('/auth/refresh');
    final data = resp.data['data'];
    await _saveToken(data['token']);
  }

  Future<void> logout() async {
    try {
      await _dio.post('/auth/logout');
    } catch (_) {}
    await clearToken();
  }

  Future<List<dynamic>> listConversations({
    int page = 1,
    int pageSize = 20,
  }) async {
    final resp = await _dio.get(
      '/agent/conversations',
      queryParameters: {'page': page, 'page_size': pageSize},
    );
    return resp.data['data']['conversations'] ?? [];
  }

  Future<Map<String, dynamic>> getConversation(
    String conversationId, {
    int page = 1,
    int pageSize = 50,
  }) async {
    final resp = await _dio.get(
      '/agent/conversations/$conversationId',
      queryParameters: {'page': page, 'page_size': pageSize},
    );
    return resp.data['data'];
  }

  Future<void> deleteConversation(String conversationId) async {
    await _dio.delete('/agent/conversations/$conversationId');
  }

  Future<void> renameConversation(String conversationId, String title) async {
    await _dio.patch(
      '/agent/conversations/$conversationId',
      data: {'title': title},
    );
  }

  Stream<String> streamChat(
    String message, {
    String? conversationId,
    void Function(String conversationId)? onConversationId,
  }) async* {
    final messages = <Map<String, dynamic>>[
      {'role': 'user', 'content': message},
    ];
    final body = {
      'model': 'step-3.6',
      'stream': true,
      'messages': messages,
      'conversation_id': ?conversationId,
    };

    final response = await _dio.post<ResponseBody>(
      '/v1/chat/completions',
      data: body,
      options: Options(
        responseType: ResponseType.stream,
        headers: {'Accept': 'text/event-stream'},
      ),
    );

    final headerConvId = response.headers.value('X-Conversation-Id');
    if (headerConvId != null && onConversationId != null) {
      onConversationId(headerConvId);
    }

    final stream = response.data?.stream;
    if (stream == null) {
      throw const ChatStreamProtocolException('Chat stream response is empty');
    }
    final decoder = SseLineDecoder();
    bool convIdSent = (conversationId != null);
    var sawDone = false;

    await for (final chunk in stream) {
      for (final content in _handleChatStreamLines(
        decoder.add(chunk),
        onConversationId: onConversationId,
        convIdSent: () => convIdSent,
        markConvIdSent: () => convIdSent = true,
        markDone: () => sawDone = true,
      )) {
        yield content;
      }
    }

    for (final content in _handleChatStreamLines(
      decoder.close(),
      onConversationId: onConversationId,
      convIdSent: () => convIdSent,
      markConvIdSent: () => convIdSent = true,
      markDone: () => sawDone = true,
    )) {
      yield content;
    }

    if (!sawDone) {
      throw const ChatStreamProtocolException(
        'Chat stream closed before done marker',
      );
    }
  }

  Iterable<String> _handleChatStreamLines(
    Iterable<String> lines, {
    required void Function(String conversationId)? onConversationId,
    required bool Function() convIdSent,
    required void Function() markConvIdSent,
    required void Function() markDone,
  }) sync* {
    for (final line in lines) {
      final data = sseDataFromLine(line);
      if (data == null) {
        continue;
      }
      final event = parseChatSseData(data);
      if (event is ChatSseDone) {
        markDone();
        return;
      }
      if (event is! ChatSseDelta) {
        continue;
      }

      final convId = event.conversationId;
      if (!convIdSent() && convId != null && onConversationId != null) {
        onConversationId(convId);
        markConvIdSent();
      }

      final content = event.content;
      if (content != null && content.isNotEmpty) {
        yield content;
      }
    }
  }
}
