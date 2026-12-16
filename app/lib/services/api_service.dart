import 'package:dio/dio.dart';
import 'package:f_1ztrip/models/map_search.dart';
import 'package:f_1ztrip/models/ticket_choices.dart';
import 'package:f_1ztrip/models/ticket_plan_request.dart';
import 'package:f_1ztrip/models/trip_choices.dart';
import 'package:f_1ztrip/models/trip_plan_request.dart';
import 'package:f_1ztrip/models/trip_route.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:f_1ztrip/services/api_error.dart';
import 'package:f_1ztrip/services/async_task_cache_service.dart';
import 'package:f_1ztrip/services/chat_sse_decoder.dart';

class ApiService {
  static const _tokenKey = 'auth_token';
  static const clientUserAgent = '1zTrip Flutter Android';
  static const _baseUrl = String.fromEnvironment(
    'API_BASE_URL',
    defaultValue: 'http://localhost:18080',
  );

  late final Dio _dio;
  late final AsyncTaskCacheService _asyncTaskCache;
  String? _token;

  Dio get dio => _dio;

  ApiService({AsyncTaskCacheService? asyncTaskCache}) {
    _asyncTaskCache = asyncTaskCache ?? AsyncTaskCacheService();
    _dio = Dio(
      BaseOptions(baseUrl: _baseUrl, headers: {'User-Agent': clientUserAgent}),
    );
    _dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) {
          options.headers['User-Agent'] ??= clientUserAgent;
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

  Future<Map<String, dynamic>> getModelSettings() async =>
      _envelopeDataMap(await _dio.get('/account/model'));

  Future<Map<String, dynamic>> saveModelSettings({
    required String model,
    required String baseURL,
    required String apiKey,
  }) async => _envelopeDataMap(await _dio.put(
    '/account/model',
    data: {'model': model, 'base_url': baseURL, 'api_key': apiKey},
  ));

  Future<void> testModelSettings() async {
    await _dio.post('/account/model/test');
  }

  Future<void> deleteModelSettings() async {
    await _dio.delete('/account/model');
  }

  Future<bool> publicRegistrationEnabled() async {
    final resp = await _dio.get('/auth/registration');
    return _envelopeDataMap(resp)['public_registration_enabled'] == true;
  }

  Future<Map<String, dynamic>> register(
    String username,
    String password, {
    required String confirmPassword,
    String? inviteCode,
  }) async {
    final resp = await _dio.post(
      inviteCode == null ? '/auth/register' : '/auth/register/invite',
      data: {
        'username': username,
        'password': password,
        'confirm_password': confirmPassword,
        if (inviteCode != null) 'invite_code': inviteCode,
      },
    );
    final data = _envelopeDataMap(resp);
    await _saveToken(data['token'] as String);
    return data;
  }

  Future<Map<String, dynamic>> login(String username, String password) async {
    final resp = await _dio.post(
      '/auth/login',
      data: {'username': username, 'password': password},
    );
    final data = _envelopeDataMap(resp);
    await _saveToken(data['token'] as String);
    return data;
  }

  Future<void> refresh() async {
    final resp = await _dio.post('/auth/refresh');
    final data = _envelopeDataMap(resp);
    await _saveToken(data['token'] as String);
  }

  Future<void> logout() async {
    try {
      await _dio.post('/auth/logout');
    } catch (_) {}
    await clearToken();
  }

  Future<List<ConversationSummary>> listConversations({
    int page = 1,
    int pageSize = 20,
  }) async {
    final resp = await _dio.get(
      '/agent/conversations',
      queryParameters: {'page': page, 'page_size': pageSize},
    );
    final data = _envelopeDataMap(resp);
    final conversations = data['conversations'] as List? ?? const [];
    return conversations
        .whereType<Map>()
        .map(
          (item) =>
              ConversationSummary.fromJson(Map<String, dynamic>.from(item)),
        )
        .toList();
  }

  Future<ConversationHistory> getConversation(
    String conversationId, {
    int page = 1,
    int pageSize = 50,
  }) async {
    final resp = await _dio.get(
      '/agent/conversations/$conversationId',
      queryParameters: {'page': page, 'page_size': pageSize},
    );
    return ConversationHistory.fromJson(_envelopeDataMap(resp));
  }

  Future<void> deleteConversation(String conversationId) async {
    final resp = await _dio.delete('/agent/conversations/$conversationId');
    _envelopeData(resp);
  }

  Future<void> renameConversation(String conversationId, String title) async {
    final resp = await _dio.patch(
      '/agent/conversations/$conversationId',
      data: {'title': title},
    );
    _envelopeData(resp);
  }

  Future<AsyncTask> createAsyncPlan(String prompt) async {
    final resp = await _dio.post(
      '/async',
      data: {
        'model': 'step-3.6',
        'stream': false,
        'messages': [
          {'role': 'user', 'content': prompt},
        ],
      },
    );
    final data = _envelopeDataMap(resp);
    await _cacheAsyncTask(data);
    return AsyncTask.fromJson(data);
  }

  Future<AsyncTask> createTripAsyncPlan(TripPlanRequest request) async {
    final resp = await _dio.post('/agent/trips/async', data: request.toJson());
    final data = _envelopeDataMap(resp);
    await _cacheAsyncTask(data);
    return AsyncTask.fromJson(data);
  }

  Future<AsyncTask> createTicketAsyncPlan(TicketPlanRequest request) async {
    final resp = await _dio.post(
      '/agent/tickets/async',
      data: request.toJson(),
    );
    final data = _envelopeDataMap(resp);
    await _cacheAsyncTask(data);
    return AsyncTask.fromJson(data);
  }

  Future<AsyncTask> getAsyncTask(
    String asyncId, {
    bool forceRefresh = false,
  }) async {
    if (!forceRefresh) {
      final cached = await _asyncTaskCache.readTaskData(asyncId);
      if (cached != null && _isTerminalAsyncStatus(cached['status'])) {
        return AsyncTask.fromJson(cached);
      }
    }
    final resp = await _dio.get('/async/$asyncId');
    final data = _envelopeDataMap(resp);
    await _asyncTaskCache.writeTaskData(data);
    await _asyncTaskCache.upsertTaskInCachedLists(data);
    return AsyncTask.fromJson(data);
  }

  Future<AsyncTaskList> listAsyncTasks({
    int page = 1,
    int pageSize = 20,
    bool forceRefresh = false,
  }) async {
    if (!forceRefresh) {
      final cached = await _asyncTaskCache.readListData(
        page: page,
        pageSize: pageSize,
      );
      if (cached != null) {
        return AsyncTaskList.fromJson(cached);
      }
    }
    final resp = await _dio.get(
      '/async/tasks',
      queryParameters: {'page': page, 'page_size': pageSize},
    );
    final data = _envelopeDataMap(resp);
    await _asyncTaskCache.writeListData(
      page: page,
      pageSize: pageSize,
      data: data,
    );
    return AsyncTaskList.fromJson(data);
  }

  Future<void> deleteAsyncTask(String asyncId) async {
    final resp = await _dio.delete('/async/$asyncId');
    _envelopeData(resp);
    await _asyncTaskCache.deleteTask(asyncId);
  }

  Future<void> _cacheAsyncTask(Map<String, dynamic> data) async {
    await _asyncTaskCache.writeTaskData(data);
    await _asyncTaskCache.upsertTaskInCachedLists(data);
  }

  Future<CitySearchResponse> searchCities(String query) async {
    final resp = await _dio.get(
      '/app/map/cities/search',
      queryParameters: {'q': query},
    );
    return CitySearchResponse.fromJson(_envelopeDataMap(resp));
  }

  Future<PoiSearchResponse> searchPois(
    String query, {
    String? cityId,
    String? cityName,
  }) async {
    final resp = await _dio.get(
      '/app/map/pois/search',
      queryParameters: {
        'q': query,
        if (cityId != null && cityId.isNotEmpty) 'city_id': cityId,
        if (cityName != null && cityName.isNotEmpty) 'city_name': cityName,
      },
    );
    return PoiSearchResponse.fromJson(_envelopeDataMap(resp));
  }

  Future<PoiSearchResponse> searchNearbyPois({
    required double lat,
    required double lng,
    int radius = 1500,
    String? category,
  }) async {
    final resp = await _dio.get(
      '/app/map/pois/nearby',
      queryParameters: {
        'lat': lat,
        'lng': lng,
        'radius': radius,
        if (category != null && category.isNotEmpty) 'category': category,
      },
    );
    return PoiSearchResponse.fromJson(_envelopeDataMap(resp));
  }

  Future<PoiSearchResult> getPoiDetail(String poiId) async {
    final resp = await _dio.get('/app/map/pois/$poiId');
    return PoiSearchResult.fromJson(_envelopeDataMap(resp));
  }

  Stream<String> streamChat(
    String message, {
    String? conversationId,
    void Function(String conversationId)? onConversationId,
  }) async* {
    final messages = <Map<String, dynamic>>[
      {'role': 'user', 'content': message},
    ];
    final body = <String, dynamic>{
      'model': 'step-3.6',
      'stream': true,
      'messages': messages,
      if (conversationId != null) ...{'conversation_id': conversationId},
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
    if (headerConvId != null) {
      onConversationId?.call(headerConvId);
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

  Object? _envelopeData(Response<dynamic> response) {
    final body = response.data;
    if (body is! Map) {
      throw const ApiEnvelopeException(
        errcode: 10000,
        errmsg: 'invalid response envelope',
        data: null,
      );
    }

    final envelope = Map<String, dynamic>.from(body);
    final errcode = envelope['errcode'];
    if (errcode is int && errcode != 0) {
      throw ApiEnvelopeException(
        errcode: errcode,
        errmsg: envelope['errmsg'] as String? ?? 'request failed',
        data: envelope['data'],
      );
    }
    return envelope['data'];
  }

  Map<String, dynamic> _envelopeDataMap(Response<dynamic> response) {
    final data = _envelopeData(response);
    if (data is Map) {
      return Map<String, dynamic>.from(data);
    }
    throw const ApiEnvelopeException(
      errcode: 10000,
      errmsg: 'invalid response data',
      data: null,
    );
  }
}

bool _isTerminalAsyncStatus(Object? status) {
  return status == 'succeeded' || status == 'failed';
}

class PaginationMeta {
  final int page;
  final int pageSize;
  final int total;
  final int totalPages;

  const PaginationMeta({
    required this.page,
    required this.pageSize,
    required this.total,
    required this.totalPages,
  });

  factory PaginationMeta.fromJson(Map<String, dynamic> json) {
    return PaginationMeta(
      page: json['page'] as int? ?? 1,
      pageSize: json['page_size'] as int? ?? 20,
      total: json['total'] as int? ?? 0,
      totalPages: json['total_pages'] as int? ?? 0,
    );
  }
}

class ConversationSummary {
  final String conversationId;
  final String title;
  final DateTime? createdAt;
  final DateTime? updatedAt;

  const ConversationSummary({
    required this.conversationId,
    required this.title,
    this.createdAt,
    this.updatedAt,
  });

  factory ConversationSummary.fromJson(Map<String, dynamic> json) {
    return ConversationSummary(
      conversationId: json['conversation_id'] as String? ?? '',
      title: (json['title'] as String?)?.trim().isNotEmpty == true
          ? (json['title'] as String).trim()
          : '新的旅行会话',
      createdAt: AsyncTask._parseDateTime(json['created_at']),
      updatedAt: AsyncTask._parseDateTime(json['updated_at']),
    );
  }
}

class ConversationHistory {
  final String conversationId;
  final List<ConversationMessage> messages;
  final PaginationMeta? pagination;

  const ConversationHistory({
    required this.conversationId,
    required this.messages,
    this.pagination,
  });

  factory ConversationHistory.fromJson(Map<String, dynamic> json) {
    final messages = json['messages'] as List? ?? const [];
    return ConversationHistory(
      conversationId: json['conversation_id'] as String? ?? '',
      messages: messages
          .whereType<Map>()
          .map(
            (item) =>
                ConversationMessage.fromJson(Map<String, dynamic>.from(item)),
          )
          .toList(),
      pagination: json['pagination'] is Map
          ? PaginationMeta.fromJson(
              Map<String, dynamic>.from(json['pagination'] as Map),
            )
          : null,
    );
  }
}

class ConversationMessage {
  final String role;
  final String content;
  final DateTime? createdAt;

  const ConversationMessage({
    required this.role,
    required this.content,
    this.createdAt,
  });

  factory ConversationMessage.fromJson(Map<String, dynamic> json) {
    return ConversationMessage(
      role: json['role'] as String? ?? 'assistant',
      content: json['content'] as String? ?? '',
      createdAt: AsyncTask._parseDateTime(json['created_at']),
    );
  }
}

class AsyncTaskList {
  final List<AsyncTask> tasks;
  final PaginationMeta? pagination;

  const AsyncTaskList({required this.tasks, this.pagination});

  factory AsyncTaskList.fromJson(Map<String, dynamic> json) {
    final rawTasks = json['tasks'] as List? ?? const [];
    return AsyncTaskList(
      tasks: rawTasks
          .whereType<Map>()
          .map((item) => AsyncTask.fromJson(Map<String, dynamic>.from(item)))
          .toList(),
      pagination: json['pagination'] is Map
          ? PaginationMeta.fromJson(
              Map<String, dynamic>.from(json['pagination'] as Map),
            )
          : null,
    );
  }
}

class AsyncTask {
  final String asyncId;
  final String planType;
  final String status;
  final String? conversationId;
  final String? title;
  final String? prompt;
  final List<AsyncTaskChunk> chunks;
  final String result;
  final List<AsyncPhaseSummary> phaseSummaries;
  final String? currentSummary;
  final Map<String, dynamic>? presentation;
  final TicketChoicesPayload? ticketChoices;
  final StructuredResultError? ticketChoicesError;
  final TripChoicesPayload? tripChoices;
  final StructuredResultError? tripChoicesError;
  final TripRoutePayload? tripRoute;
  final StructuredResultError? tripRouteError;
  final AsyncTaskGraph graph;
  final AsyncTaskError? error;
  final DateTime? createdAt;
  final DateTime? startedAt;
  final DateTime? updatedAt;
  final DateTime? completedAt;

  const AsyncTask({
    required this.asyncId,
    required this.status,
    required this.chunks,
    required this.result,
    this.phaseSummaries = const [],
    this.currentSummary,
    this.planType = 'async_plan',
    this.presentation,
    this.ticketChoices,
    this.ticketChoicesError,
    this.tripChoices,
    this.tripChoicesError,
    this.tripRoute,
    this.tripRouteError,
    this.graph = const AsyncTaskGraph(
      version: 'fallback',
      phaseNodes: [],
      routeNodes: [],
      edges: [],
    ),
    this.conversationId,
    this.title,
    this.prompt,
    this.error,
    this.createdAt,
    this.startedAt,
    this.updatedAt,
    this.completedAt,
  });

  bool get isRunning => status == 'pending' || status == 'running';

  factory AsyncTask.fromJson(Map<String, dynamic> json) {
    final rawChunks = json['chunks'] as List? ?? const [];
    final chunks = rawChunks
        .whereType<Map>()
        .map(
          (chunk) => AsyncTaskChunk.fromJson(Map<String, dynamic>.from(chunk)),
        )
        .toList();
    final status = json['status'] as String? ?? 'pending';
    final result = json['result'] as String? ?? '';
    final updatedAt = _parseDateTime(json['updated_at']);
    final rawPhaseSummaries = json['phase_summaries'] as List? ?? const [];
    return AsyncTask(
      asyncId: json['async_id'] as String? ?? '',
      planType: json['plan_type'] as String? ?? 'async_plan',
      status: status,
      conversationId: json['conversation_id'] as String?,
      title: json['title'] as String?,
      prompt: json['prompt'] as String?,
      chunks: chunks,
      result: result,
      phaseSummaries: rawPhaseSummaries
          .whereType<Map>()
          .map(
            (item) =>
                AsyncPhaseSummary.fromJson(Map<String, dynamic>.from(item)),
          )
          .toList(),
      currentSummary: json['current_summary'] as String?,
      presentation: json['presentation'] is Map
          ? Map<String, dynamic>.from(json['presentation'] as Map)
          : null,
      ticketChoices: json['ticket_choices'] is Map
          ? TicketChoicesPayload.fromJson(
              Map<String, dynamic>.from(json['ticket_choices'] as Map),
            )
          : null,
      ticketChoicesError: json['ticket_choices_error'] is Map
          ? StructuredResultError.fromJson(
              Map<String, dynamic>.from(json['ticket_choices_error'] as Map),
            )
          : null,
      tripChoices: json['trip_choices'] is Map
          ? TripChoicesPayload.fromJson(
              Map<String, dynamic>.from(json['trip_choices'] as Map),
            )
          : null,
      tripChoicesError: json['trip_choices_error'] is Map
          ? StructuredResultError.fromJson(
              Map<String, dynamic>.from(json['trip_choices_error'] as Map),
            )
          : null,
      tripRoute: json['trip_route'] is Map
          ? TripRoutePayload.fromJson(
              Map<String, dynamic>.from(json['trip_route'] as Map),
            )
          : null,
      tripRouteError: json['trip_route_error'] is Map
          ? StructuredResultError.fromJson(
              Map<String, dynamic>.from(json['trip_route_error'] as Map),
            )
          : null,
      graph: json['graph'] is Map
          ? AsyncTaskGraph.fromJson(Map<String, dynamic>.from(json['graph']))
          : AsyncTaskGraph.fallback(
              status: status,
              chunks: chunks,
              result: result,
              updatedAt: updatedAt,
            ),
      error: json['error'] is Map
          ? AsyncTaskError.fromJson(Map<String, dynamic>.from(json['error']))
          : null,
      createdAt: _parseDateTime(json['created_at']),
      startedAt: _parseDateTime(json['started_at']),
      updatedAt: updatedAt,
      completedAt: _parseDateTime(json['completed_at']),
    );
  }

  static DateTime? _parseDateTime(Object? value) {
    if (value == null) return null;
    return DateTime.tryParse(value.toString());
  }
}

class AsyncPhaseSummary {
  final String phaseId;
  final String title;
  final String summary;
  final String status;
  final DateTime? createdAt;
  final DateTime? updatedAt;

  const AsyncPhaseSummary({
    required this.phaseId,
    required this.title,
    required this.summary,
    required this.status,
    this.createdAt,
    this.updatedAt,
  });

  factory AsyncPhaseSummary.fromJson(Map<String, dynamic> json) {
    return AsyncPhaseSummary(
      phaseId: json['phase_id'] as String? ?? '',
      title: json['title'] as String? ?? '',
      summary: json['summary'] as String? ?? '',
      status: json['status'] as String? ?? 'pending',
      createdAt: AsyncTask._parseDateTime(json['created_at']),
      updatedAt: AsyncTask._parseDateTime(json['updated_at']),
    );
  }
}

class AsyncTaskGraph {
  final String version;
  final List<AsyncGraphNode> phaseNodes;
  final List<AsyncGraphNode> routeNodes;
  final List<AsyncGraphEdge> edges;
  final DateTime? updatedAt;

  const AsyncTaskGraph({
    required this.version,
    required this.phaseNodes,
    required this.routeNodes,
    required this.edges,
    this.updatedAt,
  });

  bool get isEmpty => phaseNodes.isEmpty && routeNodes.isEmpty;

  factory AsyncTaskGraph.fromJson(Map<String, dynamic> json) {
    return AsyncTaskGraph(
      version: json['version'] as String? ?? 'v1',
      phaseNodes: _parseNodeList(json['phase_nodes']),
      routeNodes: _parseNodeList(json['route_nodes']),
      edges: _parseEdgeList(json['edges']),
      updatedAt: AsyncTask._parseDateTime(json['updated_at']),
    );
  }

  factory AsyncTaskGraph.fallback({
    required String status,
    required List<AsyncTaskChunk> chunks,
    required String result,
    DateTime? updatedAt,
  }) {
    final nodes = <AsyncGraphNode>[
      AsyncGraphNode(
        id: 'fallback_understand',
        label: '理解需求',
        subtitle: '已接收规划请求',
        type: 'phase',
        status: _fallbackNodeStatus(status, active: chunks.isEmpty),
        icon: 'search',
      ),
    ];

    final seenTools = <String>{};
    for (final chunk in chunks.where((chunk) => chunk.type == 'tool')) {
      final name = (chunk.toolName ?? '调用工具').trim();
      if (!seenTools.add(name)) continue;
      nodes.add(
        AsyncGraphNode(
          id: 'fallback_tool_${seenTools.length}',
          label: name.replaceAll('_', ' ').replaceAll('-', ' '),
          subtitle: chunk.content.trim(),
          type: 'tool',
          status: _fallbackNodeStatus(status, active: true),
          icon: 'build',
        ),
      );
    }

    nodes.add(
      AsyncGraphNode(
        id: 'fallback_result',
        label: '生成结果',
        subtitle: result.trim().isEmpty ? '等待规划结果' : '规划内容已生成',
        type: 'phase',
        status: status == 'succeeded'
            ? 'succeeded'
            : status == 'failed'
            ? 'failed'
            : 'pending',
        icon: 'flag',
      ),
    );

    return AsyncTaskGraph(
      version: 'fallback',
      phaseNodes: nodes,
      routeNodes: const [],
      edges: [
        for (var i = 1; i < nodes.length; i++)
          AsyncGraphEdge(
            id: 'fallback_edge_$i',
            fromId: nodes[i - 1].id,
            toId: nodes[i].id,
            type: 'phase',
          ),
      ],
      updatedAt: updatedAt,
    );
  }

  static List<AsyncGraphNode> _parseNodeList(Object? value) {
    final raw = value as List? ?? const [];
    return raw
        .whereType<Map>()
        .map((item) => AsyncGraphNode.fromJson(Map<String, dynamic>.from(item)))
        .toList();
  }

  static List<AsyncGraphEdge> _parseEdgeList(Object? value) {
    final raw = value as List? ?? const [];
    return raw
        .whereType<Map>()
        .map((item) => AsyncGraphEdge.fromJson(Map<String, dynamic>.from(item)))
        .toList();
  }
}

class AsyncGraphNode {
  final String id;
  final String label;
  final String subtitle;
  final String type;
  final String status;
  final String icon;

  const AsyncGraphNode({
    required this.id,
    required this.label,
    required this.subtitle,
    required this.type,
    required this.status,
    required this.icon,
  });

  factory AsyncGraphNode.fromJson(Map<String, dynamic> json) {
    return AsyncGraphNode(
      id: json['id'] as String? ?? '',
      label: json['label'] as String? ?? '',
      subtitle: json['subtitle'] as String? ?? '',
      type: json['type'] as String? ?? 'phase',
      status: json['status'] as String? ?? 'pending',
      icon: json['icon'] as String? ?? '',
    );
  }
}

class AsyncGraphEdge {
  final String id;
  final String fromId;
  final String toId;
  final String type;

  const AsyncGraphEdge({
    required this.id,
    required this.fromId,
    required this.toId,
    required this.type,
  });

  factory AsyncGraphEdge.fromJson(Map<String, dynamic> json) {
    return AsyncGraphEdge(
      id: json['id'] as String? ?? '',
      fromId: json['from_id'] as String? ?? '',
      toId: json['to_id'] as String? ?? '',
      type: json['type'] as String? ?? 'phase',
    );
  }
}

String _fallbackNodeStatus(String status, {required bool active}) {
  if (status == 'failed') return 'failed';
  if (status == 'succeeded') return 'succeeded';
  return active ? 'running' : 'pending';
}

class AsyncTaskChunk {
  final String type;
  final String content;
  final String? toolName;

  const AsyncTaskChunk({
    required this.type,
    required this.content,
    this.toolName,
  });

  factory AsyncTaskChunk.fromJson(Map<String, dynamic> json) {
    return AsyncTaskChunk(
      type: json['type'] as String? ?? 'text',
      content: json['content'] as String? ?? '',
      toolName: json['tool_name'] as String?,
    );
  }
}

class AsyncTaskError {
  final int errcode;
  final String errmsg;

  const AsyncTaskError({required this.errcode, required this.errmsg});

  factory AsyncTaskError.fromJson(Map<String, dynamic> json) {
    return AsyncTaskError(
      errcode: json['errcode'] as int? ?? 10000,
      errmsg: json['errmsg'] as String? ?? 'unknown error',
    );
  }
}

class StructuredResultError {
  final String type;
  final String message;
  final int attempt;

  const StructuredResultError({
    required this.type,
    required this.message,
    required this.attempt,
  });

  factory StructuredResultError.fromJson(Map<String, dynamic> json) {
    return StructuredResultError(
      type: json['type'] as String? ?? '',
      message: json['message'] as String? ?? '',
      attempt: json['attempt'] as int? ?? 0,
    );
  }
}
