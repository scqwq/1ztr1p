import 'dart:async';

import 'package:flutter/material.dart';
import 'package:f_1ztrip/logging/app_logger.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/providers/message_center_provider.dart';
import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/screens/login_screen.dart';
import 'package:f_1ztrip/screens/trip_shell_screen.dart';
import 'package:f_1ztrip/services/async_task_cache_service.dart';
import 'package:f_1ztrip/themes/theme.dart';
import 'package:f_1ztrip/widgets/app_error_view.dart';
import 'package:go_router/go_router.dart';
import 'package:hive/hive.dart';
import 'package:path_provider/path_provider.dart';
import 'package:toastification/toastification.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  configureAppLogging();
  AppLogger.app.info('Application starting');
  await _initializeLocalCache();
  runApp(const ProviderScope(child: MyApp()));
}

Future<void> _initializeLocalCache() async {
  try {
    final directory = await getApplicationDocumentsDirectory();
    Hive.init(directory.path);
    if (!Hive.isBoxOpen(AsyncTaskCacheService.boxName)) {
      await Hive.openBox<dynamic>(AsyncTaskCacheService.boxName);
    }
    AppLogger.forModule('Cache').info('Async task cache initialized');
  } catch (e, stackTrace) {
    logAppError(
      AppError.from(
        e,
        area: 'CACHE-INIT',
        stackTrace: stackTrace,
        fallbackTitle: '本地缓存初始化失败',
        fallbackMessage: '本地缓存暂时不可用，应用将继续使用在线数据。',
      ),
      module: 'Cache',
    );
  }
}

class MyApp extends ConsumerStatefulWidget {
  const MyApp({super.key});

  @override
  ConsumerState<MyApp> createState() => _MyAppState();
}

class _MyAppState extends ConsumerState<MyApp> {
  StreamSubscription<String>? _notificationTapSubscription;

  @override
  void initState() {
    super.initState();
    AppLogger.forModule('App').info('Initializing notification service');
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final service = ref.read(localNotificationServiceProvider);
      service.initialize();
      _notificationTapSubscription = service.notificationTaps.listen(
        _handleNotificationTap,
      );
    });
  }

  @override
  void dispose() {
    _notificationTapSubscription?.cancel();
    super.dispose();
  }

  void _handleNotificationTap(String payload) {
    final data = decodeNotificationPayload(payload);
    AppLogger.forModule('App').info('Notification tap payload=');
    final asyncId = data['async_id'] as String?;
    if (asyncId == null || asyncId.isEmpty) return;
    rootNavigatorKey.currentContext?.go(
      AppRoutes.asyncPlan,
      extra: AsyncPlanRouteExtra(
        initialAsyncId: asyncId,
        initialTitle: data['title'] as String?,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final appTheme = MaterialTheme(ThemeData.light().textTheme);
    final router = ref.watch(appRouterProvider);
    return ToastificationWrapper(
      child: MaterialApp.router(
        title: '简旅',
        theme: appTheme.light(),
        darkTheme: appTheme.dark(),
        routerConfig: router,
      ),
    );
  }
}

class AuthGate extends ConsumerWidget {
  const AuthGate({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final auth = ref.watch(authStateProvider);

    return auth.when(
      loading: () =>
          const Scaffold(body: Center(child: CircularProgressIndicator())),
      error: (e, stackTrace) {
        final error = AppError.from(
          e,
          area: 'AUTH-GATE',
          stackTrace: stackTrace,
        );
        return Scaffold(body: AppErrorView(error: error, showToast: true));
      },
      data: (isAuthenticated) {
        if (isAuthenticated) {
          return const TripShellScreen();
        }
        return const LoginScreen();
      },
    );
  }
}
