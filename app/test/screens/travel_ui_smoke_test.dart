import 'package:f_1ztrip/genui/catalog_items.dart';
import 'package:f_1ztrip/main.dart';
import 'package:f_1ztrip/mock/trip_mock_data.dart';
import 'package:f_1ztrip/models/map_search.dart';
import 'package:f_1ztrip/models/ticket_choices.dart';
import 'package:f_1ztrip/models/ticket_plan_request.dart';
import 'package:f_1ztrip/models/trip_plan_request.dart';
import 'package:f_1ztrip/models/trip_route.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/providers/message_center_provider.dart';
import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/screens/async_plan_screen.dart';
import 'package:f_1ztrip/screens/chat_screen.dart';
import 'package:f_1ztrip/screens/destination_search_screen.dart';
import 'package:f_1ztrip/screens/login_screen.dart';
import 'package:f_1ztrip/screens/message_center_screen.dart';
import 'package:f_1ztrip/screens/notification_settings_screen.dart';
import 'package:f_1ztrip/screens/ticket_async_plan_screen.dart';
import 'package:f_1ztrip/screens/topic_map_detail_screen.dart';
import 'package:f_1ztrip/screens/trip_shell_screen.dart';
import 'package:f_1ztrip/screens/user_profile_screen.dart';
import 'package:f_1ztrip/services/api_error.dart';
import 'package:f_1ztrip/services/api_service.dart';
import 'package:f_1ztrip/services/local_notification_service.dart';
import 'package:f_1ztrip/services/location_service.dart';
import 'package:f_1ztrip/themes/theme.dart';
import 'package:f_1ztrip/widgets/mock_map_canvas.dart';
import 'package:f_1ztrip/widgets/trip_route_map_view.dart';
import 'package:flutter/material.dart';
import 'package:flutter_advanced_drawer/flutter_advanced_drawer.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter/services.dart';
import 'package:geolocator/geolocator.dart';
import 'package:latlong2/latlong.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:toastification/toastification.dart';

void main() {
  setUp(() {
    SharedPreferences.setMockInitialValues({});
  });

  testWidgets('login screen renders Chinese brand and toggles register mode', (
    tester,
  ) async {
    await tester.pumpWidget(
      _wrap(
        const LoginScreen(),
        overrides: [
          apiServiceProvider.overrideWithValue(_RegistrationApi(publicOpen: true)),
        ],
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('简旅'), findsOneWidget);
    expect(find.text('欢迎回来'), findsOneWidget);
    expect(find.text('登录'), findsOneWidget);

    await tester.ensureVisible(find.text('创建新账号'));
    await tester.tap(find.text('创建新账号'));
    await tester.pump();

    expect(find.text('创建账号'), findsOneWidget);
    expect(find.text('注册并开始'), findsOneWidget);
    expect(find.text('确认密码'), findsOneWidget);
  });

  testWidgets('invite registration stays available when public registration is closed', (
    tester,
  ) async {
    final api = _RegistrationApi();
    await tester.pumpWidget(
      _wrap(
        const LoginScreen(),
        overrides: [apiServiceProvider.overrideWithValue(api)],
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('创建新账号'), findsNothing);
    await tester.ensureVisible(find.text('邀请码注册'));
    await tester.tap(find.text('邀请码注册'));
    await tester.pump();
    expect(find.text('邀请码'), findsOneWidget);
    expect(find.text('确认密码'), findsOneWidget);

    Future<void> enter(String label, String value) async {
      final field = find.byWidgetPredicate(
        (widget) => widget is TextField && widget.decoration?.labelText == label,
      );
      await tester.ensureVisible(field);
      await tester.enterText(field, value);
    }

    await enter('用户名', 'beta-user');
    await enter('邀请码', '0123456789abcdef0123456789abcdef');
    await enter('密码', 'beta-password');
    await enter('确认密码', 'wrong-password');
    final submit = find.byKey(const Key('auth_submit_button'));
    await tester.ensureVisible(submit);
    await tester.tap(submit);
    await tester.pump();
    expect(find.text('两次输入的密码不一致', skipOffstage: false), findsOneWidget);
    expect(api.lastInviteCode, isNull);
    await _cleanUpToasts(tester);

    await enter('确认密码', 'beta-password');
    await tester.ensureVisible(submit);
    await tester.tap(submit);
    await tester.pumpAndSettle();
    expect(api.lastInviteCode, '0123456789abcdef0123456789abcdef');
    expect(api.lastConfirmation, 'beta-password');
  });

  testWidgets('login validation uses toast without inline error details', (
    tester,
  ) async {
    await tester.pumpWidget(
      _wrap(
        const LoginScreen(),
        overrides: [apiServiceProvider.overrideWithValue(_RegistrationApi())],
      ),
    );

    await tester.ensureVisible(find.byKey(const Key('auth_submit_button')));
    await tester.tap(find.byKey(const Key('auth_submit_button')));
    await tester.pump();
    await tester.pump(const Duration(seconds: 1));

    expect(find.text('请输入用户名和密码', skipOffstage: false), findsOneWidget);
    expect(find.textContaining('错误编号'), findsNothing);

    await _cleanUpToasts(tester);
  });

  testWidgets('auth gate opens round trip shell for authenticated users', (
    tester,
  ) async {
    await tester.pumpWidget(
      _wrap(
        const AuthGate(),
        overrides: [apiServiceProvider.overrideWithValue(_AuthenticatedApi())],
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('简旅'), findsWidgets);
    expect(find.text('行程'), findsOneWidget);
    expect(find.byKey(const Key('trip_create_fab')), findsOneWidget);
  });

  testWidgets('go router protects authenticated routes', (tester) async {
    await tester.pumpWidget(
      _wrapApp(
        overrides: [
          initialRouteProvider.overrideWithValue(AppRoutes.chat),
          apiServiceProvider.overrideWithValue(_UnauthenticatedApi()),
        ],
      ),
    );
    await tester.pumpAndSettle();

    expect(find.byType(LoginScreen), findsOneWidget);
    expect(find.text('欢迎回来'), findsOneWidget);
  });

  testWidgets('go router redirects signed-in users away from login', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(
      _wrapApp(
        overrides: [
          initialRouteProvider.overrideWithValue(AppRoutes.login),
          apiServiceProvider.overrideWithValue(_AuthenticatedApi()),
        ],
      ),
    );
    await tester.pumpAndSettle();

    expect(find.byType(TripShellScreen), findsOneWidget);
    expect(find.byKey(const Key('trip_create_fab')), findsOneWidget);
  });

  testWidgets('trip shell create FAB opens destination search directly', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(_wrap(const TripShellScreen()));
    await tester.pump();

    await tester.tap(find.byKey(const Key('trip_create_fab')));
    await tester.pumpAndSettle();

    expect(find.text('你想去哪里？'), findsOneWidget);
    expect(find.byKey(const Key('destination_search_input')), findsOneWidget);
    expect(find.text('灵感生成计划'), findsNothing);

    await tester.enterText(
      find.byKey(const Key('destination_search_input')),
      '大连',
    );
    await tester.tap(find.byKey(const Key('submit_destination_query')));
    await tester.pumpAndSettle();

    expect(find.text('大连市'), findsOneWidget);
    expect(find.text('中国辽宁省大连市'), findsOneWidget);
    expect(find.byKey(const Key('add_destination_大连市')), findsOneWidget);

    await tester.tap(find.byKey(const Key('add_destination_大连市')));
    await tester.pumpAndSettle();

    expect(find.text('简旅规划'), findsOneWidget);
    expect(find.byKey(const Key('async_dest_input')), findsOneWidget);
    expect(find.text('大连市'), findsOneWidget);
  });

  testWidgets('trip shell switches to explore map tab', (tester) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(_wrap(const TripShellScreen()));
    await tester.pump();

    await tester.tap(find.text('探索'));
    await tester.pumpAndSettle();

    expect(find.text('大连市'), findsOneWidget);
    expect(find.byKey(const Key('explore_filter_景点')), findsOneWidget);
    expect(find.text('金州区'), findsOneWidget);
    expect(find.text('大黑山景区'), findsWidgets);
    expect(find.byKey(const Key('explore_locate_button')), findsOneWidget);
    expect(find.byKey(const Key('explore_recenter_button')), findsOneWidget);
    expect(find.byIcon(Icons.center_focus_strong_rounded), findsOneWidget);
    expect(find.byIcon(Icons.my_location_rounded), findsOneWidget);
    expect(find.byKey(const Key('explore_zoom_in_button')), findsOneWidget);
    expect(find.byKey(const Key('explore_zoom_out_button')), findsOneWidget);
    expect(find.byKey(const Key('explore_poi_drawer')), findsOneWidget);
    expect(find.byKey(const Key('explore_active_poi_card')), findsOneWidget);
    expect(
      find.byKey(const Key('explore_poi_no_image_placeholder')),
      findsOneWidget,
    );
    expect(find.text('暂无图片'), findsOneWidget);
    expect(find.byType(TripMapCanvas), findsOneWidget);
    expect(find.byKey(const Key('map_poi_nearby-daheishan')), findsOneWidget);
  });

  testWidgets('explore poi drawer expands and selects nearby places', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(_wrap(const TripShellScreen()));
    await tester.pump();

    await tester.tap(find.text('探索'));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('explore_poi_drawer')), findsOneWidget);
    expect(find.byKey(const Key('explore_nearby_poi_list')), findsOneWidget);
    expect(
      find.byKey(const Key('explore_poi_nearby-discovery')),
      findsOneWidget,
    );

    await tester.drag(
      find.byKey(const Key('explore_poi_drawer_scroll')),
      const Offset(0, -360),
    );
    await tester.pumpAndSettle();

    expect(find.text('附近地点'), findsOneWidget);
    await tester.tap(find.byKey(const Key('explore_poi_nearby-discovery')));
    await tester.pumpAndSettle();

    expect(find.text('发现王国主题公园'), findsWidgets);
    expect(find.textContaining('距离 1.6km'), findsOneWidget);
    expect(tester.takeException(), isNull);

    await tester.tap(find.byKey(const Key('explore_filter_美食')));
    await tester.pumpAndSettle();

    expect(find.text('附近暂时没有匹配地点。'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  test('poi search result parses photos and skips empty urls', () {
    final poi = PoiSearchResult.fromJson({
      'poi_id': 'amap:B001',
      'source': 'amap',
      'name': '西湖',
      'address': '龙井路1号',
      'city_name': '杭州市',
      'category': '景点',
      'lat': 30.2431,
      'lng': 120.1500,
      'photos': [
        {'title': '西湖全景', 'url': 'https://example.com/west-lake.jpg'},
        {'title': '空图', 'url': ''},
      ],
    });

    expect(poi.photos, hasLength(1));
    expect(poi.photos.single.title, '西湖全景');
    expect(poi.primaryPhotoUrl, 'https://example.com/west-lake.jpg');
  });

  testWidgets('explore active poi uses backend photo when available', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(_wrap(const TripShellScreen()));
    await tester.pump();

    await tester.tap(find.text('探索'));
    await tester.pumpAndSettle();

    await tester.drag(
      find.byKey(const Key('explore_poi_drawer_scroll')),
      const Offset(0, -360),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('explore_poi_nearby-discovery')));
    await tester.pump();

    expect(
      find.byWidgetPredicate(
        (widget) =>
            widget is Image &&
            widget.image is NetworkImage &&
            (widget.image as NetworkImage).url ==
                'https://example.com/discovery.jpg',
      ),
      findsOneWidget,
    );
  });

  testWidgets('ticket tab opens dedicated async ticket page', (tester) async {
    _useTallTestSurface(tester);
    final api = _FakeAsyncApiService();
    await tester.pumpWidget(
      _wrap(
        const TripShellScreen(),
        overrides: [apiServiceProvider.overrideWithValue(api)],
      ),
    );
    await tester.pump();

    await tester.tap(find.text('车票'));
    await tester.pumpAndSettle();

    expect(find.text('智能查询'), findsOneWidget);
    expect(find.text('高铁动车'), findsOneWidget);

    await tester.tap(find.byKey(const Key('ticket_origin_input')));
    await tester.pumpAndSettle();
    expect(find.text('选择出发城市'), findsOneWidget);
    await tester.enterText(
      find.byKey(const Key('destination_search_input')),
      '北京',
    );
    await tester.tap(find.byKey(const Key('submit_destination_query')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('add_destination_北京')));
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(const Key('ticket_destination_input')));
    await tester.pumpAndSettle();
    expect(find.text('选择到达城市'), findsOneWidget);
    await tester.enterText(
      find.byKey(const Key('destination_search_input')),
      '上海',
    );
    await tester.tap(find.byKey(const Key('submit_destination_query')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('add_destination_上海')));
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(const Key('ticket_swap_route_button')));
    await tester.pump();

    expect(find.text('上海'), findsOneWidget);
    expect(find.text('北京'), findsOneWidget);

    await tester.tap(find.byKey(const Key('ticket_swap_route_button')));
    await tester.pump();
    await tester.tap(find.byKey(const Key('ticket_date_button')));
    await tester.pumpAndSettle();
    await tester.tap(find.text('确定').last);
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('ticket_submit_button')));
    await tester.pump();
    await tester.pump();

    expect(api.createdPrompts, isEmpty);
    expect(api.createdTicketRequests, hasLength(1));
    final request = api.createdTicketRequests.single;
    expect(request.origin, '北京');
    expect(request.destination, '上海');
    expect(request.travelDate, isNotEmpty);
    expect(request.preference, isNotEmpty);
    expect(request.toJson(), containsPair('dest', '北京'));
    expect(request.toJson(), containsPair('arrival', '上海'));
    expect(find.byType(TicketAsyncPlanScreen), findsOneWidget);
    expect(find.text('本次查询条件'), findsOneWidget);
    expect(find.textContaining('出发地：'), findsOneWidget);
    expect(find.textContaining('到达地：'), findsOneWidget);
    expect(find.text('简旅异步规划'), findsNothing);
    expect(find.text('Agent 节点图'), findsNothing);
    expect(find.byTooltip('打开任务抽屉'), findsNothing);
  });

  testWidgets('explore map locate button shows successful location state', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    final locationService = _FakeLocationService.success(
      latitude: 39.1234,
      longitude: 121.5678,
    );
    await tester.pumpWidget(
      _wrap(
        const TripShellScreen(),
        overrides: [locationServiceProvider.overrideWithValue(locationService)],
      ),
    );
    await tester.pump();

    await tester.tap(find.text('探索'));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('explore_locate_button')));
    await tester.pumpAndSettle();

    expect(find.text('已定位到当前位置'), findsOneWidget);
    expect(find.textContaining('39.1234, 121.5678'), findsNothing);
    expect(tester.takeException(), isNull);

    await tester.tap(find.byKey(const Key('explore_recenter_button')));
    await tester.pumpAndSettle();

    expect(find.textContaining('39.1234, 121.5678'), findsNothing);
    expect(tester.takeException(), isNull);
    await _cleanUpToasts(tester);
  });

  testWidgets('trip shell startup location warms explore map', (tester) async {
    _useTallTestSurface(tester);
    final locationService = _FakeLocationService.success(
      latitude: 39.1234,
      longitude: 121.5678,
    );
    await tester.pumpWidget(
      _wrap(
        const TripShellScreen(),
        overrides: [locationServiceProvider.overrideWithValue(locationService)],
      ),
    );
    await tester.pump();
    await tester.pump();

    expect(locationService.callCount, 1);

    await tester.tap(find.text('探索'));
    await tester.pumpAndSettle();

    expect(find.byType(TripMapCanvas), findsOneWidget);
    expect(find.byKey(const Key('explore_recenter_button')), findsOneWidget);
    expect(tester.takeException(), isNull);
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

    await tester.tap(find.text('探索'));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('explore_locate_button')));
    await tester.pumpAndSettle();

    expect(find.textContaining('定位服务未开启'), findsWidgets);
    await _cleanUpToasts(tester);
  });

  testWidgets('explore recenter button falls back to locate failure state', (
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

    await tester.tap(find.text('探索'));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('explore_recenter_button')));
    await tester.pumpAndSettle();

    expect(find.textContaining('定位服务未开启'), findsWidgets);
    expect(find.byType(TripMapCanvas), findsOneWidget);
    await _cleanUpToasts(tester);
  });

  testWidgets('destination search keeps reverted layout and opens POI plan', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(_wrap(const DestinationSearchScreen()));
    await tester.pump();

    expect(find.text('你想去哪里？'), findsOneWidget);
    await tester.enterText(
      find.byKey(const Key('destination_search_input')),
      '西湖',
    );
    await tester.tap(find.byKey(const Key('submit_destination_query')));
    await tester.pumpAndSettle();

    expect(find.text('西湖'), findsWidgets);
    await tester.tap(
      find.byKey(const Key('poi_result_city-hangzhou-poi-westlake')),
    );
    await tester.pumpAndSettle();

    expect(find.byType(AsyncPlanScreen), findsOneWidget);
    expect(find.byKey(const Key('async_dest_input')), findsOneWidget);
    expect(find.text('西湖'), findsOneWidget);
  });

  testWidgets('explore search stays idle before typing in selection mode', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(_wrap(const TripShellScreen()));
    await tester.pump();

    await tester.tap(find.text('探索'));
    await tester.pumpAndSettle();
    await tester.tap(find.byIcon(Icons.search_rounded).first);
    await tester.pumpAndSettle();

    expect(find.text('搜索城市或地点'), findsOneWidget);
    expect(find.text('开始搜索吧'), findsNothing);
    expect(find.text('城市结果'), findsNothing);
    expect(find.text('相关地点'), findsNothing);
    expect(find.byType(CircularProgressIndicator), findsNothing);
  });

  testWidgets('explore search keeps map covered while keyboard opens', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    tester.view.viewInsets = const FakeViewPadding(bottom: 420);
    addTearDown(tester.view.resetViewInsets);

    await tester.pumpWidget(_wrap(const TripShellScreen()));
    await tester.pump();

    await tester.tap(find.text('探索'));
    await tester.pumpAndSettle();
    expect(find.byType(TripMapCanvas), findsOneWidget);
    expect(
      find.byKey(
        const Key('explore_native_map_paused_background'),
        skipOffstage: false,
      ),
      findsNothing,
    );

    await tester.tap(find.byIcon(Icons.search_rounded).first);
    await tester.pumpAndSettle();

    final inputFinder = find.byKey(const Key('destination_search_input'));
    expect(find.text('搜索城市或地点'), findsOneWidget);
    expect(inputFinder, findsOneWidget);
    expect(find.byType(TripMapCanvas, skipOffstage: false), findsNothing);
    expect(
      find.byKey(
        const Key('explore_native_map_paused_background'),
        skipOffstage: false,
      ),
      findsOneWidget,
    );

    final scaffold = tester.widget<Scaffold>(
      find.ancestor(of: inputFinder, matching: find.byType(Scaffold)),
    );
    expect(scaffold.resizeToAvoidBottomInset, isFalse);

    await tester.tap(inputFinder);
    await tester.pump();

    final searchList = tester.widget<ListView>(
      find.descendant(
        of: find.byType(DestinationSearchScreen),
        matching: find.byType(ListView),
      ),
    );
    expect(searchList.padding, const EdgeInsets.fromLTRB(22, 18, 22, 448));
    expect(tester.takeException(), isNull);

    Navigator.of(tester.element(find.byType(DestinationSearchScreen))).pop();
    await tester.pumpAndSettle();

    expect(find.byType(TripMapCanvas), findsOneWidget);
    expect(
      find.byKey(
        const Key('explore_native_map_paused_background'),
        skipOffstage: false,
      ),
      findsNothing,
    );
  });

  testWidgets('destination search pauses cached explore map from other tabs', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(_wrap(const TripShellScreen()));
    await tester.pump();

    await tester.tap(find.text('探索'));
    await tester.pumpAndSettle();
    expect(find.byType(TripMapCanvas), findsOneWidget);

    await tester.tap(find.text('行程'));
    await tester.pumpAndSettle();
    expect(find.byType(TripMapCanvas, skipOffstage: false), findsOneWidget);

    await tester.tap(find.byKey(const Key('trip_create_fab')));
    await tester.pumpAndSettle();

    expect(find.byType(DestinationSearchScreen), findsOneWidget);
    expect(find.byType(TripMapCanvas, skipOffstage: false), findsNothing);
    expect(
      find.byKey(
        const Key('explore_native_map_paused_background'),
        skipOffstage: false,
      ),
      findsOneWidget,
    );

    Navigator.of(tester.element(find.byType(DestinationSearchScreen))).pop();
    await tester.pumpAndSettle();
    expect(find.byType(TripMapCanvas, skipOffstage: false), findsOneWidget);

    await tester.tap(find.text('车票'));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('ticket_origin_input')));
    await tester.pumpAndSettle();

    expect(find.text('选择出发城市'), findsOneWidget);
    expect(find.byType(TripMapCanvas, skipOffstage: false), findsNothing);
    expect(
      find.byKey(
        const Key('explore_native_map_paused_background'),
        skipOffstage: false,
      ),
      findsOneWidget,
    );
  });

  testWidgets('destination search does not request until explicit submit', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    final api = _CountingMapSearchApi();
    await tester.pumpWidget(
      _wrap(
        const DestinationSearchScreen(initialQuery: '北京'),
        overrides: [apiServiceProvider.overrideWithValue(api)],
      ),
    );
    await tester.pumpAndSettle();

    expect(api.cityQueries, isEmpty);
    expect(api.poiQueries, isEmpty);

    await tester.enterText(
      find.byKey(const Key('destination_search_input')),
      '西湖',
    );
    await tester.pump(const Duration(milliseconds: 500));

    expect(api.cityQueries, isEmpty);
    expect(api.poiQueries, isEmpty);
    expect(find.text('城市结果'), findsNothing);
    expect(find.text('地点结果'), findsNothing);
  });

  testWidgets('destination search keyboard submit requests once', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    final api = _CountingMapSearchApi();
    await tester.pumpWidget(
      _wrap(
        const DestinationSearchScreen(),
        overrides: [apiServiceProvider.overrideWithValue(api)],
      ),
    );
    await tester.pump();

    await tester.enterText(
      find.byKey(const Key('destination_search_input')),
      '西湖',
    );
    await tester.testTextInput.receiveAction(TextInputAction.search);
    await tester.pumpAndSettle();

    expect(api.cityQueries, ['西湖']);
    expect(api.poiQueries, ['西湖']);
    expect(
      find.byKey(const Key('poi_result_city-hangzhou-poi-westlake')),
      findsOneWidget,
    );
  });

  testWidgets('destination search tap submit avoids duplicate requests', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    final api = _CountingMapSearchApi();
    await tester.pumpWidget(
      _wrap(
        const DestinationSearchScreen(),
        overrides: [apiServiceProvider.overrideWithValue(api)],
      ),
    );
    await tester.pump();

    await tester.enterText(
      find.byKey(const Key('destination_search_input')),
      '大连',
    );
    await tester.tap(find.byKey(const Key('submit_destination_query')));
    await tester.pumpAndSettle();

    expect(api.cityQueries, ['大连']);
    expect(api.poiQueries, ['大连']);
    expect(find.text('发现王国主题公园'), findsOneWidget);

    await tester.tap(find.byKey(const Key('submit_destination_query')));
    await tester.pumpAndSettle();

    expect(api.cityQueries, ['大连']);
    expect(api.poiQueries, ['大连']);

    await tester.enterText(
      find.byKey(const Key('destination_search_input')),
      '大连星',
    );
    await tester.pump();

    expect(find.text('发现王国主题公园'), findsNothing);
    expect(api.cityQueries, ['大连']);
    expect(api.poiQueries, ['大连']);

    await tester.tap(find.byKey(const Key('clear_destination_query')));
    await tester.pump();

    expect(api.cityQueries, ['大连']);
    expect(api.poiQueries, ['大连']);
  });

  testWidgets(
    'explore search renders backend-like poi results without layout exceptions',
    (tester) async {
      _useTallTestSurface(tester);
      await tester.pumpWidget(_wrap(const TripShellScreen()));
      await tester.pump();

      await tester.tap(find.text('探索'));
      await tester.pumpAndSettle();
      await tester.tap(find.byIcon(Icons.search_rounded).first);
      await tester.pumpAndSettle();

      expect(find.text('搜索城市或地点'), findsOneWidget);
      await tester.enterText(
        find.byKey(const Key('destination_search_input')),
        '大连',
      );
      await tester.tap(find.byKey(const Key('submit_destination_query')));
      await tester.pumpAndSettle();

      expect(find.text('超长类别标签-用于验证约束表现'), findsOneWidget);
      expect(find.textContaining('金石滩国家旅游度假区滨海东路'), findsOneWidget);
      expect(tester.takeException(), isNull);

      await tester.tap(
        find.byKey(const Key('poi_result_city-dalian-poi-discovery')),
      );
      await tester.pumpAndSettle();

      expect(find.text('发现王国主题公园'), findsWidgets);
      expect(find.textContaining('大连市 · 超长类别标签-用于验证约束表现'), findsOneWidget);
      expect(tester.takeException(), isNull);
    },
  );

  testWidgets('explore search hides raw backend error details', (tester) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(
      _wrap(
        const TripShellScreen(),
        overrides: [
          apiServiceProvider.overrideWithValue(_FailingMapSearchApi()),
        ],
      ),
    );
    await tester.pump();

    await tester.tap(find.text('探索'));
    await tester.pumpAndSettle();
    await tester.tap(find.byIcon(Icons.search_rounded).first);
    await tester.pumpAndSettle();

    await tester.enterText(
      find.byKey(const Key('destination_search_input')),
      '大连',
    );
    await tester.tap(find.byKey(const Key('submit_destination_query')));
    await tester.pumpAndSettle();

    expect(find.text('第三方服务暂时不可用，请稍后再试。'), findsOneWidget);
    expect(find.textContaining('DioException'), findsNothing);
    expect(find.textContaining('status code of 502'), findsNothing);
    expect(find.textContaining('poi providers unavailable'), findsNothing);
  });

  test(
    'location service converts plugin exceptions into unavailable result',
    () async {
      final service = _ThrowingLocationService();

      final result = await service.getCurrentLocation();

      expect(result.isSuccess, isFalse);
      expect(result.failureReason, LocationFailureReason.unavailable);
    },
  );

  testWidgets('topic detail renders real map widgets', (tester) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(
      _wrap(TopicMapDetailScreen(topic: mockTopics.first)),
    );
    await tester.pump();

    expect(find.byType(TripMapCanvas), findsOneWidget);
    expect(find.byKey(const Key('map_poi_west_lake')), findsOneWidget);
  });

  testWidgets('trip map uses compact centered markers', (tester) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(
      _wrap(
        TripMapCanvas(
          pois: const [
            MapPoiMarkerData(
              id: 'p1',
              name: '普通地点',
              coordinate: LatLng(39.0872, 121.7441),
              icon: Icons.place_rounded,
            ),
            MapPoiMarkerData(
              id: 'p2',
              name: '选中地点',
              coordinate: LatLng(39.0882, 121.7451),
              icon: Icons.restaurant_rounded,
            ),
          ],
          currentLocation: dalianMapCenter,
          selectedPoiId: 'p2',
        ),
      ),
    );
    await tester.pump();

    expect(find.byType(TripMapCanvas), findsOneWidget);
    expect(find.byKey(const Key('map_poi_p1')), findsOneWidget);
    expect(find.byKey(const Key('map_poi_p2')), findsOneWidget);
    expect(find.byKey(const Key('map_current_location')), findsOneWidget);

    final firstMarker = tester.widget<MapPoiMarker>(
      find.byKey(const Key('map_poi_p1')),
    );
    final selectedMarker = tester.widget<MapPoiMarker>(
      find.byKey(const Key('map_poi_p2')),
    );
    expect(firstMarker.selected, isFalse);
    expect(selectedMarker.selected, isTrue);
  });

  testWidgets('trip home shows user travel plans and opens async detail', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(
      _wrap(
        const TripShellScreen(),
        overrides: [apiServiceProvider.overrideWithValue(_HomePlansApi())],
      ),
    );
    await tester.pump();
    await tester.pump();

    expect(find.text('我的计划'), findsOneWidget);
    expect(find.text('杭州周末松弛计划'), findsOneWidget);
    expect(find.text('阶段摘要：杭州周末安排已整理。'), findsOneWidget);
    expect(find.textContaining('用户输入结构'), findsNothing);
    expect(find.text('生成中'), findsOneWidget);
    expect(find.text('北京到大连车票规划'), findsNothing);
    expect(find.text('失败任务'), findsNothing);
    expect(find.byKey(const Key('plan_card_trip-plan-1')), findsOneWidget);

    await tester.tap(find.byKey(const Key('plan_card_trip-plan-1')));
    await tester.pumpAndSettle();

    expect(find.byType(AsyncPlanScreen), findsOneWidget);
    expect(find.text('杭州周末松弛计划'), findsWidgets);
  });

  testWidgets('trip home pull refresh reloads travel plans from backend', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    final api = _RefreshableHomePlansApi();
    await tester.pumpWidget(
      _wrap(
        const TripShellScreen(),
        overrides: [apiServiceProvider.overrideWithValue(api)],
      ),
    );
    await tester.pump();
    await tester.pump();

    expect(find.text('旧行程计划'), findsOneWidget);
    expect(find.text('刷新后的行程'), findsNothing);

    final refreshState = tester.state<RefreshIndicatorState>(
      find.byKey(const Key('trip_home_refresh')),
    );
    final refresh = refreshState.show();
    await tester.pump();
    await tester.pump(const Duration(seconds: 1));
    await refresh;
    await tester.pumpAndSettle();

    expect(api.forceRefreshes, contains(true));
    expect(find.text('旧行程计划'), findsNothing);
    expect(find.text('刷新后的行程'), findsOneWidget);
  });

  testWidgets('trip home filters placeholder and agent-like plan titles', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(
      _wrap(
        const TripShellScreen(),
        overrides: [apiServiceProvider.overrideWithValue(_BadTitlePlansApi())],
      ),
    );
    await tester.pump();
    await tester.pump();

    expect(find.text('---'), findsNothing);
    expect(find.textContaining('好的！让我先加载'), findsNothing);
    expect(find.text('杭州周末游旅行规划'), findsOneWidget);
    expect(find.text('大连旅行规划'), findsOneWidget);
  });

  testWidgets('async home screen shows plan and query controls', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(
      _wrap(
        const AsyncPlanScreen(),
        overrides: [
          apiServiceProvider.overrideWithValue(_FakeAsyncApiService()),
        ],
      ),
    );
    await tester.pump();

    expect(find.text('简旅规划'), findsOneWidget);
    expect(find.text('创建旅行规划'), findsOneWidget);
    expect(find.text('开始规划'), findsOneWidget);
    expect(find.byType(FloatingActionButton), findsNothing);
    expect(find.byType(AdvancedDrawer), findsOneWidget);
    final drawer = tester.widget<AdvancedDrawer>(find.byType(AdvancedDrawer));
    expect(drawer.disabledGestures, isTrue);
    expect(find.byType(DraggableScrollableSheet), findsOneWidget);
    expect(find.byKey(const Key('async_plan_sheet')), findsOneWidget);
    expect(find.byKey(const Key('async_plan_sheet_scroll')), findsOneWidget);
    expect(find.byKey(const Key('async_plan_background_map')), findsOneWidget);
    expect(find.byKey(const Key('async_plan_scroll')), findsNothing);
    expect(find.byType(TripPlanningMapCanvas), findsOneWidget);
    expect(
      find.byKey(const Key('async_plan_focus_map_button')),
      findsOneWidget,
    );
    expect(find.byKey(const Key('async_plan_zoom_in_button')), findsOneWidget);
    expect(find.byKey(const Key('async_plan_zoom_out_button')), findsOneWidget);

    await tester.tap(find.byTooltip('打开任务抽屉'));
    await tester.pumpAndSettle();

    expect(find.text('任务状态'), findsWidgets);
    expect(find.text('还没有任务'), findsOneWidget);
  });

  testWidgets('async plan date range picker writes date into prompt', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(
      _wrap(
        const AsyncPlanScreen(),
        overrides: [
          apiServiceProvider.overrideWithValue(_FakeAsyncApiService()),
        ],
      ),
    );
    await tester.pump();

    await tester.tap(find.byKey(const Key('async_date_range_selector')));
    await tester.pumpAndSettle();
    await tester.tap(find.text('确定').last);
    await tester.pumpAndSettle();

    final today = DateUtils.dateOnly(DateTime.now());
    final end = today.add(const Duration(days: 3));
    final expected = '${_formatTestDate(today)} - ${_formatTestDate(end)}';

    expect(find.text(expected), findsWidgets);
    expect(find.textContaining(expected), findsWidgets);
  });

  testWidgets('async drawer opens account screen from bottom entry', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(
      _wrap(
        const AsyncPlanScreen(),
        overrides: [
          apiServiceProvider.overrideWithValue(_FakeAsyncApiService()),
        ],
      ),
    );
    await tester.pump();

    await tester.tap(find.byTooltip('打开任务抽屉'));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('async_drawer_profile_entry')));
    await tester.pumpAndSettle();

    expect(find.text('简旅用户'), findsOneWidget);
    expect(find.text('个人账户'), findsOneWidget);
    expect(find.text('消息中心'), findsOneWidget);
    expect(find.text('安全和隐私'), findsOneWidget);
  });

  testWidgets('async page submits a plan and renders queried result', (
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
      queryTasks: [
        AsyncTask(
          asyncId: 'async-submit',
          status: 'succeeded',
          chunks: const [
            AsyncTaskChunk(type: 'text', content: '好的'),
            AsyncTaskChunk(
              type: 'tool',
              content: '正在调用规划工具',
              toolName: 'planner',
            ),
          ],
          result: '',
          tripRoute: _sampleTripRoute,
        ),
      ],
    );

    await tester.pumpWidget(
      _wrap(
        const AsyncPlanScreen(),
        overrides: [apiServiceProvider.overrideWithValue(api)],
      ),
    );
    await tester.pump();

    await tester.enterText(find.byKey(const Key('async_dest_input')), '杭州三日游');
    await tester.tap(find.byKey(const Key('async_submit_button')));
    await tester.pump();
    await tester.pump();

    expect(api.createdPrompts, isEmpty);
    expect(api.createdTripRequests.single.dest, '杭州三日游');
    expect(api.queryCount, 1);
    expect(find.text('async-submit'), findsNothing);
    expect(find.text('Agent 节点图'), findsNothing);
    expect(find.text('规划过程'), findsNothing);
    expect(find.text('好的'), findsNothing);
    expect(find.text('正在调用规划工具', findRichText: true), findsNothing);
    expect(find.text('杭州路线地图'), findsOneWidget);
    expect(find.text('西湖'), findsWidgets);
    expect(find.text('灵隐寺'), findsWidgets);
    expect(find.text('补充组件'), findsNothing);
    expect(find.byKey(const Key('async_plan_sheet')), findsOneWidget);
    expect(find.byKey(const Key('async_plan_sheet_scroll')), findsOneWidget);
    expect(find.byKey(const Key('async_plan_background_map')), findsOneWidget);
    expect(find.byKey(const Key('trip_route_day_0')), findsOneWidget);
    expect(find.byType(DraggableScrollableSheet), findsOneWidget);
    expect(find.byType(TripPlanningMapCanvas), findsOneWidget);
    expect(find.byType(TripMapCanvas), findsNothing);
    expect(find.byType(TripRouteMapLayer), findsNothing);
    expect(find.byType(TripRouteDetailsView), findsOneWidget);
    expect(find.byType(TripRouteMapView), findsNothing);
    expect(
      find.byKey(const Key('trip_route_map_stop_day1_stop1')),
      findsOneWidget,
    );

    await tester.tap(find.byTooltip('打开任务抽屉'));
    await tester.pumpAndSettle();

    expect(find.textContaining('杭州三日游'), findsWidgets);
    expect(find.text('已完成'), findsWidgets);
    expect(find.textContaining('年'), findsWidgets);
  });

  testWidgets('async page renders text-only result through preset html plan', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    final api = _FakeAsyncApiService(
      createTask: const AsyncTask(
        asyncId: 'text-only-id',
        status: 'pending',
        chunks: [],
        result: '',
      ),
      queryTasks: const [
        AsyncTask(
          asyncId: 'text-only-id',
          status: 'succeeded',
          chunks: [AsyncTaskChunk(type: 'text', content: '北京至大连出行方案')],
          result: '''
# 北京至大连出行方案

⚠️ 重要提示：数据不可用声明
当前系统无法访问实时的 12306 票务数据。以下是结构化推演。

## 推荐方案
方案 A：北京南 -> 沈阳北 -> 大连北
- 耗时：约 6 小时
- 风险：中转票源需要复核
''',
        ),
      ],
    );

    await tester.pumpWidget(
      _wrap(
        const AsyncPlanScreen(),
        overrides: [apiServiceProvider.overrideWithValue(api)],
      ),
    );
    await tester.pump();

    await tester.enterText(
      find.byKey(const Key('async_dest_input')),
      '北京到大连车票',
    );
    await tester.tap(find.byKey(const Key('async_submit_button')));
    await tester.pump();
    await tester.pump();

    expect(find.textContaining('北京至大连出行方案'), findsWidgets);
    expect(find.textContaining('数据不可用声明'), findsOneWidget);
    expect(find.textContaining('方案 A：北京南 -> 沈阳北 -> 大连北'), findsOneWidget);
    expect(find.textContaining('**'), findsNothing);
    expect(find.textContaining('# 北京至大连出行方案'), findsNothing);
    expect(find.text('补充组件'), findsNothing);
  });

  testWidgets('ticket async page shows dedicated running steps', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    final api = _FakeAsyncApiService(
      createTask: const AsyncTask(
        asyncId: 'ticket-running',
        status: 'pending',
        chunks: [],
        result: '',
      ),
      queryTasks: const [
        AsyncTask(
          asyncId: 'ticket-running',
          status: 'running',
          chunks: [
            AsyncTaskChunk(
              type: 'tool',
              content: '正在调用车票工具',
              toolName: 'search_direct_tickets',
            ),
          ],
          result: '',
        ),
      ],
    );

    await tester.pumpWidget(
      _wrap(
        TicketAsyncPlanScreen(request: _sampleTicketRequest()),
        overrides: [apiServiceProvider.overrideWithValue(api)],
      ),
    );
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 100));

    expect(api.createdTicketRequests, hasLength(1));
    expect(find.text('Agent 查询票源'), findsOneWidget);
    expect(find.text('校验方案'), findsOneWidget);
    expect(find.text('整理结果'), findsOneWidget);
    expect(find.text('简旅异步规划'), findsNothing);
    expect(find.text('Agent 节点图'), findsNothing);
    expect(find.byTooltip('打开任务抽屉'), findsNothing);
  });

  testWidgets('ticket async page renders ticket choices result', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    final api = _FakeAsyncApiService(
      createTask: const AsyncTask(
        asyncId: 'ticket-success',
        status: 'pending',
        chunks: [],
        result: '',
      ),
      queryTasks: [
        const AsyncTask(
          asyncId: 'ticket-success',
          status: 'succeeded',
          chunks: [],
          result: '',
          ticketChoices: TicketChoicesPayload(
            choices: [
              TicketChoice(
                dest: '北京南',
                arrival: '大连北',
                time: '2026-07-10 08:20-12:10',
                trainNumber: 'G123',
                seat: '二等座',
                price: '553元',
                segments: [
                  TicketSegment(
                    from: '北京南',
                    to: '南京南',
                    trainNumber: 'G123',
                    time: '2026-07-10 08:20-12:10',
                  ),
                  TicketSegment(
                    from: '南京南',
                    to: '大连北',
                    trainNumber: 'G456',
                    time: '2026-07-10 13:00-16:10',
                  ),
                ],
              ),
            ],
          ),
        ),
      ],
    );

    await tester.pumpWidget(
      _wrap(
        TicketAsyncPlanScreen(request: _sampleTicketRequest()),
        overrides: [apiServiceProvider.overrideWithValue(api)],
      ),
    );
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.textContaining('北京南 -> 大连北'), findsOneWidget);
    expect(find.textContaining('北京南 -> 南京南'), findsOneWidget);
    expect(find.textContaining('南京南 -> 大连北'), findsOneWidget);
    expect(find.textContaining('2026-07-10 08:20-12:10'), findsOneWidget);
    expect(find.textContaining('553元'), findsOneWidget);
  });

  testWidgets('ticket async page shows structured result repair status', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    final api = _FakeAsyncApiService(
      createTask: const AsyncTask(
        asyncId: 'ticket-repairing',
        status: 'running',
        chunks: [],
        result: '',
      ),
      queryTasks: const [
        AsyncTask(
          asyncId: 'ticket-repairing',
          status: 'running',
          chunks: [AsyncTaskChunk(type: 'text', content: '首次结构化输出无效')],
          result: '',
          ticketChoicesError: StructuredResultError(
            type: 'ticket_choices',
            message: 'choices must not be empty',
            attempt: 1,
          ),
        ),
      ],
    );

    await tester.pumpWidget(
      _wrap(
        TicketAsyncPlanScreen(request: _sampleTicketRequest()),
        overrides: [apiServiceProvider.overrideWithValue(api)],
      ),
    );
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('正在修复车票方案格式'), findsOneWidget);
    expect(find.textContaining('第 1 次修复中'), findsOneWidget);
  });

  testWidgets(
    'ticket async page shows failure and retries structured request',
    (tester) async {
      _useTallTestSurface(tester);
      final api = _FakeAsyncApiService(
        createTask: const AsyncTask(
          asyncId: 'ticket-fail',
          status: 'running',
          chunks: [],
          result: '',
        ),
        queryError: const ApiEnvelopeException(
          errcode: 60001,
          errmsg: 'llm service error',
          data: null,
        ),
      );

      await tester.pumpWidget(
        _wrap(
          TicketAsyncPlanScreen(request: _sampleTicketRequest()),
          overrides: [apiServiceProvider.overrideWithValue(api)],
        ),
      );
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 100));

      expect(find.text('车票查询失败'), findsOneWidget);
      expect(
        find.byKey(const Key('ticket_async_retry_button')),
        findsOneWidget,
      );
      expect(api.createdTicketRequests, hasLength(1));

      await tester.tap(find.byKey(const Key('ticket_async_retry_button')));
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 100));

      expect(api.createdTicketRequests, hasLength(2));
    },
  );

  testWidgets('async drawer selection refreshes a task once', (tester) async {
    _useTallTestSurface(tester);
    final api = _FakeAsyncApiService(
      createTask: const AsyncTask(
        asyncId: 'manual-id',
        status: 'running',
        chunks: [],
        result: '',
      ),
      queryTasks: [
        AsyncTask(
          asyncId: 'manual-id',
          status: 'succeeded',
          chunks: [AsyncTaskChunk(type: 'text', content: '首次查询')],
          result: '',
          tripRoute: _sampleTripRoute,
        ),
        AsyncTask(
          asyncId: 'manual-id',
          status: 'succeeded',
          chunks: [AsyncTaskChunk(type: 'text', content: '再次查询')],
          result: '',
          tripRoute: _sampleTripRoute,
        ),
      ],
    );

    await tester.pumpWidget(
      _wrap(
        const AsyncPlanScreen(),
        overrides: [apiServiceProvider.overrideWithValue(api)],
      ),
    );
    await tester.pump();

    await tester.enterText(find.byKey(const Key('async_dest_input')), '抽屉刷新测试');
    await tester.tap(find.byKey(const Key('async_submit_button')));
    await tester.pump();
    await tester.pump(const Duration(seconds: 1));

    expect(api.queriedIds, ['manual-id']);
    expect(find.text('杭州路线地图'), findsOneWidget);

    await tester.tap(find.byTooltip('打开任务抽屉'));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('async_task_manual-id')));
    await tester.pump();
    await tester.pump(const Duration(seconds: 1));

    expect(api.queriedIds, ['manual-id', 'manual-id']);
    expect(find.text('杭州路线地图'), findsOneWidget);
  });

  testWidgets(
    'async query failure shows toast and retry without raw backend details',
    (tester) async {
      _useTallTestSurface(tester);
      final api = _FakeAsyncApiService(
        createTask: const AsyncTask(
          asyncId: 'fail-id',
          status: 'running',
          chunks: [],
          result: '',
        ),
        queryError: const ApiEnvelopeException(
          errcode: 60001,
          errmsg: 'llm service error',
          data: null,
        ),
      );

      await tester.pumpWidget(
        _wrap(
          const AsyncPlanScreen(),
          overrides: [apiServiceProvider.overrideWithValue(api)],
        ),
      );
      await tester.pump();

      await tester.enterText(
        find.byKey(const Key('async_dest_input')),
        '失败提示测试',
      );
      await tester.tap(find.byKey(const Key('async_submit_button')));
      await tester.pump();
      await tester.pump(const Duration(seconds: 1));

      expect(find.text('查询失败', skipOffstage: false), findsOneWidget);
      expect(
        find.text('大模型服务返回错误，请检查 API Key、模型名称或稍后重试。', skipOffstage: false),
        findsOneWidget,
      );
      expect(find.text('查询没有成功'), findsOneWidget);
      expect(find.text('重试'), findsOneWidget);
      expect(find.textContaining('llm service error'), findsNothing);
      expect(find.textContaining('60001'), findsNothing);

      await _cleanUpToasts(tester);
    },
  );

  testWidgets('async page polls every 25 seconds until completed', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    final api = _FakeAsyncApiService(
      createTask: const AsyncTask(
        asyncId: 'poll-id',
        status: 'pending',
        chunks: [],
        result: '',
      ),
      queryTasks: [
        const AsyncTask(
          asyncId: 'poll-id',
          status: 'pending',
          chunks: [],
          result: '',
        ),
        const AsyncTask(
          asyncId: 'poll-id',
          status: 'running',
          chunks: [AsyncTaskChunk(type: 'text', content: '自动查询中')],
          result: '自动查询中',
        ),
        AsyncTask(
          asyncId: 'poll-id',
          status: 'succeeded',
          chunks: [AsyncTaskChunk(type: 'text', content: '自动查询完成')],
          result: '',
          tripRoute: _sampleTripRoute,
        ),
      ],
    );

    await tester.pumpWidget(
      _wrap(
        const AsyncPlanScreen(),
        overrides: [apiServiceProvider.overrideWithValue(api)],
      ),
    );
    await tester.pump();

    await tester.enterText(find.byKey(const Key('async_dest_input')), '自动轮询测试');
    await tester.tap(find.byKey(const Key('async_submit_button')));
    await tester.pump();
    await tester.pump();

    expect(api.queryCount, 1);

    await tester.pump(const Duration(seconds: 24));
    await tester.pump();
    expect(api.queryCount, 1);

    await tester.pump(const Duration(seconds: 1));
    await tester.pump();
    expect(api.queryCount, 2);
    expect(find.text('正在整理路线'), findsOneWidget);

    await tester.pump(const Duration(seconds: 25));
    await tester.pump();
    expect(api.queryCount, 3);
    expect(find.text('杭州路线地图'), findsOneWidget);

    await tester.pump(const Duration(seconds: 25));
    await tester.pump();
    expect(api.queryCount, 3);
  });

  testWidgets('message center renders empty state', (tester) async {
    await tester.pumpWidget(_wrap(const MessageCenterScreen()));
    await tester.pump();

    expect(find.text('消息中心'), findsOneWidget);
    expect(find.text('还没有消息'), findsOneWidget);
    expect(find.text('异步规划完成或失败后会出现在这里。'), findsOneWidget);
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

  testWidgets('chat screen renders empty state and initial prompt', (
    tester,
  ) async {
    await tester.pumpWidget(
      _wrap(const ChatScreen(initialPrompt: '帮我看看青岛三天怎么玩')),
    );
    await tester.pump();

    expect(find.text('把想法交给简旅 Agent'), findsOneWidget);
    expect(find.text('问路线、车票、天气或酒店...'), findsOneWidget);
    expect(find.text('帮我看看青岛三天怎么玩'), findsOneWidget);
  });

  testWidgets('profile message and notification entries open local screens', (
    tester,
  ) async {
    _useTallTestSurface(tester);
    await tester.pumpWidget(_wrap(const UserProfileScreen()));
    await tester.pump();

    await tester.tap(find.text('消息中心'));
    await tester.pumpAndSettle();
    expect(find.byType(MessageCenterScreen), findsOneWidget);
    expect(find.text('还没有消息'), findsOneWidget);

    Navigator.of(tester.element(find.byType(MessageCenterScreen))).pop();
    await tester.pumpAndSettle();

    await tester.scrollUntilVisible(
      find.text('通知'),
      240,
      scrollable: find.byType(Scrollable).first,
    );
    await tester.tap(find.text('通知'));
    await tester.pumpAndSettle();
    expect(find.byType(NotificationSettingsScreen), findsOneWidget);
    expect(find.text('任务结果通知'), findsOneWidget);
  });

  testWidgets('travel GenUI cards render with dense travel data', (
    tester,
  ) async {
    await tester.pumpWidget(
      _wrap(
        const SingleChildScrollView(
          child: Padding(
            padding: EdgeInsets.all(16),
            child: Column(
              children: [
                TicketCardView(
                  trainNumber: 'G1234',
                  departure: '北京南站超长站名测试',
                  arrival: '上海虹桥站超长站名测试',
                  departureTime: '08:12',
                  arrivalTime: '13:36',
                  duration: '5小时24分',
                  price: '¥553起',
                  seatsAvailable: '二等座充足，一等座少量',
                ),
                WeatherCardView(
                  city: '杭州',
                  temperature: '26℃',
                  condition: '小雨转多云',
                  humidity: '湿度 78%',
                  wind: '东风 3级',
                ),
                TripSearchFormView(
                  fromCity: '上海',
                  toCity: '成都',
                  date: '明天',
                  passengers: '2',
                ),
                TravelRouteMap(
                  title: '西湖路线',
                  summary: '逐步显示路线点',
                  activeIndex: 1,
                  points: [
                    RouteMapPoint(
                      id: 'a',
                      name: '断桥',
                      subtitle: '起点',
                      lat: 30.2587,
                      lng: 120.1494,
                    ),
                    RouteMapPoint(
                      id: 'b',
                      name: '苏堤',
                      subtitle: '第二站',
                      lat: 30.2445,
                      lng: 120.1430,
                    ),
                  ],
                ),
                TravelRouteMap(
                  title: '无坐标路线',
                  points: [
                    RouteMapPoint(id: 'c', name: '午餐'),
                    RouteMapPoint(id: 'd', name: '茶馆'),
                  ],
                ),
              ],
            ),
          ),
        ),
      ),
    );

    expect(find.text('G1234'), findsOneWidget);
    expect(find.text('杭州'), findsOneWidget);
    expect(find.text('旅行搜索'), findsOneWidget);
    expect(find.text('西湖路线'), findsOneWidget);
    expect(find.text('无坐标路线'), findsOneWidget);
    expect(find.byType(TripRouteMapLayer), findsOneWidget);
    expect(find.byKey(const Key('trip_route_map_stop_a')), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('trip search form submits the latest edited values', (
    tester,
  ) async {
    Map<String, Object?>? submitted;
    await tester.pumpWidget(
      _wrap(
        Scaffold(
          body: SingleChildScrollView(
            child: TripSearchFormView(
              fromCity: '上海',
              toCity: '成都',
              date: '明天',
              passengers: '2',
              onSubmit: (value) => submitted = value,
            ),
          ),
        ),
      ),
    );

    await tester.enterText(find.widgetWithText(TextFormField, '出发地'), '北京');
    await tester.enterText(find.widgetWithText(TextFormField, '目的地'), '杭州');
    await tester.enterText(find.widgetWithText(TextFormField, '日期'), '周五');
    await tester.enterText(find.widgetWithText(TextFormField, '人数'), '3');
    await tester.ensureVisible(
      find.byKey(const Key('trip_search_submit_button')),
    );
    await tester.tap(find.byKey(const Key('trip_search_submit_button')));
    await tester.pump();

    expect(submitted, isNotNull);
    expect(submitted!['fromCity'], '北京');
    expect(submitted!['toCity'], '杭州');
    expect(submitted!['date'], '周五');
    expect(submitted!['passengers'], '3');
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

Widget _wrapApp({List<Override> overrides = const []}) {
  return ProviderScope(
    overrides: [
      apiServiceProvider.overrideWithValue(_AuthenticatedApi()),
      localNotificationServiceProvider.overrideWithValue(
        _TestNotificationService(),
      ),
      ...overrides,
    ],
    child: const MyApp(),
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
  await tester.pump(const Duration(milliseconds: 500));
}

String _formatTestDate(DateTime value) {
  String two(int number) => number.toString().padLeft(2, '0');
  return '${value.year}年${two(value.month)}月${two(value.day)}日';
}

TicketPlanRequest _sampleTicketRequest() {
  return const TicketPlanRequest(
    origin: '北京南',
    destination: '大连北',
    travelDate: '2026-07-10',
    displayDate: '2026年07月10日',
    objective: '查询车票',
    preference: '价格优先',
    acceptTransfer: true,
    seat: '二等座',
  );
}

const _sampleTripRoute = TripRoutePayload(
  destination: '杭州市',
  title: '杭州路线地图',
  summary: '围绕西湖和灵隐寺安排的轻量路线。',
  days: [
    TripRouteDay(
      date: '2026-07-10',
      label: 'Day 1',
      theme: '西湖慢游',
      stops: [
        TripRouteStop(
          id: 'day1_stop1',
          index: 1,
          name: '西湖',
          category: '自然风光',
          startTime: '09:00',
          endTime: '11:30',
          duration: '2.5 小时',
          description: '适合上午沿湖慢逛。',
          lat: 30.246,
          lng: 120.1406,
        ),
        TripRouteStop(
          id: 'day1_stop2',
          index: 2,
          name: '灵隐寺',
          category: '历史古建',
          startTime: '14:00',
          endTime: '16:00',
          duration: '2 小时',
          description: '下午前往寺院和飞来峰区域。',
          lat: 30.2401,
          lng: 120.1023,
        ),
      ],
      segments: [
        TripRouteSegment(
          fromId: 'day1_stop1',
          toId: 'day1_stop2',
          mode: '打车',
          duration: '25 分钟',
          distanceMeters: 7600,
        ),
      ],
    ),
  ],
  sourceStatus: TripRouteSourceStatus(
    liveDataAvailable: true,
    description: '基于可用地点信息生成。',
  ),
);

const _dalianTripRouteWithoutTitle = TripRoutePayload(
  destination: '大连',
  title: '',
  summary: '大连轻量路线。',
  days: [
    TripRouteDay(
      date: '2026-07-10',
      label: 'Day 1',
      theme: '海边慢游',
      stops: [
        TripRouteStop(
          id: 'dalian_stop_1',
          index: 1,
          name: '星海广场',
          category: '城市地标',
          startTime: '09:00',
          endTime: '11:00',
          duration: '2 小时',
          description: '适合上午散步。',
          lat: 38.8804,
          lng: 121.5872,
        ),
      ],
      segments: [],
    ),
  ],
);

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
    bool forceRefresh = false,
  }) async {
    return const AsyncTaskList(tasks: []);
  }

  @override
  Future<void> deleteAsyncTask(String asyncId) async {}

  @override
  Future<CitySearchResponse> searchCities(String query) async {
    final keyword = query.trim();
    if (keyword.isEmpty) {
      return const CitySearchResponse(
        cities: [],
        partial: false,
        sourceStatus: {},
      );
    }
    final cities = _fakeCities.where((city) {
      final haystacks = [
        city.name,
        city.displayName,
        city.province,
        city.district,
      ];
      return haystacks.any((value) => value.contains(keyword));
    }).toList();
    return CitySearchResponse(
      cities: cities,
      partial: false,
      sourceStatus: const {},
    );
  }

  @override
  Future<PoiSearchResponse> searchPois(
    String query, {
    String? cityId,
    String? cityName,
  }) async {
    final keyword = query.trim();
    if (keyword.isEmpty) {
      return const PoiSearchResponse(
        pois: [],
        partial: false,
        sourceStatus: {},
      );
    }
    final pois = _fakePois.where((poi) {
      final matchesQuery = [
        poi.name,
        poi.address,
        poi.cityName,
        poi.category,
      ].any((value) => value.contains(keyword));
      final matchesCity =
          (cityId == null || cityId.isEmpty || poi.poiId.startsWith(cityId)) &&
          (cityName == null ||
              cityName.isEmpty ||
              poi.cityName.contains(cityName));
      return matchesQuery && matchesCity;
    }).toList();
    return PoiSearchResponse(
      pois: pois,
      partial: false,
      sourceStatus: const {},
    );
  }

  @override
  Future<PoiSearchResponse> searchNearbyPois({
    required double lat,
    required double lng,
    int radius = 1500,
    String? category,
  }) async {
    final normalizedCategory = (category ?? '').trim();
    final pois = _fakeNearbyPois.where((poi) {
      if (normalizedCategory.isEmpty) {
        return true;
      }
      return poi.category.contains(normalizedCategory);
    }).toList();
    return PoiSearchResponse(
      pois: pois,
      partial: false,
      sourceStatus: const {},
    );
  }

  @override
  Future<PoiSearchResult> getPoiDetail(String poiId) async {
    return _fakePois.firstWhere(
      (poi) => poi.poiId == poiId,
      orElse: () => _fakeNearbyPois.firstWhere((poi) => poi.poiId == poiId),
    );
  }
}

class _CountingMapSearchApi extends _AuthenticatedApi {
  final cityQueries = <String>[];
  final poiQueries = <String>[];

  @override
  Future<CitySearchResponse> searchCities(String query) async {
    cityQueries.add(query.trim());
    return super.searchCities(query);
  }

  @override
  Future<PoiSearchResponse> searchPois(
    String query, {
    String? cityId,
    String? cityName,
  }) async {
    poiQueries.add(query.trim());
    return super.searchPois(query, cityId: cityId, cityName: cityName);
  }
}

class _HomePlansApi extends _AuthenticatedApi {
  @override
  Future<AsyncTaskList> listAsyncTasks({
    int page = 1,
    int pageSize = 20,
    bool forceRefresh = false,
  }) async {
    return AsyncTaskList(
      tasks: [
        AsyncTask(
          asyncId: 'trip-plan-1',
          planType: 'trip_async_plan',
          status: 'succeeded',
          title: '杭州周末松弛计划',
          prompt: '用户输入结构 JSON：{"dest":"杭州"}',
          currentSummary: '阶段摘要：杭州周末安排已整理。',
          chunks: const [],
          result: '西湖和灵隐寺轻松两日游。',
          presentation: const {
            'presentation_schema_version': 'async_plan_v1',
            'plan_type': 'travel_plan',
            'title': '杭州周末松弛计划',
            'summary': '西湖、灵隐寺和咖啡馆，两天不赶路。',
            'notices': [],
            'ticket_options': [],
            'timeline_sections': [
              {
                'title': '第一天',
                'subtitle': '西湖慢走',
                'items': [
                  {'title': '西湖'},
                  {'title': '湖滨咖啡'},
                ],
              },
            ],
          },
          updatedAt: DateTime(2026, 7, 3, 10, 20),
        ),
        const AsyncTask(
          asyncId: 'trip-plan-running',
          planType: 'trip_async_plan',
          status: 'running',
          title: '苏州园林一日',
          chunks: [],
          result: '',
        ),
        const AsyncTask(
          asyncId: 'ticket-plan-1',
          planType: 'ticket_async_plan',
          status: 'succeeded',
          title: '北京到大连车票规划',
          chunks: [],
          result: '',
        ),
        const AsyncTask(
          asyncId: 'failed-plan-1',
          planType: 'async_plan',
          status: 'failed',
          title: '失败任务',
          chunks: [],
          result: '',
        ),
      ],
    );
  }

  @override
  Future<AsyncTask> getAsyncTask(
    String asyncId, {
    bool forceRefresh = false,
  }) async {
    return AsyncTask(
      asyncId: asyncId,
      planType: 'async_plan',
      status: 'succeeded',
      title: '杭州周末松弛计划',
      chunks: const [],
      result: '西湖和灵隐寺轻松两日游。',
    );
  }
}

class _RefreshableHomePlansApi extends _AuthenticatedApi {
  bool _refreshed = false;
  final List<bool> forceRefreshes = [];

  @override
  Future<AsyncTaskList> listAsyncTasks({
    int page = 1,
    int pageSize = 20,
    bool forceRefresh = false,
  }) async {
    forceRefreshes.add(forceRefresh);
    if (forceRefresh) {
      _refreshed = true;
    }
    return AsyncTaskList(
      tasks: [
        AsyncTask(
          asyncId: _refreshed ? 'refreshed-trip-plan' : 'old-trip-plan',
          planType: 'trip_async_plan',
          status: 'succeeded',
          title: _refreshed ? '刷新后的行程' : '旧行程计划',
          prompt: '帮我规划杭州周末游',
          chunks: const [],
          result: _refreshed ? '服务端刷新后的行程。' : '本地已有行程。',
          updatedAt: DateTime(2026, 7, _refreshed ? 4 : 3, 10, 20),
        ),
      ],
    );
  }
}

class _BadTitlePlansApi extends _AuthenticatedApi {
  @override
  Future<AsyncTaskList> listAsyncTasks({
    int page = 1,
    int pageSize = 20,
    bool forceRefresh = false,
  }) async {
    return const AsyncTaskList(
      tasks: [
        AsyncTask(
          asyncId: 'placeholder-title-plan',
          planType: 'trip_async_plan',
          status: 'succeeded',
          title: '---',
          prompt: '帮我规划杭州周末游',
          chunks: [],
          result: '西湖和灵隐寺轻松两日游。',
        ),
        AsyncTask(
          asyncId: 'agent-title-plan',
          planType: 'trip_async_plan',
          status: 'succeeded',
          title: '好的！让我先加载相关的旅行规划技能，并查询大连的城市信息。',
          prompt: '目的地是大连',
          chunks: [],
          result: '大连海边慢游。',
          tripRoute: _dalianTripRouteWithoutTitle,
        ),
      ],
    );
  }
}

const _fakeCities = <CitySearchResult>[
  CitySearchResult(
    cityId: 'city-dalian',
    name: '大连市',
    displayName: '中国辽宁省大连市',
    province: '辽宁省',
    district: '大连市',
    lat: 38.9140,
    lng: 121.6147,
  ),
  CitySearchResult(
    cityId: 'city-beijing',
    name: '北京',
    displayName: '中国北京市',
    province: '北京市',
    district: '北京市',
    lat: 39.9042,
    lng: 116.4074,
  ),
  CitySearchResult(
    cityId: 'city-shanghai',
    name: '上海',
    displayName: '中国上海市',
    province: '上海市',
    district: '上海市',
    lat: 31.2304,
    lng: 121.4737,
  ),
  CitySearchResult(
    cityId: 'city-hangzhou',
    name: '杭州',
    displayName: '中国浙江省杭州市',
    province: '浙江省',
    district: '杭州市',
    lat: 30.2741,
    lng: 120.1551,
  ),
];

const _fakePois = <PoiSearchResult>[
  PoiSearchResult(
    poiId: 'city-hangzhou-poi-westlake',
    source: 'amap',
    name: '西湖',
    address: '杭州市西湖区龙井路1号',
    cityName: '杭州',
    category: '景点',
    lat: 30.2431,
    lng: 120.1500,
    distanceMeters: 1200,
    province: '浙江省',
    district: '西湖区',
  ),
  PoiSearchResult(
    poiId: 'city-dalian-poi-daheishan',
    source: 'amap',
    name: '大黑山景区',
    address: '大连市金州区凤祥路',
    cityName: '大连',
    category: '景点',
    lat: 39.1056,
    lng: 121.7904,
    distanceMeters: 2600,
    province: '辽宁省',
    district: '金州区',
  ),
  PoiSearchResult(
    poiId: 'city-dalian-poi-discovery',
    source: 'amap',
    name: '发现王国主题公园',
    address: '大连市金石滩国家旅游度假区滨海东路与黄金海岸交汇处游客服务中心',
    cityName: '大连市',
    category: '超长类别标签-用于验证约束表现',
    lat: 39.0866,
    lng: 121.9540,
    distanceMeters: 16800,
    province: '辽宁省',
    district: '金州区',
  ),
];

const _fakeNearbyPois = <PoiSearchResult>[
  PoiSearchResult(
    poiId: 'nearby-daheishan',
    source: 'amap',
    name: '大黑山景区',
    address: '大连市金州区凤祥路',
    cityName: '大连市',
    category: '景点',
    lat: 39.1056,
    lng: 121.7904,
    distanceMeters: 980,
    province: '辽宁省',
    district: '金州区',
  ),
  PoiSearchResult(
    poiId: 'nearby-discovery',
    source: 'amap',
    name: '发现王国主题公园',
    address: '大连市金石滩国家旅游度假区',
    cityName: '大连市',
    category: '景点',
    lat: 39.0866,
    lng: 121.9540,
    distanceMeters: 1600,
    province: '辽宁省',
    district: '金州区',
    photos: [PoiPhoto(title: '发现王国', url: 'https://example.com/discovery.jpg')],
  ),
];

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

class _RegistrationApi extends ApiService {
  _RegistrationApi({this.publicOpen = false});

  final bool publicOpen;
  String? lastInviteCode;
  String? lastConfirmation;

  @override
  Future<bool> publicRegistrationEnabled() async => publicOpen;

  @override
  Future<Map<String, dynamic>> register(
    String username,
    String password, {
    required String confirmPassword,
    String? inviteCode,
  }) async {
    lastInviteCode = inviteCode;
    lastConfirmation = confirmPassword;
    return {};
  }
}

class _UnauthenticatedApi extends ApiService {
  @override
  Future<void> loadToken() async {}

  @override
  bool get isAuthenticated => false;

  @override
  Future<AsyncTaskList> listAsyncTasks({
    int page = 1,
    int pageSize = 20,
    bool forceRefresh = false,
  }) async {
    return const AsyncTaskList(tasks: []);
  }

  @override
  Future<void> deleteAsyncTask(String asyncId) async {}
}

class _FakeLocationService extends LocationService {
  final LocationResult result;
  int callCount = 0;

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
  Future<LocationResult> getCurrentLocation() async {
    callCount += 1;
    return result;
  }
}

class _ThrowingLocationService extends LocationService {
  @override
  Future<bool> isLocationServiceEnabled() async {
    throw MissingPluginException('geolocator_android not registered');
  }
}

class _FakeAsyncApiService extends _AuthenticatedApi {
  final AsyncTask createTask;
  final List<AsyncTask> queryTasks;
  final Object? queryError;
  final List<String> createdPrompts = [];
  final List<TripPlanRequest> createdTripRequests = [];
  final List<TicketPlanRequest> createdTicketRequests = [];
  final List<String> queriedIds = [];

  _FakeAsyncApiService({
    this.createTask = const AsyncTask(
      asyncId: 'async-id',
      status: 'pending',
      chunks: [],
      result: '',
    ),
    this.queryTasks = const [],
    this.queryError,
  });

  int get queryCount => queriedIds.length;

  @override
  Future<AsyncTask> createAsyncPlan(String prompt) async {
    createdPrompts.add(prompt);
    return createTask;
  }

  @override
  Future<AsyncTask> createTripAsyncPlan(TripPlanRequest request) async {
    createdTripRequests.add(request);
    return createTask;
  }

  @override
  Future<AsyncTask> createTicketAsyncPlan(TicketPlanRequest request) async {
    createdTicketRequests.add(request);
    return createTask;
  }

  @override
  Future<AsyncTask> getAsyncTask(
    String asyncId, {
    bool forceRefresh = false,
  }) async {
    queriedIds.add(asyncId);
    final error = queryError;
    if (error != null) {
      throw error;
    }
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
    bool forceRefresh = false,
  }) async {
    return const AsyncTaskList(tasks: []);
  }

  @override
  Future<void> deleteAsyncTask(String asyncId) async {}
}

class _FailingMapSearchApi extends _AuthenticatedApi {
  static const _error = ApiEnvelopeException(
    errcode: 60000,
    errmsg: 'poi providers unavailable',
    data: null,
  );

  @override
  Future<CitySearchResponse> searchCities(String query) async => throw _error;

  @override
  Future<PoiSearchResponse> searchPois(
    String query, {
    String? cityId,
    String? cityName,
  }) async => throw _error;
}
