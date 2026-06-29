import 'package:f_1ztrip/genui/catalog_items.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/screens/chat_screen.dart';
import 'package:f_1ztrip/screens/conversation_list_screen.dart';
import 'package:f_1ztrip/screens/login_screen.dart';
import 'package:f_1ztrip/services/api_service.dart';
import 'package:f_1ztrip/themes/theme.dart';
import 'package:flutter/material.dart';
import 'package:flutter_advanced_drawer/flutter_advanced_drawer.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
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

  testWidgets('home screen shows AI travel entry and empty conversations', (
    tester,
  ) async {
    await tester.pumpWidget(
      _wrap(
        const ConversationListScreen(),
        overrides: [
          conversationsProvider.overrideWith(
            () => _FakeConversationsNotifier(const []),
          ),
        ],
      ),
    );
    await tester.pump();

    expect(find.text('记录一路，也规划下一站'), findsOneWidget);
    expect(find.text('简旅 Agent'), findsOneWidget);
    expect(find.text('开始规划'), findsOneWidget);
    expect(find.byType(FloatingActionButton), findsNothing);
    expect(find.byType(AdvancedDrawer), findsOneWidget);
    expect(find.byTooltip('打开会话抽屉'), findsOneWidget);
    expect(find.text('新建对话'), findsOneWidget);
    expect(find.text('还没有会话'), findsOneWidget);

    await tester.scrollUntilVisible(
      find.text('旅迹灵感'),
      260,
      scrollable: find.byType(Scrollable).last,
    );
    expect(find.text('旅迹灵感'), findsOneWidget);

    await tester.scrollUntilVisible(
      find.text('旅行能力'),
      260,
      scrollable: find.byType(Scrollable).last,
    );
    expect(find.text('旅行能力'), findsOneWidget);
    expect(find.text('火车票'), findsOneWidget);
  });

  testWidgets('conversation drawer opens historical conversations', (
    tester,
  ) async {
    await tester.pumpWidget(
      _wrap(
        const ConversationListScreen(),
        overrides: [
          conversationsProvider.overrideWith(
            () => _FakeConversationsNotifier([
              {
                'conversation_id': 'conv-1',
                'title': '杭州两日游',
                'updated_at': '2026-06-28T10:20:00+08:00',
              },
            ]),
          ),
          apiServiceProvider.overrideWithValue(_FakeApiService()),
        ],
      ),
    );
    await tester.pump();

    await tester.tap(find.byTooltip('打开会话抽屉'));
    await tester.pumpAndSettle();

    expect(find.byIcon(Icons.close_rounded), findsOneWidget);
    expect(find.text('最近会话'), findsOneWidget);
    expect(find.text('杭州两日游'), findsOneWidget);

    await tester.tap(find.text('杭州两日游'));
    await tester.pumpAndSettle();

    expect(find.text('杭州两日游'), findsOneWidget);
    expect(find.text('问路线、车票、天气或酒店...'), findsOneWidget);
  });

  testWidgets('conversation drawer can delete a conversation', (tester) async {
    await tester.pumpWidget(
      _wrap(
        const ConversationListScreen(),
        overrides: [
          conversationsProvider.overrideWith(
            () => _FakeConversationsNotifier([
              {
                'conversation_id': 'conv-delete',
                'title': '待删除行程',
                'updated_at': '2026-06-28T10:25:00+08:00',
              },
            ]),
          ),
        ],
      ),
    );
    await tester.pump();

    await tester.tap(find.byTooltip('打开会话抽屉'));
    await tester.pumpAndSettle();
    expect(find.text('待删除行程'), findsOneWidget);

    await tester.drag(find.byType(Dismissible), const Offset(-500, 0));
    await tester.pumpAndSettle();
    await tester.tap(find.text('删除'));
    await tester.pumpAndSettle();

    expect(find.text('待删除行程'), findsNothing);
    expect(find.text('还没有会话'), findsOneWidget);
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
              ],
            ),
          ),
        ),
      ),
    );

    expect(find.text('G1234'), findsOneWidget);
    expect(find.text('杭州'), findsOneWidget);
    expect(find.text('旅行搜索'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });
}

Widget _wrap(Widget child, {List<Override> overrides = const []}) {
  final appTheme = MaterialTheme(ThemeData.light().textTheme);
  return ProviderScope(
    overrides: overrides,
    child: MaterialApp(theme: appTheme.light(), home: child),
  );
}

class _FakeConversationsNotifier extends ConversationsNotifier {
  final List<dynamic> items;

  _FakeConversationsNotifier(this.items);

  @override
  Future<List<dynamic>> build() async => items;

  @override
  Future<void> refresh() async {
    state = AsyncData(items);
  }

  @override
  Future<void> delete(String conversationId) async {
    state = AsyncData(
      items.where((item) {
        return item is! Map<String, dynamic> ||
            item['conversation_id'] != conversationId;
      }).toList(),
    );
  }
}

class _FakeApiService extends ApiService {
  @override
  Future<Map<String, dynamic>> getConversation(
    String conversationId, {
    int page = 1,
    int pageSize = 50,
  }) async {
    return {'messages': <Map<String, dynamic>>[]};
  }
}
