import 'dart:convert';

import 'package:f_1ztrip/genui/a2ui_helpers.dart';
import 'package:f_1ztrip/services/api_service.dart';

const asyncPlanPresentationSchemaVersion = 'async_plan_v1';

class AsyncPlanPresentation {
  final String schemaVersion;
  final String planType;
  final String title;
  final String summary;
  final List<PlanNotice> notices;
  final List<PlanTimelineSection> sections;
  final List<TicketPlanOption> ticketOptions;
  final PlanSourceStatus? sourceStatus;
  final bool hasResult;
  final bool structured;

  const AsyncPlanPresentation({
    required this.schemaVersion,
    required this.planType,
    required this.title,
    required this.summary,
    required this.notices,
    required this.sections,
    required this.ticketOptions,
    required this.hasResult,
    required this.structured,
    this.sourceStatus,
  });

  factory AsyncPlanPresentation.fromTask(AsyncTask task) {
    final structured = tryParse(task.presentation);
    if (structured != null) {
      return structured;
    }

    final text = _normalizeResult(
      stripPlanPresentationBlocks(stripA2uiJsonBlocks(task.result)),
    );
    final lines = _meaningfulLines(text);
    final routeSections = _sectionsFromGraph(task.graph);
    final parsedSections = _sectionsFromText(lines);
    final sections = routeSections.isNotEmpty ? routeSections : parsedSections;
    final notices = [
      const PlanNotice(
        title: '结果结构化程度较低',
        body: '本次结果缺少合法的结构化计划数据，已按文本内容进行简化整理。',
        tone: 'warning',
      ),
      ..._noticesFromText(lines),
    ];
    final ticketOptions = _ticketOptionsFromText(lines);
    final title = _titleFromLines(lines, task);
    final summary = _summaryFromLines(lines, sections, ticketOptions);

    return AsyncPlanPresentation(
      schemaVersion: asyncPlanPresentationSchemaVersion,
      planType: 'fallback',
      title: title,
      summary: summary,
      notices: notices,
      sections: sections,
      ticketOptions: ticketOptions,
      hasResult:
          text.isNotEmpty ||
          sections.isNotEmpty ||
          notices.isNotEmpty ||
          ticketOptions.isNotEmpty,
      structured: false,
    );
  }

  static AsyncPlanPresentation? tryParse(Map<String, dynamic>? json) {
    if (json == null) return null;
    try {
      final schemaVersion =
          json['presentation_schema_version'] as String? ?? '';
      if (schemaVersion != asyncPlanPresentationSchemaVersion) return null;
      final title = (json['title'] as String? ?? '').trim();
      final planType = (json['plan_type'] as String? ?? '').trim();
      if (title.isEmpty || planType.isEmpty) return null;

      final notices = _listOfMaps(json['notices'])
          .map(PlanNotice.fromJson)
          .where((item) => item.title.isNotEmpty && item.body.isNotEmpty)
          .toList();
      final ticketOptions = _listOfMaps(json['ticket_options'])
          .map(TicketPlanOption.fromJson)
          .where((item) => item.isValid)
          .where((item) => !_containsToolStatusText(item.searchableText))
          .toList();
      final sections = _listOfMaps(json['timeline_sections'])
          .map(PlanTimelineSection.fromJson)
          .where((item) => item.title.isNotEmpty)
          .toList();
      final sourceStatus = json['source_status'] is Map
          ? PlanSourceStatus.fromJson(
              Map<String, dynamic>.from(json['source_status'] as Map),
            )
          : null;

      return AsyncPlanPresentation(
        schemaVersion: schemaVersion,
        planType: planType,
        title: title,
        summary: json['summary'] as String? ?? '',
        notices: notices,
        sections: sections,
        ticketOptions: ticketOptions,
        sourceStatus: sourceStatus,
        hasResult:
            notices.isNotEmpty ||
            sections.isNotEmpty ||
            ticketOptions.isNotEmpty ||
            (json['summary'] as String? ?? '').trim().isNotEmpty,
        structured: true,
      );
    } catch (_) {
      return null;
    }
  }

  Map<String, Object?> toJson() {
    return {
      'presentation_schema_version': schemaVersion,
      'plan_type': planType,
      'title': title,
      'summary': summary,
      'has_result': hasResult,
      'structured': structured,
      'notices': notices.map((item) => item.toJson()).toList(),
      'ticket_options': ticketOptions.map((item) => item.toJson()).toList(),
      'timeline_sections': sections.map((item) => item.toJson()).toList(),
      if (sourceStatus != null) 'source_status': sourceStatus!.toJson(),
    };
  }

  String get testText {
    final parts = <String>[title, summary];
    parts.addAll(notices.map((item) => '${item.title} ${item.body}'));
    if (sourceStatus != null) {
      parts.add(sourceStatus!.description);
    }
    for (final option in ticketOptions) {
      parts.add('${option.label} ${option.badge} ${option.routeSummary}');
      parts.addAll(option.metricLabels);
      parts.addAll(option.risks);
    }
    for (final section in sections) {
      parts.add(section.title);
      parts.addAll(
        section.items.map((item) => '${item.title} ${item.subtitle}'),
      );
    }
    return parts.where((item) => item.trim().isNotEmpty).join('\n');
  }
}

class PlanNotice {
  final String title;
  final String body;
  final String tone;

  const PlanNotice({
    required this.title,
    required this.body,
    this.tone = 'warning',
  });

  factory PlanNotice.fromJson(Map<String, dynamic> json) {
    return PlanNotice(
      title: (json['title'] as String? ?? '').trim(),
      body: (json['body'] as String? ?? '').trim(),
      tone: json['tone'] as String? ?? 'warning',
    );
  }

  Map<String, Object?> toJson() => {'title': title, 'body': body, 'tone': tone};
}

class PlanSourceStatus {
  final bool liveDataAvailable;
  final String description;
  final String updatedAt;

  const PlanSourceStatus({
    required this.liveDataAvailable,
    required this.description,
    this.updatedAt = '',
  });

  factory PlanSourceStatus.fromJson(Map<String, dynamic> json) {
    return PlanSourceStatus(
      liveDataAvailable: json['live_data_available'] == true,
      description: json['description'] as String? ?? '',
      updatedAt: json['updated_at'] as String? ?? '',
    );
  }

  Map<String, Object?> toJson() => {
    'live_data_available': liveDataAvailable,
    'description': description,
    if (updatedAt.isNotEmpty) 'updated_at': updatedAt,
  };
}

class PlanTimelineSection {
  final String title;
  final String subtitle;
  final List<PlanTimelineItem> items;

  const PlanTimelineSection({
    required this.title,
    this.subtitle = '',
    required this.items,
  });

  factory PlanTimelineSection.fromJson(Map<String, dynamic> json) {
    return PlanTimelineSection(
      title: json['title'] as String? ?? '',
      subtitle: json['subtitle'] as String? ?? '',
      items: _listOfMaps(json['items']).map(PlanTimelineItem.fromJson).toList(),
    );
  }

  Map<String, Object?> toJson() => {
    'title': title,
    'subtitle': subtitle,
    'items': items.map((item) => item.toJson()).toList(),
  };
}

class PlanTimelineItem {
  final String title;
  final String subtitle;
  final String icon;

  const PlanTimelineItem({
    required this.title,
    this.subtitle = '',
    this.icon = 'place',
  });

  factory PlanTimelineItem.fromJson(Map<String, dynamic> json) {
    return PlanTimelineItem(
      title: json['title'] as String? ?? '',
      subtitle: json['subtitle'] as String? ?? '',
      icon: json['icon'] as String? ?? 'place',
    );
  }

  Map<String, Object?> toJson() => {
    'title': title,
    'subtitle': subtitle,
    'icon': icon,
  };
}

class TicketPlanOption {
  final String id;
  final String label;
  final String recommendationLevel;
  final String routeSummary;
  final String estimatedPrice;
  final String estimatedDuration;
  final int transferCount;
  final String reliability;
  final List<String> risks;
  final List<TicketPlanLeg> legs;

  const TicketPlanOption({
    required this.id,
    required this.label,
    this.recommendationLevel = '',
    required this.routeSummary,
    this.estimatedPrice = '',
    this.estimatedDuration = '',
    this.transferCount = 0,
    this.reliability = '',
    this.risks = const [],
    this.legs = const [],
  });

  factory TicketPlanOption.fromJson(Map<String, dynamic> json) {
    return TicketPlanOption(
      id: json['id'] as String? ?? '',
      label: json['label'] as String? ?? '',
      recommendationLevel: json['recommendation_level'] as String? ?? '',
      routeSummary: json['route_summary'] as String? ?? '',
      estimatedPrice: json['estimated_price'] as String? ?? '',
      estimatedDuration: json['estimated_duration'] as String? ?? '',
      transferCount: _intValue(json['transfer_count']),
      reliability: json['reliability'] as String? ?? '',
      risks: _stringList(json['risks']),
      legs: _listOfMaps(json['legs']).map(TicketPlanLeg.fromJson).toList(),
    );
  }

  bool get isValid =>
      id.trim().isNotEmpty &&
      label.trim().isNotEmpty &&
      routeSummary.trim().isNotEmpty;

  String get badge {
    final value = recommendationLevel.toLowerCase();
    if (value.contains('recommend')) return '推荐';
    if (value.contains('backup') || value.contains('alternative')) return '备选';
    return recommendationLevel.isEmpty ? '方案' : recommendationLevel;
  }

  List<String> get metricLabels {
    return [
      if (estimatedPrice.isNotEmpty) '预估价格：$estimatedPrice',
      if (estimatedDuration.isNotEmpty) '总耗时：$estimatedDuration',
      '换乘次数：$transferCount 次',
      if (reliability.isNotEmpty) '可靠性：$reliability',
    ];
  }

  String get searchableText {
    return [
      id,
      label,
      recommendationLevel,
      routeSummary,
      estimatedPrice,
      estimatedDuration,
      reliability,
      ...risks,
      for (final leg in legs) leg.searchableText,
    ].join(' ');
  }

  Map<String, Object?> toJson() => {
    'id': id,
    'label': label,
    'recommendation_level': recommendationLevel,
    'badge': badge,
    'route_summary': routeSummary,
    'estimated_price': estimatedPrice,
    'estimated_duration': estimatedDuration,
    'transfer_count': transferCount,
    'reliability': reliability,
    'risks': risks,
    'metrics': metricLabels,
    'legs': legs.map((item) => item.toJson()).toList(),
  };
}

class TicketPlanLeg {
  final String from;
  final String to;
  final String trainNumber;
  final String departAt;
  final String arriveAt;
  final String seat;
  final String price;

  const TicketPlanLeg({
    required this.from,
    required this.to,
    this.trainNumber = '',
    this.departAt = '',
    this.arriveAt = '',
    this.seat = '',
    this.price = '',
  });

  factory TicketPlanLeg.fromJson(Map<String, dynamic> json) {
    return TicketPlanLeg(
      from: json['from'] as String? ?? '',
      to: json['to'] as String? ?? '',
      trainNumber: json['train_number'] as String? ?? '',
      departAt: json['depart_at'] as String? ?? '',
      arriveAt: json['arrive_at'] as String? ?? '',
      seat: json['seat'] as String? ?? '',
      price: json['price'] as String? ?? '',
    );
  }

  String get searchableText {
    return [from, to, trainNumber, departAt, arriveAt, seat, price].join(' ');
  }

  Map<String, Object?> toJson() => {
    'from': from,
    'to': to,
    'train_number': trainNumber,
    'depart_at': departAt,
    'arrive_at': arriveAt,
    'seat': seat,
    'price': price,
  };
}

String stripPlanPresentationBlocks(String content) {
  return content
      .replaceAll(
        RegExp(
          r'```(?:json\s+)?plan_presentation\s*[\s\S]*?```',
          caseSensitive: false,
        ),
        '',
      )
      .trim();
}

List<Map<String, dynamic>> _listOfMaps(Object? value) {
  final raw = value as List? ?? const [];
  return raw
      .whereType<Map>()
      .map((item) => Map<String, dynamic>.from(item))
      .toList();
}

List<String> _stringList(Object? value) {
  final raw = value as List? ?? const [];
  return raw
      .map((item) => item.toString())
      .where((item) => item.isNotEmpty)
      .toList();
}

int _intValue(Object? value) {
  if (value is int) return value;
  if (value is num) return value.toInt();
  if (value is String) return int.tryParse(value) ?? 0;
  return 0;
}

bool _containsToolStatusText(String value) {
  return RegExp(
    r'(MCP|tool|工具|调用|状态|validate_ticket_plan|write_plan|search_direct_tickets|find_split_ticket_plans|数据不可用|不可用声明|无法访问|实时票源|source_status)',
    caseSensitive: false,
  ).hasMatch(value);
}

String _normalizeResult(String value) {
  return value
      .replaceAll('\r\n', '\n')
      .replaceAll(RegExp(r'\n{3,}'), '\n\n')
      .trim();
}

List<String> _meaningfulLines(String value) {
  return value
      .split('\n')
      .map(_cleanLine)
      .where((line) => line.isNotEmpty)
      .toList();
}

String _cleanLine(String value) {
  var line = value.trim();
  line = line.replaceAll(RegExp(r'^#{1,6}\s*'), '');
  line = line.replaceAll(RegExp(r'^>\s*'), '');
  line = line.replaceAll(RegExp(r'^\s*[-*]\s+'), '');
  line = line.replaceAll(RegExp(r'^\s*\d+[.、]\s+'), '');
  line = line.replaceAll(RegExp(r'\*\*|__|`'), '');
  return line.trim();
}

String _titleFromLines(List<String> lines, AsyncTask task) {
  for (final line in lines) {
    final compact = _compact(line, 34);
    if (compact.isEmpty) continue;
    if (_looksLikeNotice(line) || _looksLikeMetric(line)) continue;
    return compact;
  }
  final firstRoute = task.graph.routeNodes.isEmpty
      ? null
      : _cleanLine(task.graph.routeNodes.first.label);
  if (firstRoute != null && firstRoute.isNotEmpty) {
    return _compact(firstRoute, 34);
  }
  return '规划结果';
}

String _summaryFromLines(
  List<String> lines,
  List<PlanTimelineSection> sections,
  List<TicketPlanOption> ticketOptions,
) {
  for (final line in lines) {
    if (_looksLikeHeading(line) || _looksLikeNotice(line)) continue;
    if (line.length < 12) continue;
    return _compact(line, 84);
  }
  if (ticketOptions.isNotEmpty) {
    return '已整理出 ${ticketOptions.length} 个车票方案，优先查看推荐方案和风险提示。';
  }
  if (sections.isNotEmpty) {
    final count = sections.fold<int>(
      0,
      (sum, section) => sum + section.items.length,
    );
    return '已整理出 ${sections.length} 个阶段、$count 个路线节点。';
  }
  return '规划完成后，这里会用卡片和时间线展示结果。';
}

List<PlanNotice> _noticesFromText(List<String> lines) {
  final notices = <PlanNotice>[];
  for (var i = 0; i < lines.length; i++) {
    final line = lines[i];
    if (!_looksLikeNotice(line)) continue;
    final bodyParts = <String>[_removeNoticePrefix(line)];
    for (var j = i + 1; j < lines.length && bodyParts.length < 3; j++) {
      final candidate = lines[j];
      if (_looksLikeHeading(candidate) || _looksLikeTicketOption(candidate)) {
        break;
      }
      if (candidate.length >= 6) {
        bodyParts.add(candidate);
      }
    }
    final body = _compact(
      bodyParts.where((item) => item.isNotEmpty).join(' '),
      160,
    );
    notices.add(
      PlanNotice(
        title: line.contains('不可用') || line.contains('无法') ? '数据不可用声明' : '重要提示',
        body: body.isEmpty ? '实时数据暂不可用，相关方案需要以官方渠道为准。' : body,
      ),
    );
    if (notices.length >= 3) break;
  }
  return notices;
}

String _removeNoticePrefix(String value) {
  return value
      .replaceFirst(RegExp(r'^[⚠️!！\s]*'), '')
      .replaceFirst(RegExp(r'^(重要提示|提示|声明|注意)[:：]?\s*'), '')
      .trim();
}

List<PlanTimelineSection> _sectionsFromGraph(AsyncTaskGraph graph) {
  if (graph.routeNodes.isEmpty) return const [];
  return [
    PlanTimelineSection(
      title: '路线结果',
      subtitle: '根据 Agent 生成的路线节点整理',
      items: graph.routeNodes
          .map(
            (node) => PlanTimelineItem(
              title: _compact(_cleanLine(node.label), 36),
              subtitle: _compact(_cleanLine(node.subtitle), 58),
              icon: node.icon,
            ),
          )
          .where((item) => item.title.isNotEmpty)
          .toList(),
    ),
  ];
}

List<PlanTimelineSection> _sectionsFromText(List<String> lines) {
  final sections = <PlanTimelineSection>[];
  PlanTimelineSection? current;
  final currentItems = <PlanTimelineItem>[];

  void flush() {
    final section = current;
    if (section == null || currentItems.isEmpty) return;
    sections.add(
      PlanTimelineSection(
        title: section.title,
        subtitle: section.subtitle,
        items: List<PlanTimelineItem>.from(currentItems.take(8)),
      ),
    );
    currentItems.clear();
  }

  for (final line in lines) {
    if (_looksLikeNotice(line) || _looksLikeTicketOption(line)) continue;
    if (_looksLikeHeading(line)) {
      flush();
      current = PlanTimelineSection(title: _compact(line, 30), items: const []);
      continue;
    }
    if (current == null) continue;
    if (line.length < 4 || _looksLikeMetric(line)) continue;
    currentItems.add(
      PlanTimelineItem(title: _compact(line, 44), subtitle: current.title),
    );
  }
  flush();
  return sections.take(4).toList();
}

List<TicketPlanOption> _ticketOptionsFromText(List<String> lines) {
  final options = <TicketPlanOption>[];
  for (var i = 0; i < lines.length; i++) {
    final line = lines[i];
    if (!_looksLikeTicketOption(line) || _containsToolStatusText(line)) {
      continue;
    }

    final details = <String>[];
    for (var j = i + 1; j < lines.length && details.length < 5; j++) {
      final candidate = lines[j];
      if (_looksLikeTicketOption(candidate) || _looksLikeHeading(candidate)) {
        break;
      }
      if (!_looksLikeNotice(candidate) &&
          !_containsToolStatusText(candidate) &&
          candidate.length >= 4) {
        details.add(candidate);
      }
    }

    options.add(
      TicketPlanOption(
        id: 'fallback_${options.length + 1}',
        label: _compact(line, 34),
        recommendationLevel: options.isEmpty ? 'recommended' : 'backup',
        routeSummary: details.isEmpty
            ? '等待补充路线细节。'
            : _compact(details.first, 86),
        estimatedPrice: _extractMetric(details, '价格'),
        estimatedDuration: _extractMetric(details, '耗时'),
        transferCount: _extractTransferCount(details),
        risks: details
            .skip(1)
            .take(3)
            .map((item) => _compact(item, 42))
            .toList(),
      ),
    );
    if (options.length >= 4) break;
  }
  return options;
}

String _extractMetric(List<String> details, String label) {
  for (final item in details) {
    if (item.contains(label)) return _compact(item, 32);
  }
  return '';
}

int _extractTransferCount(List<String> details) {
  for (final item in details) {
    final match = RegExp(r'换乘(?:次数)?[:：]?\s*(\d+)').firstMatch(item);
    if (match != null) return int.tryParse(match.group(1) ?? '') ?? 0;
  }
  return 0;
}

bool _looksLikeNotice(String line) {
  return RegExp(
    r'(重要提示|数据不可用|不可用声明|无法访问|无法提供|不确定|实时数据|票源不可用|过期|不一致|不要编造|严禁编造|风险|合规)',
  ).hasMatch(line);
}

bool _looksLikeTicketOption(String line) {
  return RegExp(
    r'^(方案\s*[A-Da-d一二三四]?|推荐方案|备选方案|直达方案|中转方案|拆票方案)',
  ).hasMatch(line);
}

bool _looksLikeHeading(String line) {
  return RegExp(
    r'^(第\s*[一二三四五六七八九十\d]+\s*天|Day\s*\d+|\d{1,2}[./-]\d{1,2}|路线|行程|方案推演|路线拓扑|出行方案)',
    caseSensitive: false,
  ).hasMatch(line);
}

bool _looksLikeMetric(String line) {
  return RegExp(r'^(价格|耗时|换乘|预算|座席|余票|总价|风险|特点|路径逻辑)[:：]').hasMatch(line);
}

String _compact(String value, int maxRunes) {
  final compact = value.replaceAll(RegExp(r'\s+'), ' ').trim();
  final runes = compact.runes.toList();
  if (runes.length <= maxRunes) return compact;
  return '${String.fromCharCodes(runes.take(maxRunes))}...';
}

String prettyJson(Map<String, Object?> value) {
  return const JsonEncoder.withIndent('  ').convert(value);
}
