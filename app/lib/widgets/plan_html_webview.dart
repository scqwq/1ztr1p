import 'dart:convert';
import 'dart:io' show Platform;

import 'package:f_1ztrip/models/async_plan_presentation.dart';
import 'package:f_1ztrip/models/ticket_choices.dart';
import 'package:f_1ztrip/models/trip_choices.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:webview_flutter/webview_flutter.dart';

class PlanHtmlWebView extends StatefulWidget {
  final AsyncPlanPresentation? presentation;
  final TicketChoicesPayload? ticketChoices;
  final TripChoicesPayload? tripChoices;

  const PlanHtmlWebView({
    super.key,
    this.presentation,
    this.ticketChoices,
    this.tripChoices,
  }) : assert(
         presentation != null || ticketChoices != null || tripChoices != null,
       );

  @override
  State<PlanHtmlWebView> createState() => _PlanHtmlWebViewState();
}

class _PlanHtmlWebViewState extends State<PlanHtmlWebView> {
  WebViewController? _controller;
  double _height = 360;

  @override
  void initState() {
    super.initState();
    if (!_isFlutterTest) {
      _controller = _createController();
    }
  }

  @override
  void didUpdateWidget(covariant PlanHtmlWebView oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.presentation?.toJson().toString() ==
            widget.presentation?.toJson().toString() &&
        oldWidget.ticketChoices?.toJson().toString() ==
            widget.ticketChoices?.toJson().toString() &&
        oldWidget.tripChoices?.toJson().toString() ==
            widget.tripChoices?.toJson().toString()) {
      return;
    }
    _controller?.loadHtmlString(_buildHtml(widget));
  }

  WebViewController _createController() {
    final controller = WebViewController()
      ..setJavaScriptMode(JavaScriptMode.unrestricted)
      ..setBackgroundColor(Colors.transparent)
      ..setNavigationDelegate(
        NavigationDelegate(
          onNavigationRequest: (request) {
            final url = request.url;
            if (url.isEmpty ||
                url.startsWith('about:') ||
                url.startsWith('data:')) {
              return NavigationDecision.navigate;
            }
            return NavigationDecision.prevent;
          },
          onPageFinished: (_) => _measureHeight(),
        ),
      )
      ..addJavaScriptChannel(
        'PlanHeight',
        onMessageReceived: (message) {
          final nextHeight = double.tryParse(message.message);
          if (nextHeight == null || nextHeight <= 0 || !mounted) return;
          final boundedHeight = nextHeight.clamp(220, 2400).toDouble();
          if ((_height - boundedHeight).abs() <= 1) return;
          setState(() => _height = boundedHeight);
        },
      )
      ..loadHtmlString(_buildHtml(widget));
    return controller;
  }

  Future<void> _measureHeight() async {
    await _controller?.runJavaScript('measureHeight();');
  }

  @override
  Widget build(BuildContext context) {
    if (_isFlutterTest) {
      return _PlanHtmlTestPreview(text: _testText(widget));
    }

    final controller = _controller;
    if (controller == null) {
      return const SizedBox.shrink();
    }
    return AnimatedContainer(
      duration: const Duration(milliseconds: 180),
      curve: Curves.easeOut,
      height: _height,
      clipBehavior: Clip.antiAlias,
      decoration: BoxDecoration(borderRadius: BorderRadius.circular(8)),
      child: WebViewWidget(controller: controller),
    );
  }
}

String _buildHtml(PlanHtmlWebView widget) {
  final ticketChoices = widget.ticketChoices;
  if (ticketChoices != null && ticketChoices.choices.isNotEmpty) {
    return _buildTicketChoicesHtml(ticketChoices);
  }
  final tripChoices = widget.tripChoices;
  if (tripChoices != null && tripChoices.choices.isNotEmpty) {
    return _buildTripChoicesHtml(tripChoices);
  }
  return _buildPlanHtml(widget.presentation!);
}

String _testText(PlanHtmlWebView widget) {
  final ticketChoices = widget.ticketChoices;
  if (ticketChoices != null && ticketChoices.choices.isNotEmpty) {
    return ticketChoices.testText;
  }
  final tripChoices = widget.tripChoices;
  if (tripChoices != null && tripChoices.choices.isNotEmpty) {
    return tripChoices.testText;
  }
  return widget.presentation?.testText ?? '';
}

bool get _isFlutterTest {
  if (kIsWeb) return false;
  return Platform.environment['FLUTTER_TEST'] == 'true';
}

class _PlanHtmlTestPreview extends StatelessWidget {
  final String text;

  const _PlanHtmlTestPreview({required this.text});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: colorScheme.surfaceContainerLow,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: colorScheme.outlineVariant),
      ),
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Text(
          text,
          style: Theme.of(context).textTheme.bodyMedium?.copyWith(height: 1.45),
        ),
      ),
    );
  }
}

String _buildPlanHtml(AsyncPlanPresentation presentation) {
  final payload = jsonEncode(presentation.toJson());
  return '''
<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=1">
  <style>
    :root {
      color-scheme: light;
      --bg: #f8fbff;
      --surface: #ffffff;
      --surface-soft: #eef7fb;
      --ink: #17212b;
      --muted: #5c6977;
      --line: #d8e2ea;
      --primary: #117b91;
      --primary-soft: #d6f2fa;
      --warning: #8a5a00;
      --warning-bg: #fff5d8;
      --danger: #a83535;
      --danger-bg: #ffe5e5;
    }
    * { box-sizing: border-box; }
    html, body {
      margin: 0;
      padding: 0;
      background: transparent;
      color: var(--ink);
      font-family: MiSans, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      font-size: 15px;
      line-height: 1.52;
      overflow: hidden;
    }
    .shell {
      padding: 2px;
    }
    .hero, .card {
      background: var(--surface);
      border: 1px solid var(--line);
      border-radius: 8px;
      box-shadow: 0 8px 22px rgba(23, 33, 43, 0.06);
    }
    .hero {
      padding: 16px;
      background: linear-gradient(135deg, #ffffff 0%, #ecf9fc 100%);
    }
    .eyebrow {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      padding: 4px 9px;
      border-radius: 999px;
      background: var(--primary-soft);
      color: var(--primary);
      font-size: 12px;
      font-weight: 800;
    }
    h1 {
      margin: 12px 0 7px;
      font-size: 22px;
      line-height: 1.24;
      letter-spacing: 0;
    }
    p { margin: 0; color: var(--muted); }
    .stack { display: grid; gap: 12px; margin-top: 12px; }
    .card { padding: 14px; }
    .card-title {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 10px;
      margin-bottom: 10px;
      font-size: 16px;
      font-weight: 900;
    }
    .notice {
      border-color: #f2d081;
      background: var(--warning-bg);
      color: var(--warning);
    }
    .notice p { color: var(--warning); }
    .timeline { display: grid; gap: 10px; }
    .timeline-item {
      display: grid;
      grid-template-columns: 28px minmax(0, 1fr);
      gap: 10px;
    }
    .dot {
      width: 26px;
      height: 26px;
      border-radius: 50%;
      display: grid;
      place-items: center;
      background: var(--primary);
      color: white;
      font-size: 12px;
      font-weight: 900;
    }
    .item-title {
      font-weight: 850;
      overflow-wrap: anywhere;
    }
    .item-subtitle {
      margin-top: 2px;
      color: var(--muted);
      font-size: 13px;
      overflow-wrap: anywhere;
    }
    .options {
      display: grid;
      gap: 10px;
    }
    .option {
      border: 1px solid var(--line);
      border-radius: 8px;
      padding: 12px;
      background: var(--surface-soft);
    }
    .option-head {
      display: flex;
      align-items: flex-start;
      gap: 8px;
      justify-content: space-between;
    }
    .badge {
      flex: 0 0 auto;
      border-radius: 999px;
      padding: 3px 8px;
      background: var(--primary);
      color: white;
      font-size: 12px;
      font-weight: 850;
    }
    .metrics {
      display: flex;
      flex-wrap: wrap;
      gap: 6px;
      margin-top: 10px;
    }
    .metric {
      max-width: 100%;
      padding: 4px 8px;
      border-radius: 999px;
      background: #ffffff;
      color: var(--muted);
      border: 1px solid var(--line);
      font-size: 12px;
      overflow-wrap: anywhere;
    }
    .empty {
      display: flex;
      align-items: center;
      gap: 10px;
      color: var(--muted);
    }
    @media (max-width: 360px) {
      h1 { font-size: 19px; }
      .hero, .card { padding: 12px; }
    }
  </style>
</head>
<body>
  <main id="app" class="shell"></main>
  <script>
    const data = $payload;
    const app = document.getElementById('app');

    function text(value) {
      return value == null ? '' : String(value);
    }
    function el(tag, className, content) {
      const node = document.createElement(tag);
      if (className) node.className = className;
      if (content !== undefined && content !== null) node.textContent = text(content);
      return node;
    }
    function append(parent, child) {
      if (child) parent.appendChild(child);
      return child;
    }
    function renderHero() {
      const hero = el('section', 'hero');
      append(hero, el('div', 'eyebrow', '简旅规划结果'));
      append(hero, el('h1', '', data.title || '规划结果'));
      append(hero, el('p', '', data.summary || '规划完成后，这里会用卡片和时间线展示结果。'));
      return hero;
    }
    function renderNotice(notice) {
      const card = el('section', 'card notice');
      append(card, el('div', 'card-title', notice.title || '重要提示'));
      append(card, el('p', '', notice.body || '实时数据暂不可用，相关方案需要以官方渠道为准。'));
      return card;
    }
    function renderSection(section) {
      const card = el('section', 'card');
      append(card, el('div', 'card-title', section.title || '路线时间线'));
      if (section.subtitle) append(card, el('p', '', section.subtitle));
      const list = el('div', 'timeline');
      (section.items || []).forEach((item, index) => {
        const row = el('div', 'timeline-item');
        append(row, el('div', 'dot', String(index + 1)));
        const body = el('div', '');
        append(body, el('div', 'item-title', item.title || '路线节点'));
        if (item.subtitle) append(body, el('div', 'item-subtitle', item.subtitle));
        append(row, body);
        append(list, row);
      });
      append(card, list);
      return card;
    }
    function renderOptions(options) {
      const card = el('section', 'card');
      append(card, el('div', 'card-title', '车票方案'));
      const list = el('div', 'options');
      options.forEach((option) => {
        const item = el('article', 'option');
        const head = el('div', 'option-head');
        append(head, el('div', 'item-title', option.label || '方案'));
        if (option.badge) append(head, el('span', 'badge', option.badge));
        append(item, head);
        if (option.route_summary) append(item, el('p', '', option.route_summary));
        const metrics = el('div', 'metrics');
        (option.metrics || []).forEach((metric) => append(metrics, el('span', 'metric', metric)));
        (option.risks || []).forEach((risk) => append(metrics, el('span', 'metric', risk)));
        append(item, metrics);
        append(list, item);
      });
      append(card, list);
      return card;
    }
    function renderSourceStatus(status) {
      if (!status || !status.description) return null;
      const card = el('section', 'card notice');
      append(card, el('div', 'card-title', status.live_data_available ? '数据来源' : '数据来源提醒'));
      append(card, el('p', '', status.description));
      return card;
    }
    function renderEmpty() {
      const card = el('section', 'card empty');
      append(card, el('span', '', '⏳'));
      append(card, el('span', '', '暂无结果'));
      return card;
    }
    function render() {
      app.textContent = '';
      append(app, renderHero());
      const stack = el('div', 'stack');
      (data.notices || []).forEach((notice) => append(stack, renderNotice(notice)));
      append(stack, renderSourceStatus(data.source_status));
      if ((data.ticket_options || []).length) append(stack, renderOptions(data.ticket_options));
      (data.timeline_sections || []).forEach((section) => append(stack, renderSection(section)));
      if (!data.has_result && !(data.timeline_sections || []).length) append(stack, renderEmpty());
      append(app, stack);
      measureHeight();
    }
    function measureHeight() {
      const height = Math.ceil(app.getBoundingClientRect().height + 4);
      if (window.PlanHeight) PlanHeight.postMessage(String(height));
    }
    render();
    setTimeout(measureHeight, 60);
  </script>
</body>
</html>
''';
}

String _buildTicketChoicesHtml(TicketChoicesPayload ticketChoices) {
  final payload = jsonEncode(ticketChoices.toJson());
  return '''
<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=1">
  <style>
    :root {
      color-scheme: light;
      --bg: #f8fbff;
      --surface: #ffffff;
      --surface-soft: #eef7fb;
      --ink: #17212b;
      --muted: #5c6977;
      --line: #d8e2ea;
      --primary: #117b91;
      --primary-soft: #d6f2fa;
      --warning: #8a5a00;
    }
    * { box-sizing: border-box; }
    html, body {
      margin: 0;
      padding: 0;
      background: transparent;
      color: var(--ink);
      font-family: MiSans, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      font-size: 15px;
      line-height: 1.52;
      overflow: hidden;
    }
    .shell { padding: 2px; }
    .hero, .choice {
      background: var(--surface);
      border: 1px solid var(--line);
      border-radius: 8px;
      box-shadow: 0 8px 22px rgba(23, 33, 43, 0.06);
    }
    .hero {
      padding: 16px;
      background: linear-gradient(135deg, #ffffff 0%, #ecf9fc 100%);
    }
    .eyebrow {
      display: inline-flex;
      padding: 4px 9px;
      border-radius: 999px;
      background: var(--primary-soft);
      color: var(--primary);
      font-size: 12px;
      font-weight: 850;
    }
    h1 {
      margin: 12px 0 7px;
      font-size: 22px;
      line-height: 1.24;
      letter-spacing: 0;
    }
    p { margin: 0; color: var(--muted); }
    .stack { display: grid; gap: 12px; margin-top: 12px; }
    .choice { padding: 14px; }
    .choice-head {
      display: flex;
      align-items: flex-start;
      justify-content: space-between;
      gap: 10px;
    }
    .route {
      display: grid;
      grid-template-columns: minmax(0, 1fr) 28px minmax(0, 1fr);
      align-items: center;
      gap: 8px;
      font-weight: 900;
      flex: 1 1 auto;
      min-width: 0;
    }
    .station {
      min-width: 0;
      overflow-wrap: anywhere;
    }
    .arrow {
      width: 28px;
      height: 28px;
      border-radius: 50%;
      display: grid;
      place-items: center;
      background: var(--primary);
      color: white;
      font-weight: 900;
    }
    .badge {
      flex: 0 0 auto;
      border-radius: 999px;
      padding: 4px 8px;
      background: var(--primary-soft);
      color: var(--primary);
      border: 1px solid var(--line);
      font-size: 12px;
      font-weight: 850;
      white-space: nowrap;
    }
    .time {
      margin-top: 8px;
      color: var(--ink);
      font-weight: 800;
      overflow-wrap: anywhere;
    }
    .metrics {
      display: flex;
      flex-wrap: wrap;
      gap: 6px;
      margin-top: 10px;
    }
    .metric {
      max-width: 100%;
      padding: 4px 8px;
      border-radius: 999px;
      background: var(--surface-soft);
      color: var(--muted);
      border: 1px solid var(--line);
      font-size: 12px;
      overflow-wrap: anywhere;
    }
    .segments {
      display: grid;
      gap: 8px;
      margin-top: 12px;
    }
    .segment {
      display: grid;
      grid-template-columns: 28px minmax(0, 1fr);
      gap: 9px;
      padding: 10px;
      border-radius: 8px;
      border: 1px solid var(--line);
      background: #ffffff;
    }
    .segment-index {
      width: 24px;
      height: 24px;
      border-radius: 50%;
      display: grid;
      place-items: center;
      background: var(--primary);
      color: white;
      font-size: 12px;
      font-weight: 900;
    }
    .segment-route {
      font-weight: 850;
      overflow-wrap: anywhere;
    }
    .segment-meta {
      display: flex;
      flex-wrap: wrap;
      gap: 5px;
      margin-top: 6px;
    }
    .risk {
      margin-top: 10px;
      color: var(--warning);
      font-size: 13px;
      overflow-wrap: anywhere;
    }
    @media (max-width: 360px) {
      h1 { font-size: 19px; }
      .hero, .choice { padding: 12px; }
      .choice-head { display: grid; }
      .route { grid-template-columns: minmax(0, 1fr); }
      .arrow { transform: rotate(90deg); }
      .badge { justify-self: start; }
    }
  </style>
</head>
<body>
  <main id="app" class="shell"></main>
  <script>
    const data = $payload;
    const app = document.getElementById('app');
    function text(value) { return value == null ? '' : String(value); }
    function el(tag, className, content) {
      const node = document.createElement(tag);
      if (className) node.className = className;
      if (content !== undefined && content !== null) node.textContent = text(content);
      return node;
    }
    function append(parent, child) {
      if (child) parent.appendChild(child);
      return child;
    }
    function metric(label, value) {
      if (!value) return null;
      return el('span', 'metric', label + '：' + value);
    }
    function routeChain(choice) {
      const segments = choice.segments || [];
      if (!segments.length) return null;
      const stations = [];
      segments.forEach((segment, index) => {
        if (index === 0 && segment.from) stations.push(text(segment.from));
        if (segment.to) stations.push(text(segment.to));
      });
      return stations.filter(Boolean).join(' → ');
    }
    function segmentBadge(choice) {
      const count = (choice.segments || []).length;
      if (count > 1) return count + '段中转';
      if (count === 1) return '直达';
      return '';
    }
    function renderSegments(choice) {
      const segments = choice.segments || [];
      if (!segments.length) return null;
      const list = el('div', 'segments');
      segments.forEach((segment, index) => {
        const item = el('div', 'segment');
        append(item, el('div', 'segment-index', String(index + 1)));
        const body = el('div', '');
        append(body, el('div', 'segment-route', text(segment.from || '出发站') + ' → ' + text(segment.to || '到达站')));
        const meta = el('div', 'segment-meta');
        append(meta, metric('车次', segment.train_number));
        append(meta, metric('时间', segment.time));
        append(meta, metric('座席', segment.seat));
        append(meta, metric('价格', segment.price));
        append(meta, metric('耗时', segment.duration));
        append(body, meta);
        append(item, body);
        append(list, item);
      });
      return list;
    }
    function renderChoice(choice, index) {
      const card = el('article', 'choice');
      const head = el('div', 'choice-head');
      const route = el('div', 'route');
      const chain = routeChain(choice);
      append(route, el('div', 'station', choice.dest || '出发地'));
      append(route, el('div', 'arrow', '→'));
      append(route, el('div', 'station', choice.arrival || '到达地'));
      append(head, route);
      const badge = segmentBadge(choice);
      if (badge) append(head, el('span', 'badge', badge));
      append(card, head);
      if (chain) append(card, el('p', '', chain));
      append(card, el('div', 'time', choice.time || '待确认时间'));
      const metrics = el('div', 'metrics');
      append(metrics, metric('车次', choice.train_number));
      append(metrics, metric('座席', choice.seat));
      append(metrics, metric('价格', choice.price));
      append(metrics, metric('耗时', choice.duration));
      append(metrics, metric('来源', choice.source));
      append(card, metrics);
      append(card, renderSegments(choice));
      if (choice.risk) append(card, el('div', 'risk', choice.risk));
      return card;
    }
    function render() {
      app.textContent = '';
      const hero = el('section', 'hero');
      append(hero, el('div', 'eyebrow', '车票方案'));
      append(hero, el('h1', '', 'Agent 车票查询结果'));
      append(hero, el('p', '', '已按严格 JSON 结构整理可展示方案。'));
      append(app, hero);
      const stack = el('div', 'stack');
      (data.choices || []).forEach((choice, index) => append(stack, renderChoice(choice, index)));
      append(app, stack);
      measureHeight();
    }
    function measureHeight() {
      const height = Math.ceil(app.getBoundingClientRect().height + 4);
      if (window.PlanHeight) PlanHeight.postMessage(String(height));
    }
    render();
    setTimeout(measureHeight, 60);
  </script>
</body>
</html>
''';
}

String _buildTripChoicesHtml(TripChoicesPayload tripChoices) {
  final payload = jsonEncode(tripChoices.toJson());
  return '''
<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=1">
  <style>
    :root {
      color-scheme: light;
      --surface: #ffffff;
      --surface-soft: #eef7fb;
      --ink: #17212b;
      --muted: #5c6977;
      --line: #d8e2ea;
      --primary: #117b91;
      --primary-soft: #d6f2fa;
    }
    * { box-sizing: border-box; }
    html, body {
      margin: 0;
      padding: 0;
      background: transparent;
      color: var(--ink);
      font-family: MiSans, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      font-size: 15px;
      line-height: 1.52;
      overflow: hidden;
    }
    .shell { padding: 2px; }
    .hero, .choice {
      background: var(--surface);
      border: 1px solid var(--line);
      border-radius: 8px;
      box-shadow: 0 8px 22px rgba(23, 33, 43, 0.06);
    }
    .hero {
      padding: 16px;
      background: linear-gradient(135deg, #ffffff 0%, #ecf9fc 100%);
    }
    .eyebrow {
      display: inline-flex;
      padding: 4px 9px;
      border-radius: 999px;
      background: var(--primary-soft);
      color: var(--primary);
      font-size: 12px;
      font-weight: 850;
    }
    h1 {
      margin: 12px 0 7px;
      font-size: 22px;
      line-height: 1.24;
      letter-spacing: 0;
    }
    p { margin: 0; color: var(--muted); }
    .stack { display: grid; gap: 10px; margin-top: 12px; }
    .choice {
      display: grid;
      grid-template-columns: 34px minmax(0, 1fr);
      gap: 10px;
      padding: 14px;
    }
    .index {
      width: 30px;
      height: 30px;
      border-radius: 50%;
      display: grid;
      place-items: center;
      background: var(--primary);
      color: white;
      font-weight: 900;
    }
    .place {
      font-size: 16px;
      font-weight: 900;
      overflow-wrap: anywhere;
    }
    .meta {
      display: flex;
      flex-wrap: wrap;
      gap: 6px;
      margin-top: 8px;
    }
    .pill {
      max-width: 100%;
      padding: 4px 8px;
      border-radius: 999px;
      background: var(--surface-soft);
      color: var(--muted);
      border: 1px solid var(--line);
      font-size: 12px;
      overflow-wrap: anywhere;
    }
    @media (max-width: 360px) {
      h1 { font-size: 19px; }
      .hero, .choice { padding: 12px; }
    }
  </style>
</head>
<body>
  <main id="app" class="shell"></main>
  <script>
    const data = $payload;
    const app = document.getElementById('app');
    function text(value) { return value == null ? '' : String(value); }
    function el(tag, className, content) {
      const node = document.createElement(tag);
      if (className) node.className = className;
      if (content !== undefined && content !== null) node.textContent = text(content);
      return node;
    }
    function append(parent, child) {
      if (child) parent.appendChild(child);
      return child;
    }
    function pill(label, value) {
      if (!value) return null;
      return el('span', 'pill', label + '：' + value);
    }
    function renderChoice(choice) {
      const card = el('article', 'choice');
      append(card, el('div', 'index', choice.index || ''));
      const body = el('div', '');
      append(body, el('div', 'place', choice.place || '地点'));
      const meta = el('div', 'meta');
      append(meta, pill('类别', choice.category));
      append(meta, pill('时间', choice.time));
      append(meta, pill('停留', choice.duration));
      append(body, meta);
      append(card, body);
      return card;
    }
    function render() {
      app.textContent = '';
      const hero = el('section', 'hero');
      append(hero, el('div', 'eyebrow', '旅行方案'));
      append(hero, el('h1', '', '规划结果'));
      append(hero, el('p', '', '已按地点顺序整理可执行的旅行节点。'));
      append(app, hero);
      const stack = el('div', 'stack');
      (data.choices || []).forEach((choice) => append(stack, renderChoice(choice)));
      append(app, stack);
      measureHeight();
    }
    function measureHeight() {
      const height = Math.ceil(app.getBoundingClientRect().height + 4);
      if (window.PlanHeight) PlanHeight.postMessage(String(height));
    }
    render();
    setTimeout(measureHeight, 60);
  </script>
</body>
</html>
''';
}
