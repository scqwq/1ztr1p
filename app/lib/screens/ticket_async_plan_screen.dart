import 'dart:async';

import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/logging/app_logger.dart';
import 'package:f_1ztrip/models/ticket_plan_request.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/providers/message_center_provider.dart';
import 'package:f_1ztrip/services/api_error.dart';
import 'package:f_1ztrip/services/api_service.dart';
import 'package:f_1ztrip/utils/date_format.dart';
import 'package:f_1ztrip/widgets/plan_html_webview.dart';
import 'package:f_1ztrip/widgets/travel_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:gap/gap.dart';

const _ticketSky = Color(0xff0ea5e9);
const _ticketCyan = Color(0xff38bdf8);
const _ticketInk = Color(0xff0c4a6e);
const _ticketSurface = Color(0xfff0f9ff);
const _ticketOrange = Color(0xfff97316);
const _ticketPollInterval = Duration(seconds: 25);

class TicketAsyncPlanScreen extends ConsumerStatefulWidget {
  final TicketPlanRequest request;
  final String? initialTitle;
  final String? initialAsyncId;

  const TicketAsyncPlanScreen({
    super.key,
    required this.request,
    this.initialTitle,
    this.initialAsyncId,
  });

  @override
  ConsumerState<TicketAsyncPlanScreen> createState() =>
      _TicketAsyncPlanScreenState();
}

class _TicketAsyncPlanScreenState extends ConsumerState<TicketAsyncPlanScreen> {
  static final _log = AppLogger.forModule('TicketAsyncPlan');
  Timer? _pollTimer;
  Timer? _visualTimer;
  AsyncTask? _task;
  String? _selectedAsyncId;
  String? _failureMessage;
  DateTime? _lastCheckedAt;
  bool _isSubmitting = false;
  bool _isQuerying = false;
  DateTime _visualNow = DateTime.now();

  @override
  void initState() {
    super.initState();
    final initialAsyncId = widget.initialAsyncId?.trim();
    if (initialAsyncId != null && initialAsyncId.isNotEmpty) {
      _selectedAsyncId = initialAsyncId;
      WidgetsBinding.instance.addPostFrameCallback(
        (_) => _queryTask(asyncId: initialAsyncId),
      );
    } else {
      WidgetsBinding.instance.addPostFrameCallback((_) => _submitTicketTask());
    }
    _visualTimer = Timer.periodic(const Duration(seconds: 1), (_) {
      if (!mounted) return;
      setState(() => _visualNow = DateTime.now());
    });
  }

  @override
  void dispose() {
    _stopPolling();
    _visualTimer?.cancel();
    super.dispose();
  }

  Future<void> _submitTicketTask() async {
    if (_isSubmitting) return;
    _stopPolling();
    setState(() {
      _isSubmitting = true;
      _isQuerying = false;
      _failureMessage = null;
      _task = null;
      _selectedAsyncId = null;
      _lastCheckedAt = null;
    });

    _log.info('Submitting ticket async plan');
    try {
      final task = await ref
          .read(apiServiceProvider)
          .createTicketAsyncPlan(widget.request);
      if (!mounted) return;
      setState(() {
        _task = task;
        _selectedAsyncId = task.asyncId;
        _lastCheckedAt = DateTime.now();
      });
      _syncPolling(task);
      _log.info('Ticket async task created asyncId=${task.asyncId}');
      await _queryTask(asyncId: task.asyncId);
    } catch (e, stackTrace) {
      if (!mounted) return;
      final error = AppError.from(
        e,
        area: 'TICKET-ASYNC-CREATE',
        stackTrace: stackTrace,
        fallbackTitle: '车票任务创建失败',
        fallbackMessage: '暂时无法下发车票查询，请稍后重试。',
      );
      logAppError(error, module: 'TicketAsyncPlan');
      setState(() => _failureMessage = error.userMessage);
    } finally {
      if (mounted) {
        setState(() => _isSubmitting = false);
      }
    }
  }

  Future<void> _queryTask({String? asyncId}) async {
    final id = (asyncId ?? _selectedAsyncId ?? '').trim();
    if (id.isEmpty || _isQuerying) return;

    setState(() {
      _isQuerying = true;
      _failureMessage = null;
    });

    try {
      final task = await ref.read(apiServiceProvider).getAsyncTask(id);
      if (!mounted) return;
      setState(() {
        _task = task;
        _selectedAsyncId = task.asyncId;
        _lastCheckedAt = DateTime.now();
      });
      _recordTaskResult(task);
      _syncPolling(task);
    } catch (e, stackTrace) {
      if (!mounted) return;
      final error = AppError.from(
        e,
        area: 'TICKET-ASYNC-QUERY',
        stackTrace: stackTrace,
        fallbackTitle: '查询失败',
        fallbackMessage: '暂时无法查询车票任务，请稍后重试。',
      );
      logAppError(error, module: 'TicketAsyncPlan');
      _stopPolling();
      setState(() => _failureMessage = error.userMessage);
    } finally {
      if (mounted) {
        setState(() => _isQuerying = false);
      }
    }
  }

  void _syncPolling(AsyncTask task) {
    if (task.isRunning) {
      _startPolling();
      return;
    }
    _stopPolling();
  }

  void _startPolling() {
    if (_pollTimer?.isActive == true) return;
    _log.info('Started ticket async polling');
    _pollTimer = Timer.periodic(_ticketPollInterval, (_) {
      if (!_isQuerying && _selectedAsyncId != null) {
        _queryTask(asyncId: _selectedAsyncId);
      }
    });
  }

  void _stopPolling() {
    if (_pollTimer != null) {
      _log.info('Stopped ticket async polling');
    }
    _pollTimer?.cancel();
    _pollTimer = null;
  }

  void _recordTaskResult(AsyncTask task) {
    if (task.status != 'succeeded' && task.status != 'failed') return;
    ref
        .read(messageCenterProvider.notifier)
        .recordAsyncTaskResult(task: task, title: _pageTitle);
  }

  String get _pageTitle {
    final title = widget.initialTitle?.trim();
    if (title != null && title.isNotEmpty) return title;
    return '${widget.request.origin} 到 ${widget.request.destination} 车票规划';
  }

  @override
  Widget build(BuildContext context) {
    final task = _task;
    return Scaffold(
      backgroundColor: _ticketSurface,
      appBar: AppBar(
        backgroundColor: _ticketSurface,
        foregroundColor: _ticketInk,
        elevation: 0,
        leading: const BackButton(),
        title: const Text('火车票方案'),
        actions: [
          IconButton(
            key: const Key('ticket_async_refresh_button'),
            tooltip: '刷新查询结果',
            onPressed: _selectedAsyncId == null || _isQuerying
                ? null
                : () => _queryTask(),
            icon: const Icon(Icons.refresh_rounded),
          ),
        ],
      ),
      body: LayoutBuilder(
        builder: (context, constraints) {
          return Center(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 820),
              child: ListView(
                key: const Key('ticket_async_scroll'),
                padding: EdgeInsets.fromLTRB(
                  16,
                  12,
                  16,
                  24 + MediaQuery.paddingOf(context).bottom,
                ),
                children: [
                  _TicketHero(title: _pageTitle),
                  const Gap(12),
                  _TicketRequestPanel(request: widget.request),
                  const Gap(12),
                  _TicketStatusPanel(
                    task: task,
                    isSubmitting: _isSubmitting,
                    isQuerying: _isQuerying,
                    lastCheckedAt: _lastCheckedAt,
                    now: _visualNow,
                  ),
                  const Gap(12),
                  _TicketResultPanel(
                    task: task,
                    failureMessage: _failureMessage,
                    isSubmitting: _isSubmitting,
                    onRetry: _submitTicketTask,
                  ),
                ],
              ),
            ),
          );
        },
      ),
    );
  }
}

class _TicketHero extends StatelessWidget {
  final String title;

  const _TicketHero({required this.title});

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;
    return _TicketPanel(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const ZTripBrandMark(size: 42),
          const Gap(12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: textTheme.titleLarge?.copyWith(
                    color: _ticketInk,
                    fontWeight: FontWeight.w900,
                    height: 1.18,
                  ),
                ),
                const Gap(6),
                Text(
                  '专属车票查询页会持续刷新结果，并在方案通过结构校验后展示卡片。',
                  style: textTheme.bodyMedium?.copyWith(
                    color: _ticketInk.withValues(alpha: 0.72),
                    height: 1.38,
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _TicketRequestPanel extends StatelessWidget {
  final TicketPlanRequest request;

  const _TicketRequestPanel({required this.request});

  @override
  Widget build(BuildContext context) {
    final items = <_TicketMetaItem>[
      _TicketMetaItem(Icons.trip_origin_rounded, '出发地', request.origin),
      _TicketMetaItem(Icons.flag_rounded, '到达地', request.destination),
      _TicketMetaItem(Icons.calendar_month_rounded, '日期', request.displayDate),
      _TicketMetaItem(Icons.tune_rounded, '偏好', request.preference),
      _TicketMetaItem(
        Icons.alt_route_rounded,
        '中转',
        request.acceptTransfer ? '接受合理中转' : '优先直达',
      ),
      if (request.budget.isNotEmpty)
        _TicketMetaItem(Icons.payments_rounded, '预算', request.budget),
      if (request.seat.isNotEmpty)
        _TicketMetaItem(Icons.event_seat_rounded, '座席', request.seat),
      if (request.latestArrival.isNotEmpty)
        _TicketMetaItem(Icons.schedule_rounded, '最晚到达', request.latestArrival),
    ];

    return _TicketPanel(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          _SectionTitle(icon: Icons.fact_check_rounded, title: '本次查询条件'),
          const Gap(12),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [for (final item in items) _TicketMetaChip(item: item)],
          ),
          if (request.notes.isNotEmpty) ...[
            const Gap(10),
            Text(
              request.notes,
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                color: _ticketInk.withValues(alpha: 0.76),
                height: 1.42,
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _TicketStatusPanel extends StatelessWidget {
  final AsyncTask? task;
  final bool isSubmitting;
  final bool isQuerying;
  final DateTime? lastCheckedAt;
  final DateTime now;

  const _TicketStatusPanel({
    required this.task,
    required this.isSubmitting,
    required this.isQuerying,
    required this.lastCheckedAt,
    required this.now,
  });

  @override
  Widget build(BuildContext context) {
    final status = task?.status ?? (isSubmitting ? 'pending' : 'idle');
    final progress = _ticketVisualProgress(task, now, isSubmitting);
    final countdown = _ticketRefreshCountdown(lastCheckedAt, now);
    final isActive = isSubmitting || isQuerying || task?.isRunning == true;
    return _TicketPanel(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              const Expanded(
                child: _SectionTitle(
                  icon: Icons.query_stats_rounded,
                  title: '查询进度',
                ),
              ),
              _TicketStatusChip(status: status),
            ],
          ),
          const Gap(12),
          _TicketStepRail(status: status, task: task),
          if (isActive || task?.status == 'succeeded') ...[
            const Gap(12),
            TweenAnimationBuilder<double>(
              tween: Tween<double>(begin: 0, end: progress),
              duration: const Duration(milliseconds: 520),
              curve: Curves.easeOutCubic,
              builder: (context, value, _) {
                return ClipRRect(
                  borderRadius: BorderRadius.circular(999),
                  child: LinearProgressIndicator(
                    value: value,
                    minHeight: 6,
                    color: _ticketSky,
                    backgroundColor: const Color(0xffd8eef8),
                  ),
                );
              },
            ),
            const Gap(8),
            Text(
              _ticketActivityText(task, isSubmitting, isQuerying),
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                color: _ticketInk.withValues(alpha: 0.72),
                fontWeight: FontWeight.w700,
              ),
            ),
          ],
          if (lastCheckedAt != null) ...[
            const Gap(10),
            Text(
              task?.isRunning == true
                  ? '上次刷新：${formatDisplayDateTime(lastCheckedAt)} · 下次刷新：${countdown <= 0 ? '即将刷新' : '$countdown 秒后'}'
                  : '上次刷新：${formatDisplayDateTime(lastCheckedAt)}',
              style: Theme.of(context).textTheme.bodySmall?.copyWith(
                color: _ticketInk.withValues(alpha: 0.62),
              ),
            ),
          ],
        ],
      ),
    );
  }
}

double _ticketVisualProgress(AsyncTask? task, DateTime now, bool isSubmitting) {
  if (task == null) return isSubmitting ? 0.08 : 0;
  if (task.status == 'succeeded') return 1;
  if (task.status == 'failed') return 1;

  var progress = task.status == 'pending' ? 0.1 : 0.18;
  if (task.chunks.isNotEmpty) {
    final chunkProgress = 0.28 + (task.chunks.length * 0.035).clamp(0, 0.34);
    if (chunkProgress > progress) progress = chunkProgress.toDouble();
  }
  if (task.ticketChoicesError != null) {
    progress = progress < 0.74 ? 0.74 : progress;
  }
  if (task.ticketChoices != null) {
    progress = 0.94;
  }
  final startedAt = task.startedAt ?? task.createdAt;
  if (startedAt != null) {
    final elapsedSeconds = now.difference(startedAt).inSeconds.clamp(0, 180);
    progress += elapsedSeconds / 180 * 0.12;
  }
  return progress.clamp(0.06, 0.94).toDouble();
}

int _ticketRefreshCountdown(DateTime? lastCheckedAt, DateTime now) {
  if (lastCheckedAt == null) return _ticketPollInterval.inSeconds;
  final remaining = _ticketPollInterval - now.difference(lastCheckedAt);
  return remaining.inSeconds.clamp(0, _ticketPollInterval.inSeconds).toInt();
}

String _ticketActivityText(
  AsyncTask? task,
  bool isSubmitting,
  bool isQuerying,
) {
  if (isSubmitting) return '正在提交车票查询任务';
  if (isQuerying) return '正在拉取最新进度';
  if (task == null) return '准备查询车票方案';
  if (task.status == 'succeeded') return '车票方案已整理完成';
  if (task.status == 'failed') return '车票查询失败';
  if (task.ticketChoicesError != null) return '正在重新整理车票方案结构';
  if (task.chunks.any((chunk) => chunk.type == 'tool')) return '正在查询和比对票源';
  if (task.chunks.isNotEmpty) return 'Agent 正在整理可选方案';
  return task.status == 'pending' ? '任务已排队' : 'Agent 正在理解查询条件';
}

class _TicketResultPanel extends StatelessWidget {
  final AsyncTask? task;
  final String? failureMessage;
  final bool isSubmitting;
  final VoidCallback onRetry;

  const _TicketResultPanel({
    required this.task,
    required this.failureMessage,
    required this.isSubmitting,
    required this.onRetry,
  });

  @override
  Widget build(BuildContext context) {
    final task = this.task;
    final choices = task?.ticketChoices;
    final hasChoices = choices != null && choices.choices.isNotEmpty;
    final isFailed = task?.status == 'failed' || failureMessage != null;

    return _TicketPanel(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const _SectionTitle(
            icon: Icons.confirmation_number_rounded,
            title: '车票方案',
          ),
          const Gap(12),
          AnimatedSwitcher(
            duration: const Duration(milliseconds: 220),
            child: isFailed
                ? _TicketFailureState(
                    key: ValueKey('failure_${task?.asyncId ?? 'submit'}'),
                    message: failureMessage ?? _taskErrorMessage(task?.error),
                    onRetry: onRetry,
                  )
                : hasChoices
                ? PlanHtmlWebView(
                    key: ValueKey('ticket_choices_${task!.asyncId}'),
                    ticketChoices: choices,
                  )
                : task?.isRunning == true && task?.ticketChoicesError != null
                ? _TicketRepairingResult(
                    key: ValueKey('repairing_${task!.asyncId}'),
                    error: task.ticketChoicesError!,
                  )
                : task?.status == 'succeeded'
                ? _TicketEmptyResult(
                    key: ValueKey('empty_${task!.asyncId}'),
                    result: task.result,
                  )
                : _TicketWaitingResult(
                    key: const ValueKey('waiting'),
                    isSubmitting: isSubmitting,
                  ),
          ),
        ],
      ),
    );
  }
}

class _TicketStepRail extends StatelessWidget {
  final String status;
  final AsyncTask? task;

  const _TicketStepRail({required this.status, required this.task});

  @override
  Widget build(BuildContext context) {
    final activeIndex = _activeStepIndex(status, task);
    final failed = status == 'failed';
    final steps = const [
      _TicketStepData(Icons.send_rounded, '已提交'),
      _TicketStepData(Icons.travel_explore_rounded, 'Agent 查询票源'),
      _TicketStepData(Icons.verified_rounded, '校验方案'),
      _TicketStepData(Icons.view_agenda_rounded, '整理结果'),
    ];
    return LayoutBuilder(
      builder: (context, constraints) {
        final narrow = constraints.maxWidth < 560;
        final tiles = [
          for (var i = 0; i < steps.length; i++)
            _TicketStepTile(
              data: steps[i],
              status: _stepStatus(i, activeIndex, failed),
              compact: narrow,
            ),
        ];
        if (narrow) {
          return Column(
            children: [
              for (var i = 0; i < tiles.length; i++) ...[
                tiles[i],
                if (i != tiles.length - 1) const Gap(8),
              ],
            ],
          );
        }
        return Row(
          children: [
            for (var i = 0; i < tiles.length; i++) ...[
              Expanded(child: tiles[i]),
              if (i != tiles.length - 1) const Gap(8),
            ],
          ],
        );
      },
    );
  }

  int _activeStepIndex(String status, AsyncTask? task) {
    if (status == 'succeeded') return 3;
    if (status == 'failed') return 1;
    if (task == null) return 0;
    if (task.chunks.length >= 2) return 2;
    if (task.chunks.isNotEmpty || task.status == 'running') return 1;
    return 0;
  }

  _TicketStepVisualStatus _stepStatus(int index, int activeIndex, bool failed) {
    if (failed && index == activeIndex) return _TicketStepVisualStatus.failed;
    if (index < activeIndex) return _TicketStepVisualStatus.done;
    if (index == activeIndex) return _TicketStepVisualStatus.active;
    return _TicketStepVisualStatus.pending;
  }
}

class _TicketStepTile extends StatelessWidget {
  final _TicketStepData data;
  final _TicketStepVisualStatus status;
  final bool compact;

  const _TicketStepTile({
    required this.data,
    required this.status,
    required this.compact,
  });

  @override
  Widget build(BuildContext context) {
    final color = switch (status) {
      _TicketStepVisualStatus.done => _ticketSky,
      _TicketStepVisualStatus.active => _ticketOrange,
      _TicketStepVisualStatus.failed => Theme.of(context).colorScheme.error,
      _TicketStepVisualStatus.pending => _ticketInk.withValues(alpha: 0.34),
    };
    final background = switch (status) {
      _TicketStepVisualStatus.done => _ticketSky.withValues(alpha: 0.12),
      _TicketStepVisualStatus.active => _ticketOrange.withValues(alpha: 0.12),
      _TicketStepVisualStatus.failed => Theme.of(
        context,
      ).colorScheme.errorContainer.withValues(alpha: 0.5),
      _TicketStepVisualStatus.pending => Colors.white,
    };
    return DecoratedBox(
      decoration: BoxDecoration(
        color: background,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: color.withValues(alpha: 0.45)),
      ),
      child: Padding(
        padding: EdgeInsets.symmetric(
          horizontal: compact ? 12 : 8,
          vertical: compact ? 10 : 12,
        ),
        child: Row(
          mainAxisAlignment: compact
              ? MainAxisAlignment.start
              : MainAxisAlignment.center,
          children: [
            Icon(data.icon, size: 18, color: color),
            const Gap(6),
            Flexible(
              child: Text(
                data.label,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.labelMedium?.copyWith(
                  color: status == _TicketStepVisualStatus.pending
                      ? _ticketInk.withValues(alpha: 0.54)
                      : _ticketInk,
                  fontWeight: FontWeight.w800,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _TicketWaitingResult extends StatelessWidget {
  final bool isSubmitting;

  const _TicketWaitingResult({super.key, required this.isSubmitting});

  @override
  Widget build(BuildContext context) {
    return _SoftStateBox(
      icon: Icons.hourglass_top_rounded,
      title: isSubmitting ? '正在提交车票查询' : '正在等待 Agent 返回车票方案',
      body: '查询完成后，这里会直接展示通过结构校验的车票卡片。',
    );
  }
}

class _TicketRepairingResult extends StatelessWidget {
  final StructuredResultError error;

  const _TicketRepairingResult({super.key, required this.error});

  @override
  Widget build(BuildContext context) {
    final attemptText = error.attempt > 0 ? '第 ${error.attempt} 次修复中' : '正在修复';
    return _SoftStateBox(
      icon: Icons.auto_fix_high_rounded,
      title: '正在修复车票方案格式',
      body: '$attemptText，后端已把结构校验错误返回给 Agent 重新输出。',
    );
  }
}

class _TicketEmptyResult extends StatelessWidget {
  final String result;

  const _TicketEmptyResult({super.key, required this.result});

  @override
  Widget build(BuildContext context) {
    final text = result.trim();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const _SoftStateBox(
          icon: Icons.search_off_rounded,
          title: '暂无可展示车票方案',
          body: 'Agent 没有返回通过校验的 ticket_choices，可能是实时票源不可用或方案未通过校验。',
        ),
        if (text.isNotEmpty) ...[
          const Gap(10),
          SelectableText(
            _compactResult(text),
            style: Theme.of(context).textTheme.bodyMedium?.copyWith(
              color: _ticketInk.withValues(alpha: 0.78),
              height: 1.48,
            ),
          ),
        ],
      ],
    );
  }
}

class _TicketFailureState extends StatelessWidget {
  final String message;
  final VoidCallback onRetry;

  const _TicketFailureState({
    super.key,
    required this.message,
    required this.onRetry,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: colorScheme.errorContainer.withValues(alpha: 0.42),
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: colorScheme.error.withValues(alpha: 0.32)),
      ),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(Icons.error_outline_rounded, color: colorScheme.error),
                const Gap(8),
                Expanded(
                  child: Text(
                    '车票查询失败',
                    style: Theme.of(context).textTheme.titleSmall?.copyWith(
                      color: colorScheme.onErrorContainer,
                      fontWeight: FontWeight.w900,
                    ),
                  ),
                ),
              ],
            ),
            const Gap(8),
            Text(
              message,
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                color: colorScheme.onErrorContainer,
                height: 1.42,
              ),
            ),
            const Gap(12),
            FilledButton.icon(
              key: const Key('ticket_async_retry_button'),
              onPressed: onRetry,
              icon: const Icon(Icons.refresh_rounded),
              label: const Text('重试查询'),
            ),
          ],
        ),
      ),
    );
  }
}

class _SoftStateBox extends StatelessWidget {
  final IconData icon;
  final String title;
  final String body;

  const _SoftStateBox({
    required this.icon,
    required this.title,
    required this.body,
  });

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: const Color(0xffe8f7fc),
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: _ticketCyan.withValues(alpha: 0.28)),
      ),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Icon(icon, color: _ticketSky),
            const Gap(10),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    title,
                    style: Theme.of(context).textTheme.titleSmall?.copyWith(
                      color: _ticketInk,
                      fontWeight: FontWeight.w900,
                    ),
                  ),
                  const Gap(4),
                  Text(
                    body,
                    style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                      color: _ticketInk.withValues(alpha: 0.72),
                      height: 1.4,
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _TicketStatusChip extends StatelessWidget {
  final String status;

  const _TicketStatusChip({required this.status});

  @override
  Widget build(BuildContext context) {
    final label = switch (status) {
      'pending' => '等待中',
      'running' => '查询中',
      'succeeded' => '已完成',
      'failed' => '失败',
      _ => '准备中',
    };
    final color = switch (status) {
      'succeeded' => _ticketSky,
      'failed' => Theme.of(context).colorScheme.error,
      'pending' || 'running' => _ticketOrange,
      _ => _ticketInk.withValues(alpha: 0.55),
    };
    return DecoratedBox(
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.12),
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: color.withValues(alpha: 0.32)),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
        child: Text(
          label,
          style: Theme.of(context).textTheme.labelMedium?.copyWith(
            color: color,
            fontWeight: FontWeight.w900,
          ),
        ),
      ),
    );
  }
}

class _SectionTitle extends StatelessWidget {
  final IconData icon;
  final String title;

  const _SectionTitle({required this.icon, required this.title});

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        Icon(icon, color: _ticketSky, size: 20),
        const Gap(8),
        Expanded(
          child: Text(
            title,
            style: Theme.of(context).textTheme.titleMedium?.copyWith(
              color: _ticketInk,
              fontWeight: FontWeight.w900,
            ),
          ),
        ),
      ],
    );
  }
}

class _TicketMetaChip extends StatelessWidget {
  final _TicketMetaItem item;

  const _TicketMetaChip({required this.item});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: _ticketCyan.withValues(alpha: 0.28)),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(item.icon, color: _ticketSky, size: 16),
            const Gap(5),
            Text(
              '${item.label}：',
              style: Theme.of(context).textTheme.labelMedium?.copyWith(
                color: _ticketInk.withValues(alpha: 0.68),
                fontWeight: FontWeight.w700,
              ),
            ),
            ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 220),
              child: Text(
                item.value,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.labelMedium?.copyWith(
                  color: _ticketInk,
                  fontWeight: FontWeight.w900,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _TicketPanel extends StatelessWidget {
  final Widget child;

  const _TicketPanel({required this.child});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: _ticketCyan.withValues(alpha: 0.22)),
        boxShadow: [
          BoxShadow(
            color: _ticketInk.withValues(alpha: 0.06),
            blurRadius: 18,
            offset: const Offset(0, 8),
          ),
        ],
      ),
      child: Padding(padding: const EdgeInsets.all(14), child: child),
    );
  }
}

class _TicketMetaItem {
  final IconData icon;
  final String label;
  final String value;

  const _TicketMetaItem(this.icon, this.label, this.value);
}

class _TicketStepData {
  final IconData icon;
  final String label;

  const _TicketStepData(this.icon, this.label);
}

enum _TicketStepVisualStatus { done, active, pending, failed }

String _taskErrorMessage(AsyncTaskError? error) {
  if (error == null) return '任务执行失败，请稍后重试。';
  if (error.errmsg == '车票方案结构校验失败，请重试查询。') {
    return error.errmsg;
  }
  return AppError.from(
    ApiEnvelopeException(
      errcode: error.errcode,
      errmsg: error.errmsg,
      data: null,
    ),
    area: 'TICKET-ASYNC-TASK',
    fallbackTitle: '任务失败',
    fallbackMessage: '任务执行失败，请稍后重试。',
  ).userMessage;
}

String _compactResult(String value) {
  final compact = value.replaceAll(RegExp(r'\s+'), ' ').trim();
  if (compact.runes.length <= 320) return compact;
  return '${String.fromCharCodes(compact.runes.take(320))}...';
}
