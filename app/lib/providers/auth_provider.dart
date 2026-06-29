import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/services/api_service.dart';

final apiServiceProvider = Provider<ApiService>((ref) {
  return ApiService();
});

final authStateProvider = AsyncNotifierProvider<AuthNotifier, bool>(() {
  return AuthNotifier();
});

class AuthNotifier extends AsyncNotifier<bool> {
  @override
  Future<bool> build() async {
    try {
      final api = ref.read(apiServiceProvider);
      await api.loadToken();
      return api.isAuthenticated;
    } catch (e, stackTrace) {
      logAppError(AppError.from(e, area: 'AUTH-GATE', stackTrace: stackTrace));
      rethrow;
    }
  }

  Future<void> login(String username, String password) async {
    final api = ref.read(apiServiceProvider);
    await api.login(username, password);
    state = const AsyncData(true);
  }

  Future<void> register(String username, String password) async {
    final api = ref.read(apiServiceProvider);
    await api.register(username, password);
    state = const AsyncData(true);
  }

  Future<void> logout() async {
    final api = ref.read(apiServiceProvider);
    await api.logout();
    state = const AsyncData(false);
  }
}

final conversationsProvider =
    AsyncNotifierProvider<ConversationsNotifier, List<dynamic>>(() {
      return ConversationsNotifier();
    });

class ConversationsNotifier extends AsyncNotifier<List<dynamic>> {
  @override
  Future<List<dynamic>> build() async {
    try {
      final api = ref.read(apiServiceProvider);
      return api.listConversations();
    } catch (e, stackTrace) {
      logAppError(AppError.from(e, area: 'CONV-LIST', stackTrace: stackTrace));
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
