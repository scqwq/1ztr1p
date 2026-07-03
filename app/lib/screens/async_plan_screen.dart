import 'dart:async';
import 'dart:ui';

import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/genui/a2ui_helpers.dart';
import 'package:f_1ztrip/genui/catalog_items.dart';
import 'package:f_1ztrip/models/async_plan_presentation.dart';
import 'package:f_1ztrip/models/ticket_plan_request.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/providers/message_center_provider.dart';
import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/router/navigation.dart';
import 'package:f_1ztrip/screens/user_profile_screen.dart';
import 'package:f_1ztrip/services/api_error.dart';
import 'package:f_1ztrip/services/api_service.dart';
import 'package:f_1ztrip/utils/date_format.dart';
import 'package:f_1ztrip/widgets/app_markdown.dart';
import 'package:f_1ztrip/widgets/app_toast.dart';
import 'package:f_1ztrip/widgets/plan_html_webview.dart';
import 'package:f_1ztrip/widgets/travel_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_advanced_drawer/flutter_advanced_drawer.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:gap/gap.dart';
import 'package:genui/genui.dart' as genui;

class AsyncPlanScreen extends ConsumerStatefulWidget {
  final String? initialPrompt;
  final bool autoSubmit;
  final String? initialAsyncId;
  final String? initialTitle;
  final TicketPlanRequest? ticketRequest;

  const AsyncPlanScreen({
    super.key,
    this.initialPrompt,
    this.autoSubmit = false,
    this.initialAsyncId,
    this.initialTitle,
    this.ticketRequest,
  });

  @override
  ConsumerState<AsyncPlanScreen> createState() => _AsyncPlanScreenState();
}

class _AsyncPlanScreenState extends ConsumerState<AsyncPlanScreen> {
  final _promptController = TextEditingController();
  final _scrollController = ScrollController();
  final _drawerController = AdvancedDrawerController();
  late genui.SurfaceController _surfaceController;
  List<String> _surfaceIds = [];
  Timer? _pollTimer;
  AsyncTask? _task;
  final List<_TrackedAsyncTask> _tasks = [];
  String? _selectedAsyncId;
  String? _retryFailure;
  DateTime? _lastCheckedAt;
  DateTimeRange? _selectedDateRange;
  String? _datePromptToken;
  bool _isSubmitting = false;
  bool _isQuerying = false;
  bool _isLoadingTasks = false;

  @override
  void initState() {
    super.initState();
    _surfaceController = genui.SurfaceController(catalogs: [travelCatalog()]);
    final initialPrompt = widget.initialPrompt?.trim();
    if (initialPrompt != null && initialPrompt.isNotEmpty) {
      _promptController.text = initialPrompt;
      _promptController.selection = TextSelection.collapsed(
        offset: initialPrompt.length,
      );
      if (widget.autoSubmit) {
        WidgetsBinding.instance.addPostFrameCallback((_) => _submitPlan());
      }
    } else if (widget.ticketRequest != null && widget.autoSubmit) {
      WidgetsBinding.instance.addPostFrameCallback((_) => _submitPlan());
    }
    final initialAsyncId = widget.initialAsyncId?.trim();
    if (initialAsyncId != null && initialAsyncId.isNotEmpty) {
      _selectedAsyncId = initialAsyncId;
      _tasks.insert(
        0,
        _TrackedAsyncTask.pending(
          asyncId: initialAsyncId,
          title: widget.initialTitle?.trim().isNotEmpty == true
              ? widget.initialTitle!.trim()
              : '异步规划任务',
        ),
      );
      WidgetsBinding.instance.addPostFrameCallback(
        (_) => _queryTask(asyncId: initialAsyncId),
      );
    }
    WidgetsBinding.instance.addPostFrameCallback((_) => _loadTasks());
  }

  @override
  void dispose() {
    _stopPolling();
    _promptController.dispose();
    _scrollController.dispose();
    _drawerController.dispose();
    _surfaceController.dispose();
    super.dispose();
  }

  Future<void> _loadTasks() async {
    if (_isLoadingTasks) return;
    setState(() => _isLoadingTasks = true);
    try {
      final api = ref.read(apiServiceProvider);
      final taskList = await api.listAsyncTasks();
      if (!mounted) return;
      setState(() {
        for (final task in taskList.tasks.reversed) {
          _upsertTrackedTask(task);
        }
      });
    } catch (e, stackTrace) {
      if (!mounted) return;
      final error = AppError.from(
        e,
        area: 'ASYNC-LIST',
        stackTrace: stackTrace,
        fallbackTitle: '任务列表加载失败',
        fallbackMessage: '暂时无法加载历史任务。',
      );
      logAppError(error);
      showErrorToast(context, error);
    } finally {
      if (mounted) {
        setState(() => _isLoadingTasks = false);
      }
    }
  }

  Future<void> _submitPlan() async {
    final prompt = _promptController.text.trim();
    final ticketRequest = widget.ticketRequest;
    if ((prompt.isEmpty && ticketRequest == null) || _isSubmitting) return;

    _stopPolling();
    setState(() {
      _isSubmitting = true;
      _retryFailure = null;
      _task = null;
      _lastCheckedAt = null;
    });

    try {
      final api = ref.read(apiServiceProvider);
      final task = ticketRequest == null
          ? await api.createAsyncPlan(prompt)
          : await api.createTicketAsyncPlan(ticketRequest);
      if (!mounted) return;
      final checkedAt = DateTime.now();
      setState(() {
        _selectTask(
          task,
          title: _initialTaskTitle(prompt, ticketRequest),
          checkedAt: checkedAt,
        );
      });
      _syncPolling(task);
      await _queryTask(asyncId: task.asyncId);
    } catch (e, stackTrace) {
      if (!mounted) return;
      final error = AppError.from(
        e,
        area: 'ASYNC-CREATE',
        stackTrace: stackTrace,
        fallbackTitle: '异步任务创建失败',
        fallbackMessage: '暂时无法下发规划任务，请稍后重试。',
      );
      logAppError(error);
      showErrorToast(context, error);
      setState(() => _retryFailure = 'submit');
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
      _retryFailure = null;
    });

    try {
      final api = ref.read(apiServiceProvider);
      final task = await api.getAsyncTask(id);
      if (!mounted) return;
      final checkedAt = DateTime.now();
      setState(() {
        _selectTask(task, checkedAt: checkedAt);
      });
      _recordTaskResult(task);
      _syncPolling(task);
      _scrollToResult();
    } catch (e, stackTrace) {
      if (!mounted) return;
      final error = AppError.from(
        e,
        area: 'ASYNC-QUERY',
        stackTrace: stackTrace,
        fallbackTitle: '查询失败',
        fallbackMessage: '暂时无法查询异步任务，请稍后重试。',
      );
      logAppError(error);
      showErrorToast(context, error);
      _stopPolling();
      setState(() => _retryFailure = 'query');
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
    _pollTimer = Timer.periodic(const Duration(seconds: 10), (_) {
      if (!_isQuerying && _selectedAsyncId != null) {
        _queryTask(asyncId: _selectedAsyncId);
      }
    });
  }

  void _stopPolling() {
    _pollTimer?.cancel();
    _pollTimer = null;
  }

  void _newTask() {
    _drawerController.hideDrawer();
    _stopPolling();
    setState(() {
      _task = null;
      _selectedAsyncId = null;
      _lastCheckedAt = null;
      _retryFailure = null;
      _replayGenUISurfaces(null);
    });
  }

  void _openTask(String asyncId) {
    _drawerController.hideDrawer();
    final existing = _taskById(asyncId);
    if (existing == null) return;
    setState(() {
      _task = existing.task;
      _selectedAsyncId = existing.task.asyncId;
      _lastCheckedAt = existing.lastCheckedAt;
      _retryFailure = null;
    });
    _syncPolling(existing.task);
    _queryTask(asyncId: asyncId);
  }

  Future<void> _deleteTask(String asyncId) async {
    final index = _tasks.indexWhere((item) => item.task.asyncId == asyncId);
    if (index == -1) return;
    final removed = _tasks[index];
    final wasSelected = _selectedAsyncId == asyncId;
    setState(() {
      _tasks.removeAt(index);
      if (wasSelected) {
        _task = null;
        _selectedAsyncId = null;
        _lastCheckedAt = null;
        _retryFailure = null;
        _replayGenUISurfaces(null);
        _stopPolling();
      }
    });

    try {
      final api = ref.read(apiServiceProvider);
      await api.deleteAsyncTask(asyncId);
    } catch (e, stackTrace) {
      if (!mounted) return;
      final error = AppError.from(
        e,
        area: 'ASYNC-DELETE',
        stackTrace: stackTrace,
        fallbackTitle: '删除失败',
        fallbackMessage: '暂时无法删除任务，请稍后重试。',
      );
      logAppError(error);
      showErrorToast(context, error);
      setState(() {
        final insertAt = index.clamp(0, _tasks.length);
        _tasks.insert(insertAt, removed);
        if (wasSelected) {
          _task = removed.task;
          _selectedAsyncId = removed.task.asyncId;
          _lastCheckedAt = removed.lastCheckedAt;
          _replayGenUISurfaces(removed.task);
          _syncPolling(removed.task);
        }
      });
    }
  }

  void _upsertTrackedTask(AsyncTask task) {
    final title = (task.title?.trim().isNotEmpty == true)
        ? task.title!.trim()
        : _taskById(task.asyncId)?.title;
    final tracked = _TrackedAsyncTask(
      task: task,
      title: title ?? '异步规划任务',
      lastCheckedAt: _taskById(task.asyncId)?.lastCheckedAt,
    );
    final index = _tasks.indexWhere(
      (item) => item.task.asyncId == task.asyncId,
    );
    if (index == -1) {
      _tasks.insert(0, tracked);
    } else {
      _tasks[index] = tracked;
    }
  }

  void _selectTask(AsyncTask task, {String? title, DateTime? checkedAt}) {
    final effectiveTitle =
        title ??
        (task.title?.trim().isNotEmpty == true ? task.title!.trim() : null) ??
        _taskById(task.asyncId)?.title ??
        '异步规划任务';
    final tracked = _TrackedAsyncTask(
      task: task,
      title: effectiveTitle,
      lastCheckedAt: checkedAt ?? _taskById(task.asyncId)?.lastCheckedAt,
    );
    final index = _tasks.indexWhere(
      (item) => item.task.asyncId == task.asyncId,
    );
    if (index == -1) {
      _tasks.insert(0, tracked);
    } else {
      _tasks[index] = tracked;
    }
    _task = task;
    _selectedAsyncId = task.asyncId;
    _lastCheckedAt = tracked.lastCheckedAt;
    _replayGenUISurfaces(task);
  }

  void _replayGenUISurfaces(AsyncTask? task) {
    _surfaceController.dispose();
    _surfaceController = genui.SurfaceController(catalogs: [travelCatalog()]);
    if (task == null) {
      _surfaceIds = [];
      return;
    }
    for (final chunk in task.chunks.where((chunk) => chunk.type == 'genui')) {
      for (final message in parseA2uiMessages(chunk.content)) {
        _surfaceController.handleMessage(message);
      }
    }
    _surfaceIds = _surfaceController.activeSurfaceIds.toList();
  }

  void _recordTaskResult(AsyncTask task) {
    if (task.status != 'succeeded' && task.status != 'failed') return;
    final title = _taskById(task.asyncId)?.title ?? '异步规划任务';
    ref
        .read(messageCenterProvider.notifier)
        .recordAsyncTaskResult(task: task, title: title);
  }

  _TrackedAsyncTask? _taskById(String asyncId) {
    for (final item in _tasks) {
      if (item.task.asyncId == asyncId) return item;
    }
    return null;
  }

  void _scrollToResult() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!_scrollController.hasClients) return;
      _scrollController.animateTo(
        _scrollController.position.maxScrollExtent,
        duration: const Duration(milliseconds: 220),
        curve: Curves.easeOut,
      );
    });
  }

  Future<void> _selectDateRange() async {
    final today = DateUtils.dateOnly(DateTime.now());
    final picked = await showDateRangePicker(
      context: context,
      initialDateRange:
          _selectedDateRange ??
          DateTimeRange(start: today, end: today.add(const Duration(days: 3))),
      firstDate: today,
      lastDate: DateTime(today.year + 1, today.month, today.day),
      helpText: '选择旅行日期',
      cancelText: '取消',
      confirmText: '确定',
      saveText: '确定',
    );
    if (picked == null) return;

    final token = _formatDateRangeToken(picked);
    _replaceDatePromptToken(token);
    setState(() {
      _selectedDateRange = picked;
      _datePromptToken = token;
    });
  }

  void _replaceDatePromptToken(String token) {
    final oldToken = _datePromptToken;
    final current = _promptController.text.trim();
    final next = oldToken != null && current.contains(oldToken)
        ? current.replaceFirst(oldToken, token)
        : current.isEmpty
        ? token
        : '$current，$token';
    _promptController.text = next;
    _promptController.selection = TextSelection.collapsed(offset: next.length);
  }

  String _formatDateRangeToken(DateTimeRange range) {
    return '${_formatDate(range.start)} - ${_formatDate(range.end)}';
  }

  String _formatDate(DateTime value) {
    final local = value.toLocal();
    String two(int number) => number.toString().padLeft(2, '0');
    return '${local.year}年${two(local.month)}月${two(local.day)}日';
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final task = _task;
    final colorScheme = Theme.of(context).colorScheme;

    return AdvancedDrawer(
      controller: _drawerController,
      animationCurve: Curves.easeOutCubic,
      animationDuration: const Duration(milliseconds: 260),
      openRatio: 0.82,
      openScale: 0.88,
      initialDrawerScale: 0.92,
      drawerSlideRatio: 0.12,
      drawerCloseSemanticLabel: '关闭任务抽屉',
      backdrop: DecoratedBox(
        decoration: BoxDecoration(
          gradient: LinearGradient(
            begin: Alignment.topLeft,
            end: Alignment.bottomRight,
            colors: [
              colorScheme.primaryContainer,
              colorScheme.surfaceContainerLowest,
            ],
          ),
        ),
      ),
      childDecoration: BoxDecoration(
        borderRadius: BorderRadius.circular(18),
        boxShadow: [
          BoxShadow(
            color: colorScheme.shadow.withValues(alpha: 0.10),
            blurRadius: 22,
            offset: const Offset(-6, 0),
          ),
        ],
      ),
      drawer: _AsyncTaskDrawer(
        tasks: _tasks,
        selectedAsyncId: _selectedAsyncId,
        onNewTask: _newTask,
        onOpen: _openTask,
        onDelete: _deleteTask,
        onOpenProfile: () {
          _drawerController.hideDrawer();
          pushAppRoute<void>(
            context,
            AppRoutes.profile,
            fallbackBuilder: (_) => const UserProfileScreen(),
          );
        },
      ),
      child: Stack(
        fit: StackFit.expand,
        children: [
          Scaffold(
            appBar: AppBar(
              leading: IconButton(
                tooltip: '打开任务抽屉',
                onPressed: _drawerController.showDrawer,
                icon: ValueListenableBuilder<AdvancedDrawerValue>(
                  valueListenable: _drawerController,
                  builder: (context, value, child) {
                    return AnimatedSwitcher(
                      duration: const Duration(milliseconds: 180),
                      child: Icon(
                        value.visible
                            ? Icons.close_rounded
                            : Icons.menu_open_rounded,
                        key: ValueKey(value.visible),
                      ),
                    );
                  },
                ),
              ),
              title: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  const ZTripBrandMark(size: 32),
                  const Gap(10),
                  Text(
                    '简旅异步规划',
                    style: theme.textTheme.titleLarge?.copyWith(
                      fontWeight: FontWeight.w800,
                    ),
                  ),
                ],
              ),
            ),
            body: LayoutBuilder(
              builder: (context, constraints) {
                return Center(
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: 920),
                    child: ListView(
                      key: const Key('async_plan_scroll'),
                      controller: _scrollController,
                      padding: const EdgeInsets.fromLTRB(16, 18, 16, 28),
                      children: [
                        _PlanRequestPanel(
                          controller: _promptController,
                          selectedDateRange: _selectedDateRange,
                          isSubmitting: _isSubmitting,
                          onSubmit: _submitPlan,
                          onSelectDateRange: _selectDateRange,
                        ),
                        if (widget.ticketRequest != null) ...[
                          const Gap(12),
                          _TicketRequestSummary(request: widget.ticketRequest!),
                        ],
                        if (_retryFailure != null) ...[
                          const Gap(12),
                          _RetryNotice(
                            label: _retryFailure == 'submit'
                                ? '下发没有成功'
                                : '查询没有成功',
                            onRetry: _retryFailure == 'submit'
                                ? _submitPlan
                                : () => _queryTask(),
                          ),
                        ],
                        const Gap(16),
                        _TaskSummary(task: task, lastCheckedAt: _lastCheckedAt),
                        const Gap(12),
                        _AsyncPlanningGraphView(task: task),
                        const Gap(12),
                        _ResultPanel(
                          task: task,
                          surfaceController: _surfaceController,
                          surfaceIds: _surfaceIds,
                        ),
                      ],
                    ),
                  ),
                );
              },
            ),
          ),
          ValueListenableBuilder<AdvancedDrawerValue>(
            valueListenable: _drawerController,
            builder: (context, value, child) {
              return IgnorePointer(
                child: AnimatedOpacity(
                  opacity: value.visible ? 1 : 0,
                  duration: const Duration(milliseconds: 180),
                  child: ClipRRect(
                    borderRadius: BorderRadius.circular(18),
                    child: BackdropFilter(
                      filter: ImageFilter.blur(sigmaX: 2.4, sigmaY: 2.4),
                      child: DecoratedBox(
                        decoration: BoxDecoration(
                          color: colorScheme.surface.withValues(alpha: 0.18),
                        ),
                        child: const SizedBox.expand(),
                      ),
                    ),
                  ),
                ),
              );
            },
          ),
        ],
      ),
    );
  }
}

class _TrackedAsyncTask {
  final AsyncTask task;
  final String title;
  final DateTime? lastCheckedAt;

  const _TrackedAsyncTask({
    required this.task,
    required this.title,
    required this.lastCheckedAt,
  });

  factory _TrackedAsyncTask.pending({
    required String asyncId,
    required String title,
  }) {
    return _TrackedAsyncTask(
      task: AsyncTask(
        asyncId: asyncId,
        status: 'pending',
        chunks: const [],
        result: '',
      ),
      title: title,
      lastCheckedAt: null,
    );
  }
}

String _taskTitleFromPrompt(String prompt) {
  final compact = prompt.replaceAll(RegExp(r'\s+'), ' ').trim();
  if (compact.isEmpty) return '异步规划任务';
  return compact.length > 18 ? '${compact.substring(0, 18)}...' : compact;
}

String _initialTaskTitle(String prompt, TicketPlanRequest? ticketRequest) {
  if (ticketRequest != null) {
    return '${ticketRequest.origin} 到 ${ticketRequest.destination} 车票规划';
  }
  return _taskTitleFromPrompt(prompt);
}

class _AsyncTaskDrawer extends StatelessWidget {
  final List<_TrackedAsyncTask> tasks;
  final String? selectedAsyncId;
  final VoidCallback onNewTask;
  final ValueChanged<String> onOpen;
  final ValueChanged<String> onDelete;
  final VoidCallback onOpenProfile;

  const _AsyncTaskDrawer({
    required this.tasks,
    required this.selectedAsyncId,
    required this.onNewTask,
    required this.onOpen,
    required this.onDelete,
    required this.onOpenProfile,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return SafeArea(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 18, 22, 18),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                const ZTripBrandMark(size: 42),
                const Gap(10),
                Expanded(
                  child: Text(
                    '异步规划',
                    style: Theme.of(context).textTheme.titleLarge?.copyWith(
                      color: colorScheme.onPrimaryContainer,
                      fontWeight: FontWeight.w900,
                    ),
                  ),
                ),
              ],
            ),
            const Gap(8),
            Text(
              '正在运行和已完成的任务都在这里。',
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                color: colorScheme.onSurfaceVariant,
              ),
            ),
            const Gap(18),
            SizedBox(
              width: double.infinity,
              child: FilledButton.icon(
                key: const Key('async_drawer_new_task'),
                onPressed: onNewTask,
                icon: const Icon(Icons.add_rounded),
                label: const Text('新建规划'),
              ),
            ),
            const Gap(20),
            Row(
              children: [
                Expanded(
                  child: Text(
                    '任务状态',
                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                      color: colorScheme.onSurface,
                      fontWeight: FontWeight.w800,
                    ),
                  ),
                ),
                Text(
                  '${tasks.length} 个',
                  style: Theme.of(context).textTheme.labelLarge?.copyWith(
                    color: colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
            const Gap(8),
            Expanded(
              child: tasks.isEmpty
                  ? const _EmptyAsyncTasks()
                  : ListView(
                      physics: const AlwaysScrollableScrollPhysics(),
                      children: [
                        for (final tracked in tasks)
                          _AsyncTaskTile(
                            tracked: tracked,
                            selected: tracked.task.asyncId == selectedAsyncId,
                            onOpen: onOpen,
                            onDelete: onDelete,
                          ),
                      ],
                    ),
            ),
            const Divider(height: 28),
            _DrawerAccountEntry(onOpenProfile: onOpenProfile),
          ],
        ),
      ),
    );
  }
}

class _DrawerAccountEntry extends StatelessWidget {
  final VoidCallback onOpenProfile;

  const _DrawerAccountEntry({required this.onOpenProfile});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return InkWell(
      key: const Key('async_drawer_profile_entry'),
      borderRadius: BorderRadius.circular(8),
      onTap: onOpenProfile,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 10),
        child: Row(
          children: [
            CircleAvatar(
              backgroundColor: colorScheme.primaryContainer,
              foregroundColor: colorScheme.onPrimaryContainer,
              child: const Text('简'),
            ),
            const Gap(10),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    '账户与设置',
                    style: Theme.of(context).textTheme.titleSmall?.copyWith(
                      fontWeight: FontWeight.w800,
                    ),
                  ),
                  Text(
                    '简旅个人账户',
                    style: Theme.of(context).textTheme.bodySmall?.copyWith(
                      color: colorScheme.onSurfaceVariant,
                    ),
                  ),
                ],
              ),
            ),
            Icon(Icons.chevron_right_rounded, color: colorScheme.outline),
          ],
        ),
      ),
    );
  }
}

class _AsyncTaskTile extends StatelessWidget {
  final _TrackedAsyncTask tracked;
  final bool selected;
  final ValueChanged<String> onOpen;
  final ValueChanged<String> onDelete;

  const _AsyncTaskTile({
    required this.tracked,
    required this.selected,
    required this.onOpen,
    required this.onDelete,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final task = tracked.task;
    final updatedAt =
        formatDisplayDateTime(tracked.lastCheckedAt ?? task.updatedAt) ??
        '尚未查询';
    final borderColor = selected
        ? colorScheme.primary
        : colorScheme.outlineVariant;

    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Dismissible(
        key: Key('async_task_${task.asyncId}'),
        direction: DismissDirection.endToStart,
        background: DecoratedBox(
          decoration: BoxDecoration(
            color: colorScheme.error,
            borderRadius: BorderRadius.circular(8),
          ),
          child: const Align(
            alignment: Alignment.centerRight,
            child: Padding(
              padding: EdgeInsets.only(right: 16),
              child: Icon(Icons.delete_rounded, color: Colors.white),
            ),
          ),
        ),
        onDismissed: (_) => onDelete(task.asyncId),
        child: Card(
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(8),
            side: BorderSide(color: borderColor),
          ),
          child: ListTile(
            leading: CircleAvatar(
              backgroundColor: colorScheme.secondaryContainer,
              foregroundColor: colorScheme.onSecondaryContainer,
              child: const Icon(Icons.route_rounded),
            ),
            title: Text(
              tracked.title,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: const TextStyle(fontWeight: FontWeight.w700),
            ),
            subtitle: Text(updatedAt),
            trailing: _StatusChip(status: task.status),
            onTap: () => onOpen(task.asyncId),
          ),
        ),
      ),
    );
  }
}

class _EmptyAsyncTasks extends StatelessWidget {
  const _EmptyAsyncTasks();

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return ListView(
      physics: const AlwaysScrollableScrollPhysics(),
      children: [
        Card(
          child: Padding(
            padding: const EdgeInsets.all(18),
            child: Column(
              children: [
                Icon(
                  Icons.travel_explore_rounded,
                  size: 44,
                  color: colorScheme.primary,
                ),
                const Gap(10),
                Text(
                  '还没有任务',
                  style: Theme.of(context).textTheme.titleMedium?.copyWith(
                    fontWeight: FontWeight.w800,
                  ),
                ),
                const Gap(6),
                Text(
                  '下发一个异步规划后，可以在这里切换查看状态。',
                  textAlign: TextAlign.center,
                  style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                    color: colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }
}

class _PlanRequestPanel extends StatelessWidget {
  final TextEditingController controller;
  final DateTimeRange? selectedDateRange;
  final bool isSubmitting;
  final VoidCallback onSubmit;
  final VoidCallback onSelectDateRange;

  const _PlanRequestPanel({
    required this.controller,
    required this.selectedDateRange,
    required this.isSubmitting,
    required this.onSubmit,
    required this.onSelectDateRange,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            Expanded(
              child: Text(
                '你想去哪里？',
                style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                  fontWeight: FontWeight.w900,
                ),
              ),
            ),
            FilledButton(
              style: FilledButton.styleFrom(
                backgroundColor: Colors.black,
                foregroundColor: Colors.white,
                shape: const StadiumBorder(),
                padding: const EdgeInsets.symmetric(
                  horizontal: 18,
                  vertical: 12,
                ),
              ),
              onPressed: isSubmitting ? null : onSubmit,
              child: const Text('创建空计划'),
            ),
          ],
        ),
        const Gap(14),
        DecoratedBox(
          decoration: BoxDecoration(
            color: colorScheme.surfaceContainerLowest,
            borderRadius: BorderRadius.circular(28),
            boxShadow: [
              BoxShadow(
                color: colorScheme.shadow.withValues(alpha: 0.06),
                blurRadius: 20,
                offset: const Offset(0, 8),
              ),
            ],
          ),
          child: Padding(
            padding: const EdgeInsets.fromLTRB(18, 14, 18, 16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: [
                    _PromptToken(
                      label: '大连市',
                      onTap: () => _appendPromptToken(controller, '大连市'),
                    ),
                  ],
                ),
                const Gap(10),
                TextField(
                  key: const Key('async_prompt_input'),
                  controller: controller,
                  minLines: 2,
                  maxLines: 5,
                  decoration: const InputDecoration(
                    hintText: '输入目的地或告诉我你的想法',
                    prefixIcon: Icon(Icons.auto_awesome_rounded),
                    border: InputBorder.none,
                    enabledBorder: InputBorder.none,
                    focusedBorder: InputBorder.none,
                  ),
                  textInputAction: TextInputAction.newline,
                ),
              ],
            ),
          ),
        ),
        const Gap(26),
        Text(
          '你想去多久？',
          style: Theme.of(
            context,
          ).textTheme.headlineSmall?.copyWith(fontWeight: FontWeight.w900),
        ),
        const Gap(12),
        _DateRangeSelector(
          selectedDateRange: selectedDateRange,
          onTap: onSelectDateRange,
        ),
        const Gap(26),
        Text(
          '旅行偏好',
          style: Theme.of(
            context,
          ).textTheme.headlineSmall?.copyWith(fontWeight: FontWeight.w900),
        ),
        const Gap(12),
        _PreferenceChips(controller: controller),
        const Gap(28),
        SizedBox(
          width: double.infinity,
          child: FilledButton.icon(
            key: const Key('async_submit_button'),
            style: FilledButton.styleFrom(
              backgroundColor: Colors.black,
              foregroundColor: Colors.white,
              minimumSize: const Size.fromHeight(56),
              shape: const StadiumBorder(),
            ),
            onPressed: isSubmitting ? null : onSubmit,
            icon: isSubmitting
                ? const SizedBox(
                    width: 18,
                    height: 18,
                    child: CircularProgressIndicator(
                      strokeWidth: 2,
                      color: Colors.white,
                    ),
                  )
                : const Icon(Icons.route_rounded),
            label: const Text('智能规划'),
          ),
        ),
      ],
    );
  }
}

class _PromptToken extends StatelessWidget {
  final String label;
  final VoidCallback onTap;

  const _PromptToken({required this.label, required this.onTap});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return ActionChip(
      onPressed: onTap,
      avatar: Icon(Icons.close_rounded, size: 18, color: colorScheme.outline),
      label: Text(label),
      shape: const StadiumBorder(),
      side: BorderSide.none,
      backgroundColor: colorScheme.surfaceContainerLow,
    );
  }
}

class _DateRangeSelector extends StatelessWidget {
  final DateTimeRange? selectedDateRange;
  final VoidCallback onTap;

  const _DateRangeSelector({
    required this.selectedDateRange,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final label = selectedDateRange == null
        ? '选择旅行日期'
        : _formatDateRange(selectedDateRange!);
    return Material(
      color: colorScheme.surfaceContainerLowest,
      borderRadius: BorderRadius.circular(28),
      child: InkWell(
        key: const Key('async_date_range_selector'),
        borderRadius: BorderRadius.circular(28),
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 16),
          child: Row(
            children: [
              const Icon(Icons.calendar_month_rounded),
              const Gap(14),
              Expanded(
                child: Text(
                  label,
                  style: Theme.of(context).textTheme.titleMedium?.copyWith(
                    fontWeight: FontWeight.w800,
                  ),
                ),
              ),
              Icon(Icons.chevron_right_rounded, color: colorScheme.outline),
            ],
          ),
        ),
      ),
    );
  }

  String _formatDateRange(DateTimeRange range) {
    return '${_formatDate(range.start)} - ${_formatDate(range.end)}';
  }

  String _formatDate(DateTime value) {
    final local = value.toLocal();
    String two(int number) => number.toString().padLeft(2, '0');
    return '${local.year}年${two(local.month)}月${two(local.day)}日';
  }
}

class _PreferenceChips extends StatelessWidget {
  final TextEditingController controller;

  const _PreferenceChips({required this.controller});

  @override
  Widget build(BuildContext context) {
    const preferences = [
      ('经典必玩', Icons.place_rounded),
      ('吃吃喝喝', Icons.restaurant_rounded),
      ('小众探索', Icons.explore_rounded),
      ('拍照出片', Icons.photo_camera_rounded),
      ('逛街购物', Icons.shopping_bag_rounded),
      ('citywalk', Icons.directions_walk_rounded),
      ('自然风光', Icons.landscape_rounded),
      ('文艺展览', Icons.palette_rounded),
      ('历史古建', Icons.account_balance_rounded),
    ];
    return LayoutBuilder(
      builder: (context, constraints) {
        final chipWidth = constraints.maxWidth >= 620
            ? (constraints.maxWidth - 24) / 3
            : (constraints.maxWidth - 12) / 2;
        return Wrap(
          spacing: 12,
          runSpacing: 12,
          children: [
            for (final item in preferences)
              SizedBox(
                width: chipWidth,
                child: OutlinedButton.icon(
                  onPressed: () => _appendPromptToken(controller, item.$1),
                  icon: Icon(item.$2, size: 18),
                  label: Text(
                    item.$1,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                  style: OutlinedButton.styleFrom(
                    foregroundColor: Theme.of(context).colorScheme.onSurface,
                    backgroundColor: Theme.of(
                      context,
                    ).colorScheme.surfaceContainerLowest,
                    side: BorderSide(
                      color: Theme.of(context).colorScheme.outlineVariant,
                    ),
                    shape: const StadiumBorder(),
                    padding: const EdgeInsets.symmetric(vertical: 14),
                  ),
                ),
              ),
          ],
        );
      },
    );
  }
}

void _appendPromptToken(TextEditingController controller, String token) {
  final current = controller.text.trim();
  if (current.contains(token)) return;
  final next = current.isEmpty ? token : '$current，$token';
  controller.text = next;
  controller.selection = TextSelection.collapsed(offset: next.length);
}

class _TaskSummary extends StatelessWidget {
  final AsyncTask? task;
  final DateTime? lastCheckedAt;

  const _TaskSummary({required this.task, required this.lastCheckedAt});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final task = this.task;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: colorScheme.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: colorScheme.outlineVariant),
      ),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    '任务状态',
                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                      fontWeight: FontWeight.w800,
                    ),
                  ),
                ),
                _StatusChip(status: task?.status ?? 'idle'),
              ],
            ),
            const Gap(12),
            _MetaLine(
              icon: Icons.schedule_rounded,
              label: '最近查询',
              value: formatDisplayDateTime(lastCheckedAt) ?? '尚未查询',
            ),
            if (task?.error != null)
              _MetaLine(
                icon: Icons.error_outline_rounded,
                label: '错误',
                value: _taskErrorMessage(task!.error!),
              ),
          ],
        ),
      ),
    );
  }
}

class _RetryNotice extends StatelessWidget {
  final String label;
  final VoidCallback onRetry;

  const _RetryNotice({required this.label, required this.onRetry});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: colorScheme.errorContainer,
        borderRadius: BorderRadius.circular(8),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 12),
        child: Row(
          children: [
            Icon(
              Icons.error_outline_rounded,
              color: colorScheme.onErrorContainer,
            ),
            const Gap(10),
            Expanded(
              child: Text(
                label,
                style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                  color: colorScheme.onErrorContainer,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ),
            TextButton.icon(
              onPressed: onRetry,
              icon: const Icon(Icons.refresh_rounded),
              label: const Text('重试'),
            ),
          ],
        ),
      ),
    );
  }
}

class _TicketRequestSummary extends StatelessWidget {
  final TicketPlanRequest request;

  const _TicketRequestSummary({required this.request});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final items = <(IconData, String, String)>[
      (Icons.trip_origin_rounded, '出发地', request.origin),
      (Icons.flag_rounded, '到达地', request.destination),
      (Icons.calendar_month_rounded, '日期', request.displayDate),
      (Icons.tune_rounded, '偏好', request.preference),
      (
        Icons.alt_route_rounded,
        '中转',
        request.acceptTransfer ? '接受合理中转或拆票' : '优先直达',
      ),
      if (request.budget.isNotEmpty)
        (Icons.payments_rounded, '预算', request.budget),
      if (request.seat.isNotEmpty)
        (Icons.event_seat_rounded, '座席', request.seat),
      if (request.latestArrival.isNotEmpty)
        (Icons.schedule_rounded, '最晚到达', request.latestArrival),
    ];

    return DecoratedBox(
      decoration: BoxDecoration(
        color: colorScheme.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: colorScheme.outlineVariant),
      ),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(Icons.fact_check_rounded, color: colorScheme.primary),
                const Gap(8),
                Expanded(
                  child: Text(
                    '本次查询条件',
                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                      fontWeight: FontWeight.w800,
                    ),
                  ),
                ),
              ],
            ),
            const Gap(12),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                for (final item in items)
                  _TicketRequestChip(
                    icon: item.$1,
                    label: item.$2,
                    value: item.$3,
                  ),
              ],
            ),
            if (request.notes.isNotEmpty) ...[
              const Gap(10),
              _MetaLine(
                icon: Icons.notes_rounded,
                label: '备注',
                value: request.notes,
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _TicketRequestChip extends StatelessWidget {
  final IconData icon;
  final String label;
  final String value;

  const _TicketRequestChip({
    required this.icon,
    required this.label,
    required this.value,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: colorScheme.surfaceContainerLow,
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: colorScheme.outlineVariant),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(icon, size: 16, color: colorScheme.primary),
            const Gap(5),
            Text(
              '$label：',
              style: Theme.of(context).textTheme.labelMedium?.copyWith(
                color: colorScheme.onSurfaceVariant,
                fontWeight: FontWeight.w700,
              ),
            ),
            ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 220),
              child: Text(
                value,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(
                  context,
                ).textTheme.labelMedium?.copyWith(fontWeight: FontWeight.w800),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

String _taskErrorMessage(AsyncTaskError error) {
  return AppError.from(
    ApiEnvelopeException(
      errcode: error.errcode,
      errmsg: error.errmsg,
      data: null,
    ),
    area: 'ASYNC-TASK',
    fallbackTitle: '任务失败',
    fallbackMessage: '任务执行失败，请稍后重试。',
  ).userMessage;
}

class _StatusChip extends StatelessWidget {
  final String status;

  const _StatusChip({required this.status});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final label = switch (status) {
      'pending' => '等待中',
      'running' => '运行中',
      'succeeded' => '已完成',
      'failed' => '失败',
      _ => '未开始',
    };
    final color = switch (status) {
      'succeeded' => colorScheme.primaryContainer,
      'failed' => colorScheme.errorContainer,
      'pending' || 'running' => colorScheme.secondaryContainer,
      _ => colorScheme.surfaceContainerHighest,
    };
    final foreground = switch (status) {
      'succeeded' => colorScheme.onPrimaryContainer,
      'failed' => colorScheme.onErrorContainer,
      'pending' || 'running' => colorScheme.onSecondaryContainer,
      _ => colorScheme.onSurfaceVariant,
    };
    return DecoratedBox(
      decoration: BoxDecoration(
        color: color,
        borderRadius: BorderRadius.circular(999),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
        child: Text(
          label,
          style: Theme.of(context).textTheme.labelMedium?.copyWith(
            color: foreground,
            fontWeight: FontWeight.w800,
          ),
        ),
      ),
    );
  }
}

class _MetaLine extends StatelessWidget {
  final IconData icon;
  final String label;
  final String value;

  const _MetaLine({
    required this.icon,
    required this.label,
    required this.value,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(icon, size: 18, color: colorScheme.primary),
          const Gap(8),
          SizedBox(
            width: 76,
            child: Text(
              label,
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                color: colorScheme.onSurfaceVariant,
              ),
            ),
          ),
          Expanded(
            child: SelectableText(
              value,
              style: Theme.of(context).textTheme.bodyMedium,
            ),
          ),
        ],
      ),
    );
  }
}

class _AsyncPlanningGraphView extends StatelessWidget {
  final AsyncTask? task;

  const _AsyncPlanningGraphView({required this.task});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final graph = task == null
        ? null
        : task!.graph.isEmpty
        ? AsyncTaskGraph.fallback(
            status: task!.status,
            chunks: task!.chunks,
            result: task!.result,
            updatedAt: task!.updatedAt,
          )
        : task!.graph;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: colorScheme.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: colorScheme.outlineVariant),
      ),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: AnimatedSwitcher(
          duration: const Duration(milliseconds: 260),
          child: graph == null || graph.isEmpty
              ? _EmptyGraphState(key: ValueKey(task?.asyncId ?? 'empty'))
              : Column(
                  key: ValueKey('${task?.asyncId}_${graph.updatedAt}'),
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Expanded(
                          child: Text(
                            'Agent 节点图',
                            style: Theme.of(context).textTheme.titleMedium
                                ?.copyWith(fontWeight: FontWeight.w800),
                          ),
                        ),
                        _StatusChip(status: task?.status ?? 'idle'),
                      ],
                    ),
                    const Gap(12),
                    _GraphSection(
                      title: '规划过程',
                      nodes: graph.phaseNodes,
                      emptyText: '等待 Agent 开始规划',
                    ),
                    const Gap(14),
                    _GraphSection(
                      title: '路线结果',
                      nodes: graph.routeNodes,
                      emptyText: '路线节点会在结果生成后出现',
                    ),
                  ],
                ),
        ),
      ),
    );
  }
}

class _EmptyGraphState extends StatelessWidget {
  const _EmptyGraphState({super.key});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          'Agent 节点图',
          style: Theme.of(
            context,
          ).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.w800),
        ),
        const Gap(10),
        Row(
          children: [
            Icon(Icons.account_tree_rounded, color: colorScheme.primary),
            const Gap(8),
            Expanded(
              child: Text(
                '下发规划后，这里会按节点展示 Agent 的执行过程。',
                style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                  color: colorScheme.onSurfaceVariant,
                ),
              ),
            ),
          ],
        ),
      ],
    );
  }
}

class _GraphSection extends StatelessWidget {
  final String title;
  final List<AsyncGraphNode> nodes;
  final String emptyText;

  const _GraphSection({
    required this.title,
    required this.nodes,
    required this.emptyText,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          title,
          style: Theme.of(context).textTheme.titleSmall?.copyWith(
            color: colorScheme.onSurfaceVariant,
            fontWeight: FontWeight.w800,
          ),
        ),
        const Gap(8),
        if (nodes.isEmpty)
          Text(
            emptyText,
            style: Theme.of(context).textTheme.bodyMedium?.copyWith(
              color: colorScheme.onSurfaceVariant,
            ),
          )
        else
          for (var i = 0; i < nodes.length; i++)
            _GraphNodeTile(
              node: nodes[i],
              isFirst: i == 0,
              isLast: i == nodes.length - 1,
            ),
      ],
    );
  }
}

class _GraphNodeTile extends StatelessWidget {
  final AsyncGraphNode node;
  final bool isFirst;
  final bool isLast;

  const _GraphNodeTile({
    required this.node,
    required this.isFirst,
    required this.isLast,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final nodeColor = _nodeColor(colorScheme, node.status);
    return Padding(
      padding: EdgeInsets.only(bottom: isLast ? 0 : 10),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 34,
            child: Column(
              children: [
                if (!isFirst)
                  Container(
                    width: 2,
                    height: 8,
                    color: colorScheme.outlineVariant,
                  ),
                _StatusDot(status: node.status, color: nodeColor),
                if (!isLast)
                  Container(
                    width: 2,
                    height: 42,
                    color: colorScheme.outlineVariant,
                  ),
              ],
            ),
          ),
          const Gap(8),
          Expanded(
            child: AnimatedContainer(
              duration: const Duration(milliseconds: 220),
              curve: Curves.easeOut,
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
              decoration: BoxDecoration(
                color: node.status == 'running'
                    ? colorScheme.primaryContainer.withValues(alpha: 0.36)
                    : colorScheme.surfaceContainerLow,
                borderRadius: BorderRadius.circular(8),
                border: Border.all(
                  color: node.status == 'running'
                      ? colorScheme.primary
                      : colorScheme.outlineVariant,
                ),
              ),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Icon(_nodeIcon(node.icon), size: 20, color: nodeColor),
                  const Gap(10),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        AppMarkdown(
                          node.label,
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                          style: Theme.of(context).textTheme.titleSmall
                              ?.copyWith(fontWeight: FontWeight.w800),
                        ),
                        if (node.subtitle.trim().isNotEmpty) ...[
                          const Gap(3),
                          AppMarkdown(
                            node.subtitle,
                            maxLines: 2,
                            overflow: TextOverflow.ellipsis,
                            style: Theme.of(context).textTheme.bodySmall
                                ?.copyWith(
                                  color: colorScheme.onSurfaceVariant,
                                  height: 1.35,
                                ),
                          ),
                        ],
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _StatusDot extends StatelessWidget {
  final String status;
  final Color color;

  const _StatusDot({required this.status, required this.color});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return TweenAnimationBuilder<double>(
      tween: Tween(begin: 0, end: status == 'running' ? 1 : 0),
      duration: const Duration(milliseconds: 520),
      builder: (context, value, child) {
        final pulse = status == 'running' ? 4.0 + (value * 4) : 0.0;
        return Container(
          width: 26,
          height: 26,
          decoration: BoxDecoration(
            shape: BoxShape.circle,
            color: status == 'pending'
                ? colorScheme.surfaceContainerLowest
                : color,
            border: Border.all(color: color, width: 2),
            boxShadow: pulse == 0
                ? null
                : [
                    BoxShadow(
                      color: color.withValues(alpha: 0.22),
                      blurRadius: pulse,
                      spreadRadius: pulse / 2,
                    ),
                  ],
          ),
          child: Icon(
            status == 'succeeded'
                ? Icons.check_rounded
                : status == 'failed'
                ? Icons.close_rounded
                : status == 'running'
                ? Icons.more_horiz_rounded
                : Icons.circle_outlined,
            size: 15,
            color: status == 'pending'
                ? colorScheme.outline
                : colorScheme.onPrimary,
          ),
        );
      },
    );
  }
}

Color _nodeColor(ColorScheme colorScheme, String status) {
  return switch (status) {
    'succeeded' => colorScheme.primary,
    'running' => colorScheme.primary,
    'failed' => colorScheme.error,
    _ => colorScheme.outline,
  };
}

IconData _nodeIcon(String icon) {
  return switch (icon) {
    'search' => Icons.manage_search_rounded,
    'build' => Icons.build_circle_rounded,
    'route' => Icons.alt_route_rounded,
    'check' => Icons.fact_check_rounded,
    'flag' => Icons.flag_rounded,
    'calendar' => Icons.calendar_month_rounded,
    'place' => Icons.place_rounded,
    _ => Icons.account_tree_rounded,
  };
}

class _ResultPanel extends StatelessWidget {
  final AsyncTask? task;
  final genui.SurfaceController surfaceController;
  final List<String> surfaceIds;

  const _ResultPanel({
    required this.task,
    required this.surfaceController,
    required this.surfaceIds,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final task = this.task;
    final ticketChoices = task?.ticketChoices;
    final presentation = task == null
        ? null
        : AsyncPlanPresentation.fromTask(task);
    final hasTicketChoices =
        ticketChoices != null && ticketChoices.choices.isNotEmpty;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: colorScheme.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: colorScheme.outlineVariant),
      ),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              '结果',
              style: Theme.of(
                context,
              ).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.w800),
            ),
            const Gap(10),
            if (task == null)
              Text(
                '暂无结果',
                style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                  color: colorScheme.onSurfaceVariant,
                ),
              )
            else
              PlanHtmlWebView(
                key: ValueKey(
                  'plan_html_${task.asyncId}_${task.updatedAt?.toIso8601String() ?? task.result.length}_${hasTicketChoices ? 'ticket' : 'plan'}',
                ),
                presentation: hasTicketChoices ? null : presentation,
                ticketChoices: hasTicketChoices ? ticketChoices : null,
              ),
            if (surfaceIds.isNotEmpty) ...[
              const Gap(12),
              Text(
                '补充组件',
                style: Theme.of(context).textTheme.titleSmall?.copyWith(
                  color: colorScheme.onSurfaceVariant,
                  fontWeight: FontWeight.w800,
                ),
              ),
              const Gap(8),
              for (final surfaceId in surfaceIds) ...[
                genui.Surface(
                  surfaceContext: surfaceController.contextFor(surfaceId),
                ),
                const Gap(10),
              ],
            ],
          ],
        ),
      ),
    );
  }
}
