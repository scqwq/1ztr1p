import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/logging/app_logger.dart';
import 'package:f_1ztrip/services/api_service.dart';

final apiServiceProvider = Provider<ApiService>((ref) {
  return ApiService();
});

final authStateProvider = AsyncNotifierProvider<AuthNotifier, bool>(() {
  return AuthNotifier();
});

class AuthNotifier extends AsyncNotifier<bool> {
  static final _log = AppLogger.forModule('Auth');
  @override
  Future<bool> build() async {
    try {
      final api = ref.read(apiServiceProvider);
      await api.loadToken();
      _log.info('Loaded persisted auth token');
      if (api.isAuthenticated) {
        try {
          await api.refresh();
          _log.info('Refreshed auth token');
        } catch (e, stackTrace) {
          await api.clearToken();
          logAppError(
            AppError.from(e, area: 'AUTH-REFRESH', stackTrace: stackTrace),
            module: 'Auth',
          );
          _log.warning('Auth refresh failed, clearing token');
          return false;
        }
      }
      return api.isAuthenticated;
    } catch (e, stackTrace) {
      logAppError(AppError.from(e, area: 'AUTH-GATE', stackTrace: stackTrace), module: 'Auth');
      rethrow;
    }
  }

  Future<void> login(String username, String password) async {
    final api = ref.read(apiServiceProvider);
    await api.login(username, password);
    _log.info('Login succeeded');
    state = const AsyncData(true);
  }

  Future<void> register(
    String username,
    String password, {
    required String confirmPassword,
    String? inviteCode,
  }) async {
    final api = ref.read(apiServiceProvider);
    await api.register(
      username,
      password,
      confirmPassword: confirmPassword,
      inviteCode: inviteCode,
    );
    _log.info('Register succeeded');
    state = const AsyncData(true);
  }

  Future<void> logout() async {
    final api = ref.read(apiServiceProvider);
    await api.logout();
    _log.info('Logout completed');
    state = const AsyncData(false);
  }
}

final conversationsProvider =
    AsyncNotifierProvider<ConversationsNotifier, List<ConversationSummary>>(() {
      return ConversationsNotifier();
    });

class ConversationsNotifier extends AsyncNotifier<List<ConversationSummary>> {
  @override
  Future<List<ConversationSummary>> build() async {
    try {
      final api = ref.read(apiServiceProvider);
      return api.listConversations();
    } catch (e, stackTrace) {
      logAppError(AppError.from(e, area: 'CONV-LIST', stackTrace: stackTrace), module: 'Auth');
      rethrow;
    }
  }

  Future<void> refresh() async {
    state = const AsyncLoading();
    state = await AsyncValue.guard(() => build());
  }

  Future<void> delete(String conversationId) async {
    final api = ref.read(apiServiceProvider);
    await api.deleteConversation(conversationId);
    await refresh();
  }
}
