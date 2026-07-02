import 'package:f_1ztrip/models/async_plan_presentation.dart';
import 'package:f_1ztrip/services/api_service.dart';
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

    final presentation = AsyncPlanPresentation.fromTask(task);

    expect(presentation.structured, isTrue);
    expect(presentation.ticketOptions, hasLength(1));
    expect(presentation.ticketOptions.single.label, contains('南京南'));
    expect(presentation.testText, isNot(contains('MCP 工具调用')));
  });
}
