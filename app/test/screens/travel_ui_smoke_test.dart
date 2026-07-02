import 'package:f_1ztrip/main.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/providers/message_center_provider.dart';
import 'package:f_1ztrip/screens/async_plan_result_screen.dart';
import 'package:f_1ztrip/screens/async_plan_screen.dart';
import 'package:f_1ztrip/screens/chat_screen.dart';
import 'package:f_1ztrip/screens/login_screen.dart';
import 'package:f_1ztrip/screens/message_center_screen.dart';
import 'package:f_1ztrip/screens/notification_settings_screen.dart';
import 'package:f_1ztrip/screens/place_detail_screen.dart';
import 'package:f_1ztrip/screens/profile_settings_screen.dart';
import 'package:f_1ztrip/screens/trip_shell_screen.dart';
import 'package:f_1ztrip/screens/user_profile_screen.dart';
import 'package:f_1ztrip/services/api_service.dart';
import 'package:f_1ztrip/services/local_notification_service.dart';
import 'package:f_1ztrip/services/location_service.dart';
import 'package:f_1ztrip/themes/theme.dart';
import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:geolocator/geolocator.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:toastification/toastification.dart';

void main() {
  setUp(() {
    SharedPreferences.setMockInitialValues({});
  });

  testWidgets('login screen renders Chinese brand and toggles register mode', (
    tester,
  ) async {
    await tester.pumpWidget(_wrap(const LoginScreen()));

    expect(find.text('简旅'), findsOneWidget);
    expect(find.text('欢迎回来'), findsOneWidget);
    expect(find.text('登录'), findsOneWidget);

    await tester.ensureVisible(find.text('创建新账号'));
    await tester.tap(find.text('创建新账号'));
    await tester.pump();

    expect(find.text('创建账号'), findsOneWidget);
    expect(find.text('注册并开始'), findsOneWidget);
  });

  testWidgets('auth gate opens redesigned trip shell for authenticated users', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(_wrap(const AuthGate()));
    await tester.pumpAndSettle();

    expect(find.byType(TripShellScreen), findsOneWidget);
    expect(find.text('智能行程规划'), findsOneWidget);
    expect(find.text('目的地发现'), findsOneWidget);
  });

  testWidgets('trip shell home search opens redesigned place detail flow', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(_wrap(const TripShellScreen()));
    await tester.pump();

    await tester.tap(find.byKey(const Key('home_search_entry')));
    await tester.pumpAndSettle();

    expect(find.text('推荐排序'), findsOneWidget);
    expect(find.text('杭州 4日游'), findsOneWidget);
    expect(find.text('西湖'), findsOneWidget);

    await tester.tap(find.byKey(const Key('add_destination_西湖')));
    await tester.pumpAndSettle();

    expect(find.byType(PlaceDetailScreen), findsOneWidget);
    expect(find.text('西湖'), findsWidgets);
    expect(find.text('游玩小贴士'), findsOneWidget);
  });

  testWidgets('trip shell bottom tabs switch across redesigned sections', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(_wrap(const TripShellScreen()));
    await tester.pump();

    await tester.tap(find.text('行程'));
    await tester.pumpAndSettle();
    expect(find.text('AI 帮你优化行程'), findsOneWidget);
    expect(find.text('行程概览（6月1日 周日）'), findsOneWidget);

    await tester.tap(find.text('地图'));
    await tester.pumpAndSettle();
    expect(find.text('开始导航'), findsOneWidget);
    expect(find.byKey(const Key('explore_locate_button')), findsOneWidget);
    expect(find.byType(FlutterMap), findsOneWidget);

    await tester.tap(find.text('我的'));
    await tester.pumpAndSettle();
    expect(find.text('最近浏览'), findsOneWidget);
    expect(find.text('帮助与服务'), findsOneWidget);
  });

  testWidgets('itinerary dashboard empty state renders with async task source', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(_wrap(const TripShellScreen()));
    await tester.pump();

    await tester.tap(find.text('行程'));
    await tester.pumpAndSettle();

    expect(find.text('还没有规划历史'), findsOneWidget);
    expect(find.text('AI 帮你优化行程'), findsOneWidget);
  });

  testWidgets('explore map locate button shows successful location state', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(
      _wrap(
        const TripShellScreen(),
        overrides: [
          locationServiceProvider.overrideWithValue(
            _FakeLocationService.success(
              latitude: 39.1234,
              longitude: 121.5678,
            ),
          ),
        ],
      ),
    );
    await tester.pump();

    await tester.tap(find.text('地图'));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('explore_locate_button')));
    await tester.pumpAndSettle();

    expect(find.text('已定位到当前位置'), findsOneWidget);
    await _cleanUpToasts(tester);
  });

  testWidgets('explore map locate button reports permission failure', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(
      _wrap(
        const TripShellScreen(),
        overrides: [
          locationServiceProvider.overrideWithValue(
            _FakeLocationService.failure(LocationFailureReason.serviceDisabled),
          ),
        ],
      ),
    );
    await tester.pump();

    await tester.tap(find.text('地图'));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('explore_locate_button')));
    await tester.pumpAndSettle();

    expect(find.textContaining('定位服务未开启'), findsWidgets);
    await _cleanUpToasts(tester);
  });

  testWidgets('profile entries navigate to settings and messages', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(_wrap(const UserProfileScreen()));
    await tester.pump();

    await tester.tap(find.text('消息中心'));
    await tester.pumpAndSettle();
    expect(find.byType(MessageCenterScreen), findsOneWidget);
    Navigator.of(tester.element(find.byType(MessageCenterScreen))).pop();
    await tester.pumpAndSettle();

    await tester.tap(find.text('设置'));
    await tester.pumpAndSettle();
    expect(find.byType(ProfileSettingsScreen), findsOneWidget);
    expect(find.text('个人资料与设置'), findsOneWidget);
  });

  testWidgets('notification settings renders task result toggle', (
    tester,
  ) async {
    await tester.pumpWidget(_wrap(const NotificationSettingsScreen()));
    await tester.pump();

    expect(find.text('通知'), findsOneWidget);
    expect(find.text('任务结果通知'), findsOneWidget);
    expect(
      find.byKey(const Key('task_result_notification_switch')),
      findsOneWidget,
    );
  });

  testWidgets('async plan screen renders redesigned form and writes date', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(_wrap(const AsyncPlanScreen()));
    await tester.pump();

    expect(find.text('AI 创建行程'), findsOneWidget);
    expect(find.text('出行类型'), findsOneWidget);
    expect(find.text('兴趣偏好（可多选）'), findsOneWidget);

    await tester.tap(find.byKey(const Key('async_date_range_selector')));
    await tester.pumpAndSettle();
    await tester.tap(find.text('确定').last);
    await tester.pumpAndSettle();

    final today = DateUtils.dateOnly(DateTime.now());
    final end = today.add(const Duration(days: 3));
    final expected = '${_formatTestDate(today)} - ${_formatTestDate(end)}';

    expect(find.text(expected), findsWidgets);
  });

  testWidgets('async form submits and opens redesigned result screen', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    final api = _FakeAsyncApiService(
      createTask: const AsyncTask(
        asyncId: 'async-submit',
        status: 'pending',
        chunks: [],
        result: '',
      ),
      queryTasks: const [
        AsyncTask(
          asyncId: 'async-submit',
          status: 'succeeded',
          presentation: {
            'presentation_schema_version': 'async_plan_v1',
            'plan_type': 'travel_plan',
            'title': '杭州 4日游',
            'summary': '第一天到西湖，第二天去灵隐寺。',
            'timeline_sections': [
              {
                'title': 'Day1',
                'subtitle': '6/1 周日',
                'items': [
                  {'title': '西湖', 'subtitle': '断桥残雪 · 苏堤春晓'},
                  {'title': '灵隐寺', 'subtitle': '飞来峰 · 永福寺'},
                ],
              },
            ],
          },
          chunks: [],
          result: '第一天到西湖，第二天去灵隐寺。',
        ),
      ],
    );

    await tester.pumpWidget(
      _wrap(
        const AsyncPlanScreen(initialPrompt: '杭州四日游'),
        overrides: [apiServiceProvider.overrideWithValue(api)],
      ),
    );
    await tester.pump();

    await tester.tap(find.byKey(const Key('async_submit_button')));
    await tester.pump();
    await tester.pumpAndSettle();

    expect(api.createdPrompts, isNotEmpty);
    expect(find.byType(AsyncPlanResultScreen), findsOneWidget);
    expect(find.text('行程完成度'), findsOneWidget);
    expect(find.textContaining('西湖'), findsWidgets);
  });

  testWidgets('async plan route with initial task id shows result screen', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(
      _wrap(
        const AsyncPlanScreen(initialAsyncId: 'existing-id', initialTitle: '历史行程'),
        overrides: [
          apiServiceProvider.overrideWithValue(
            _FakeAsyncApiService(
              queryTasks: const [
                AsyncTask(
                  asyncId: 'existing-id',
                  status: 'succeeded',
                  chunks: [],
                  result: '历史行程内容',
                ),
              ],
            ),
          ),
        ],
      ),
    );
    await tester.pump();

    expect(find.byType(AsyncPlanResultScreen), findsOneWidget);
  });

  testWidgets('message center renders empty state', (tester) async {
    await tester.pumpWidget(_wrap(const MessageCenterScreen()));
    await tester.pump();

    expect(find.text('消息中心'), findsOneWidget);
    expect(find.text('还没有消息'), findsOneWidget);
  });

  testWidgets('chat screen renders empty state and initial prompt', (
    tester,
  ) async {
    await tester.pumpWidget(
      _wrap(const ChatScreen(initialPrompt: '帮我看看青岛三天怎么玩')),
    );
    await tester.pump();

    expect(find.text('把想法交给简旅 Agent'), findsOneWidget);
    expect(find.text('帮我看看青岛三天怎么玩'), findsOneWidget);
  });
}

Widget _wrap(Widget child, {List<Override> overrides = const []}) {
  final appTheme = MaterialTheme(ThemeData.light().textTheme);
  return ProviderScope(
    overrides: [
      apiServiceProvider.overrideWithValue(_AuthenticatedApi()),
      localNotificationServiceProvider.overrideWithValue(
        _TestNotificationService(),
      ),
      ...overrides,
    ],
    child: MaterialApp(theme: appTheme.light(), home: child),
  );
}

void _useTallTestSurface(WidgetTester tester) {
  tester.view.physicalSize = const Size(1000, 1800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
}

Future<void> _cleanUpToasts(WidgetTester tester) async {
  toastification.dismissAll(delayForAnimation: false);
  await tester.pump(const Duration(milliseconds: 500));
  await tester.pumpAndSettle();
}

String _formatTestDate(DateTime value) {
  String two(int number) => number.toString().padLeft(2, '0');
  return '${value.year}年${two(value.month)}月${two(value.day)}日';
}

class _AuthenticatedApi extends ApiService {
  @override
  Future<void> loadToken() async {}

  @override
  Future<void> refresh() async {}

  @override
  bool get isAuthenticated => true;

  @override
  Future<AsyncTaskList> listAsyncTasks({
    int page = 1,
    int pageSize = 20,
  }) async {
    return const AsyncTaskList(tasks: []);
  }

  @override
  Future<void> deleteAsyncTask(String asyncId) async {}
}

class _TestNotificationService extends LocalNotificationService {
  _TestNotificationService() : super.test();

  @override
  Future<bool> areNotificationsEnabled() async => false;

  @override
  Future<bool> requestPermission() async => false;

  @override
  Future<void> showTaskResult({
    required int id,
    required String title,
    required String body,
    required String payload,
  }) async {}
}

class _FakeLocationService extends LocationService {
  final LocationResult result;

  _FakeLocationService.success({
    required double latitude,
    required double longitude,
  }) : result = LocationResult.success(
         Position(
           latitude: latitude,
           longitude: longitude,
           timestamp: DateTime.fromMillisecondsSinceEpoch(0),
           accuracy: 4,
           altitude: 0,
           altitudeAccuracy: 0,
           heading: 0,
           headingAccuracy: 0,
           speed: 0,
           speedAccuracy: 0,
         ),
       );

  _FakeLocationService.failure(LocationFailureReason reason)
    : result = LocationResult.failure(reason);

  @override
  Future<LocationResult> getCurrentLocation() async => result;
}

class _FakeAsyncApiService extends ApiService {
  final AsyncTask createTask;
  final List<AsyncTask> queryTasks;
  final List<String> createdPrompts = [];
  final List<String> queriedIds = [];

  _FakeAsyncApiService({
    this.createTask = const AsyncTask(
      asyncId: 'async-id',
      status: 'pending',
      chunks: [],
      result: '',
    ),
    this.queryTasks = const [],
  });

  @override
  Future<AsyncTask> createAsyncPlan(String prompt) async {
    createdPrompts.add(prompt);
    return createTask;
  }

  @override
  Future<AsyncTask> getAsyncTask(String asyncId) async {
    queriedIds.add(asyncId);
    if (queryTasks.isEmpty) {
      return AsyncTask(
        asyncId: asyncId,
        status: 'succeeded',
        chunks: const [],
        result: '',
      );
    }
    final index = queriedIds.length - 1;
    if (index >= queryTasks.length) {
      return queryTasks.last;
    }
    return queryTasks[index];
  }

  @override
  Future<AsyncTaskList> listAsyncTasks({
    int page = 1,
    int pageSize = 20,
  }) async {
    return const AsyncTaskList(tasks: []);
  }

  @override
  Future<void> deleteAsyncTask(String asyncId) async {}
}
