import 'package:f_1ztrip/models/async_plan_presentation.dart';
import 'package:f_1ztrip/models/ticket_plan_request.dart';
import 'package:f_1ztrip/models/trip_plan_request.dart';
import 'package:f_1ztrip/services/api_service.dart';
import 'package:f_1ztrip/widgets/plan_html_webview.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('AsyncTask parses graph nodes from backend response', () {
    final task = AsyncTask.fromJson({
      'async_id': 'async-1',
      'status': 'running',
      'chunks': const [],
      'result': '',
      'updated_at': '2026-06-30T10:20:00+08:00',
      'graph': {
        'version': 'v1',
        'phase_nodes': [
          {
            'id': 'phase_understand',
            'label': '理解需求',
            'subtitle': '提取目的地',
            'type': 'phase',
            'status': 'succeeded',
            'icon': 'search',
          },
        ],
        'route_nodes': [
          {
            'id': 'route_01',
            'label': '第一天',
            'subtitle': '大连市区',
            'type': 'route_day',
            'status': 'running',
            'icon': 'calendar',
          },
        ],
        'edges': [
          {
            'id': 'edge_1',
            'from_id': 'phase_understand',
            'to_id': 'route_01',
            'type': 'phase',
          },
        ],
        'updated_at': '2026-06-30T10:20:00+08:00',
      },
    });

    expect(task.graph.version, 'v1');
    expect(task.graph.phaseNodes.single.label, '理解需求');
    expect(task.graph.routeNodes.single.label, '第一天');
    expect(task.graph.edges.single.toId, 'route_01');
    expect(task.graph.updatedAt, isNotNull);
  });

  test('AsyncTask falls back to chunk-derived graph when graph is missing', () {
    final task = AsyncTask.fromJson({
      'async_id': 'async-2',
      'status': 'running',
      'chunks': [
        {'type': 'tool', 'content': '正在调用规划工具', 'tool_name': 'planner'},
      ],
      'result': '',
    });

    expect(task.graph.version, 'fallback');
    expect(
      task.graph.phaseNodes.map((node) => node.label),
      contains('planner'),
    );
    expect(task.graph.routeNodes, isEmpty);
  });

  test('AsyncTask parses structured presentation from backend response', () {
    final task = AsyncTask.fromJson({
      'async_id': 'async-3',
      'plan_type': 'ticket_async_plan',
      'status': 'succeeded',
      'chunks': const [],
      'result': '',
      'presentation': {
        'presentation_schema_version': 'async_plan_v1',
        'plan_type': 'ticket_plan',
        'title': '北京到大连',
        'summary': '推荐经南京南中转',
        'notices': const [],
        'ticket_options': [
          {
            'id': 'plan_a',
            'label': '方案 A：经南京南中转',
            'recommendation_level': 'recommended',
            'route_summary': '北京南 -> 南京南 -> 大连北',
            'estimated_price': '约 1150-1450 元',
            'estimated_duration': '约 6 小时 45 分',
            'transfer_count': 1,
          },
          {
            'id': 'bad',
            'label': '方案时效性：MCP 工具调用状态可能变化',
            'route_summary': '等待补充线路细节',
            'transfer_count': 1,
          },
        ],
        'timeline_sections': const [],
      },
    });

    expect(task.planType, 'ticket_async_plan');
    final presentation = AsyncPlanPresentation.fromTask(task);

    expect(presentation.structured, isTrue);
    expect(presentation.ticketOptions, hasLength(1));
    expect(presentation.ticketOptions.single.label, contains('南京南'));
    expect(presentation.testText, isNot(contains('MCP 工具调用')));
  });

  test('TicketPlanRequest serializes structured ticket fields', () {
    const request = TicketPlanRequest(
      origin: '北京南',
      destination: '大连北',
      travelDate: '2026-07-10',
      displayDate: '2026年07月10日',
      objective: '查询车票',
      preference: '价格优先',
      acceptTransfer: true,
      budget: '800',
      seat: '二等座',
      latestArrival: '20:00',
      notes: '少换乘',
    );

    expect(request.toJson(), {
      'dest': '北京南',
      'arrival': '大连北',
      'travel_date': '2026-07-10',
      'preference': '价格优先',
      'accept_transfer': true,
      'max_budget_cny': '800',
      'seat_types': '二等座',
      'latest_arrival': '20:00',
      'notes': '少换乘',
    });
  });

  test('TripPlanRequest serializes structured trip fields', () {
    const request = TripPlanRequest(
      dest: '大连市',
      startDate: '2026-07-10',
      endDate: '2026-07-13',
      preferences: ['经典必玩', '吃吃喝喝'],
      notes: '轻松一点',
    );

    expect(request.toJson(), {
      'dest': '大连市',
      'start_date': '2026-07-10',
      'end_date': '2026-07-13',
      'preferences': ['经典必玩', '吃吃喝喝'],
      'notes': '轻松一点',
    });
  });

  test('AsyncTask parses ticket choices from backend response', () {
    final task = AsyncTask.fromJson({
      'async_id': 'async-ticket',
      'status': 'succeeded',
      'chunks': const [],
      'result': '',
      'ticket_choices': {
        'choices': [
          {
            'dest': '北京南',
            'arrival': '大连北',
            'time': '2026-07-10 08:20-12:10',
            'train_number': 'G123',
            'seat': '二等座',
            'price': '553元',
            'duration': '3小时50分',
            'risk': '需复核余票',
            'source': '12306 MCP',
            'segments': [
              {
                'from': '北京南',
                'to': '南京南',
                'train_number': 'G123',
                'time': '2026-07-10 08:20-12:10',
                'seat': '二等座',
                'price': '553元',
                'duration': '3小时50分',
              },
              {
                'from': '南京南',
                'to': '大连北',
                'train_number': 'G456',
                'time': '2026-07-10 13:00-16:10',
              },
              {'from': '', 'to': '无效站'},
            ],
          },
        ],
      },
    });

    expect(task.ticketChoices, isNotNull);
    expect(task.planType, 'async_plan');
    expect(task.ticketChoices!.choices, hasLength(1));
    expect(task.ticketChoices!.choices.single.price, '553元');
    expect(task.ticketChoices!.choices.single.segments, hasLength(2));
    expect(task.ticketChoices!.choices.single.segments.last.to, '大连北');
    expect(
      task.ticketChoices!.choices.single.toJson()['segments'],
      hasLength(2),
    );
  });

  test('AsyncTask parses ticket choices validation error', () {
    final task = AsyncTask.fromJson({
      'async_id': 'async-ticket',
      'status': 'running',
      'chunks': const [],
      'result': '',
      'ticket_choices_error': {
        'type': 'ticket_choices',
        'message': 'choices must not be empty',
        'attempt': 1,
      },
    });

    expect(task.ticketChoicesError, isNotNull);
    expect(task.ticketChoicesError!.type, 'ticket_choices');
    expect(task.ticketChoicesError!.message, 'choices must not be empty');
    expect(task.ticketChoicesError!.attempt, 1);
  });

  test('AsyncTask parses trip choices from backend response', () {
    final task = AsyncTask.fromJson({
      'async_id': 'async-trip',
      'status': 'succeeded',
      'chunks': const [],
      'result': '',
      'trip_choices': {
        'choices': [
          {
            'place': '星海广场',
            'index': 1,
            'category': '城市地标',
            'time': '第 1 天 上午',
            'duration': '2 小时',
          },
        ],
      },
    });

    expect(task.tripChoices, isNotNull);
    expect(task.tripChoices!.choices, hasLength(1));
    expect(task.tripChoices!.choices.single.place, '星海广场');
  });

  test('AsyncTask parses current summary and phase summaries', () {
    final task = AsyncTask.fromJson({
      'async_id': 'async-trip-summary',
      'plan_type': 'trip_async_plan',
      'status': 'running',
      'chunks': const [],
      'result': '',
      'current_summary': '已完成需求理解摘要。',
      'phase_summaries': [
        {
          'phase_id': 'phase_understand',
          'title': '理解需求',
          'summary': '已识别目的地和偏好。',
          'status': 'succeeded',
          'created_at': '2026-07-05T10:00:00+08:00',
          'updated_at': '2026-07-05T10:01:00+08:00',
        },
      ],
    });

    expect(task.currentSummary, '已完成需求理解摘要。');
    expect(task.phaseSummaries, hasLength(1));
    expect(task.phaseSummaries.single.phaseId, 'phase_understand');
    expect(task.phaseSummaries.single.title, '理解需求');
    expect(task.phaseSummaries.single.updatedAt, isNotNull);
  });

  testWidgets('PlanHtmlWebView preview renders ticket choices in tests', (
    tester,
  ) async {
    final task = AsyncTask.fromJson({
      'async_id': 'async-ticket',
      'status': 'succeeded',
      'chunks': const [],
      'result': '',
      'ticket_choices': {
        'choices': [
          {
            'dest': '北京南',
            'arrival': '大连北',
            'time': '2026-07-10 08:20-12:10',
            'price': '553元',
            'segments': [
              {
                'from': '北京南',
                'to': '南京南',
                'train_number': 'G123',
                'time': '2026-07-10 08:20-12:10',
              },
              {
                'from': '南京南',
                'to': '大连北',
                'train_number': 'G456',
                'time': '2026-07-10 13:00-16:10',
              },
            ],
          },
        ],
      },
    });

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: PlanHtmlWebView(ticketChoices: task.ticketChoices),
        ),
      ),
    );

    expect(find.textContaining('北京南 -> 大连北'), findsOneWidget);
    expect(find.textContaining('北京南 -> 南京南'), findsOneWidget);
    expect(find.textContaining('南京南 -> 大连北'), findsOneWidget);
    expect(find.textContaining('553元'), findsOneWidget);
  });

  testWidgets('PlanHtmlWebView preview renders trip choices in tests', (
    tester,
  ) async {
    final task = AsyncTask.fromJson({
      'async_id': 'async-trip',
      'status': 'succeeded',
      'chunks': const [],
      'result': '',
      'trip_choices': {
        'choices': [
          {
            'place': '星海广场',
            'index': 1,
            'category': '城市地标',
            'time': '第 1 天 上午',
            'duration': '2 小时',
          },
        ],
      },
    });

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(body: PlanHtmlWebView(tripChoices: task.tripChoices)),
      ),
    );

    expect(find.textContaining('星海广场'), findsOneWidget);
    expect(find.textContaining('城市地标'), findsOneWidget);
  });
}
