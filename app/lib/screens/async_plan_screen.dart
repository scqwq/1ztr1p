import 'dart:async';

import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/models/ticket_plan_request.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/router/navigation.dart';
import 'package:f_1ztrip/screens/async_plan_result_screen.dart';
import 'package:f_1ztrip/screens/destination_search_screen.dart';
import 'package:f_1ztrip/widgets/app_toast.dart';
import 'package:f_1ztrip/widgets/jian_design.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:gap/gap.dart';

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
  final _notesController = TextEditingController();
  final _destinationController = TextEditingController();
  final _departureController = TextEditingController();
  DateTimeRange? _dateRange;
  bool _isSubmitting = false;
  String _budget = '¥2500-3500';
  String _travelType = '亲子';
  String _pace = '轻松休闲';
  final Set<String> _interests = {'美食'};

  static const _travelTypes = ['亲子', '情侣', '独自旅行', '朋友结伴', '家庭出游'];
  static const _interestsOptions = ['美食', '自然', '文化', '历史', '购物', '摄影'];
  static const _paceOptions = ['轻松休闲', '经典打卡', '深度体验', '户外探险'];
  static const _budgetOptions = ['¥1000-2000', '¥2500-3500', '¥4000-6000', '¥6000+'];

  @override
  void initState() {
    super.initState();
    _hydrateInitialState();
    if (widget.autoSubmit && widget.initialPrompt?.trim().isNotEmpty == true) {
      WidgetsBinding.instance.addPostFrameCallback((_) => _submitPlan());
    }
  }

  void _hydrateInitialState() {
    final request = widget.ticketRequest;
    if (request != null) {
      _destinationController.text = request.destination;
      _departureController.text = request.origin;
      _budget = request.budget.isNotEmpty ? request.budget : _budget;
      _notesController.text = request.notes.isNotEmpty
          ? request.notes
          : '${request.objective}；${request.preference}';
      return;
    }
    if (widget.initialPrompt?.trim().isNotEmpty == true) {
      _notesController.text = widget.initialPrompt!.trim();
    }
  }

  @override
  void dispose() {
    _notesController.dispose();
    _destinationController.dispose();
    _departureController.dispose();
    super.dispose();
  }

  Future<void> _pickDestination(TextEditingController controller, String title) async {
    final result = await Navigator.of(context).push<String>(
      MaterialPageRoute(
        builder: (_) => DestinationSearchScreen(
          selectionMode: true,
          title: title,
        ),
      ),
    );
    if (!mounted || result == null || result.trim().isEmpty) return;
    controller.text = result.trim();
    setState(() {});
  }

  Future<void> _selectDateRange() async {
    final today = DateUtils.dateOnly(DateTime.now());
    final picked = await showDateRangePicker(
      context: context,
      firstDate: today,
      lastDate: DateTime(today.year + 1, today.month, today.day),
      initialDateRange:
          _dateRange ??
          DateTimeRange(start: today, end: today.add(const Duration(days: 3))),
      helpText: '选择旅行日期',
      cancelText: '取消',
      confirmText: '确定',
      saveText: '确定',
    );
    if (picked == null) return;
    setState(() => _dateRange = picked);
  }

  String get _dateLabel {
    final range = _dateRange;
    if (range == null) return '请选择出行日期';
    String two(int number) => number.toString().padLeft(2, '0');
    return '${range.start.year}年${two(range.start.month)}月${two(range.start.day)}日 - '
        '${range.end.year}年${two(range.end.month)}月${two(range.end.day)}日';
  }

  String _buildPrompt() {
    final request = widget.ticketRequest;
    if (request != null) {
      return buildTicketPlanPrompt(request);
    }
    final destination = _destinationController.text.trim().isEmpty
        ? '杭州'
        : _destinationController.text.trim();
    final departure = _departureController.text.trim().isEmpty
        ? '上海'
        : _departureController.text.trim();
    final notes = _notesController.text.trim();
    final dateLine = _dateRange == null ? '日期待定' : _dateLabel;
    final interests = _interests.join('、');
    return '''
请为我创建一份旅行行程：
- 目的地：$destination
- 出发城市：$departure
- 出行日期：$dateLine
- 预算（人均）：$_budget
- 出行类型：$_travelType
- 兴趣偏好：$interests
- 节奏偏好：$_pace
${notes.isEmpty ? '' : '- 补充需求：$notes'}

请输出结构化的按天路线、景点建议、交通提醒和注意事项。
'''.trim();
  }

  Future<void> _submitPlan() async {
    if (_isSubmitting) return;
    setState(() => _isSubmitting = true);
    try {
      final prompt = _buildPrompt();
      final task = await ref.read(apiServiceProvider).createAsyncPlan(prompt);
      if (!mounted) return;
      await pushAppRoute<void>(
        context,
        AppRoutes.asyncPlanResult,
        extra: AsyncPlanResultRouteExtra(
          asyncId: task.asyncId,
          title: _destinationController.text.trim().isNotEmpty
              ? '${_destinationController.text.trim()} 行程'
              : widget.initialTitle ?? 'AI 行程',
        ),
        fallbackBuilder: (_) => AsyncPlanResultScreen(
          asyncId: task.asyncId,
          title: _destinationController.text.trim().isNotEmpty
              ? '${_destinationController.text.trim()} 行程'
              : widget.initialTitle ?? 'AI 行程',
        ),
      );
    } catch (e, stackTrace) {
      if (!mounted) return;
      final error = AppError.from(
        e,
        area: 'ASYNC-PLAN-SUBMIT',
        stackTrace: stackTrace,
        fallbackTitle: '规划提交失败',
        fallbackMessage: '暂时无法创建新的 AI 行程，请稍后再试。',
      );
      logAppError(error);
      showErrorToast(context, error);
    } finally {
      if (mounted) setState(() => _isSubmitting = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final initialAsyncId = widget.initialAsyncId?.trim();
    if (initialAsyncId != null && initialAsyncId.isNotEmpty) {
      return AsyncPlanResultScreen(
        asyncId: initialAsyncId,
        title: widget.initialTitle,
      );
    }
    return Scaffold(
      backgroundColor: JianPalette.canvas,
      body: JianGradientShell(
        height: 250,
        child: SafeArea(
          child: ListView(
            key: const Key('async_plan_scroll'),
            padding: const EdgeInsets.fromLTRB(18, 18, 18, 128),
            children: [
              Row(
                children: [
                  IconButton(
                    onPressed: () => Navigator.of(context).maybePop(),
                    icon: const Icon(
                      Icons.arrow_back_ios_new_rounded,
                      color: Colors.white,
                    ),
                  ),
                  Expanded(
                    child: Text(
                      'AI 创建行程',
                      textAlign: TextAlign.center,
                      style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                        color: Colors.white,
                        fontWeight: FontWeight.w900,
                      ),
                    ),
                  ),
                  const SizedBox(width: 48),
                ],
              ),
              const Gap(18),
              JianSectionCard(
                color: Colors.white.withValues(alpha: 0.84),
                child: Row(
                  children: [
                    Container(
                      width: 88,
                      height: 88,
                      decoration: BoxDecoration(
                        color: JianPalette.canvas,
                        borderRadius: BorderRadius.circular(22),
                      ),
                      child: const Icon(
                        Icons.smart_toy_outlined,
                        size: 52,
                        color: JianPalette.sky,
                      ),
                    ),
                    const Gap(14),
                    const Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            '你好，我是简旅 AI 助理',
                            style: TextStyle(
                              color: JianPalette.ink,
                              fontSize: 28,
                              fontWeight: FontWeight.w900,
                            ),
                          ),
                          Gap(10),
                          Text(
                            '告诉我你的旅行偏好，我会为你量身定制独一无二的行程方案。',
                            style: TextStyle(
                              color: JianPalette.muted,
                              height: 1.5,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
              const Gap(18),
              JianSectionCard(
                child: Column(
                  children: [
                    _FormRow(
                      icon: Icons.location_on_outlined,
                      label: '目的地',
                      value: _destinationController.text.trim().isEmpty
                          ? '请输入或选择目的地'
                          : _destinationController.text.trim(),
                      onTap: () => _pickDestination(_destinationController, '搜索目的地'),
                    ),
                    const Divider(color: JianPalette.line),
                    _FormRow(
                      keyName: 'async_date_range_selector',
                      icon: Icons.calendar_month_rounded,
                      label: '出行日期',
                      value: _dateLabel,
                      onTap: _selectDateRange,
                    ),
                    const Divider(color: JianPalette.line),
                    _FormRow(
                      icon: Icons.near_me_outlined,
                      label: '出发城市',
                      value: _departureController.text.trim().isEmpty
                          ? '请选择出发城市'
                          : _departureController.text.trim(),
                      onTap: () => _pickDestination(_departureController, '搜索出发城市'),
                    ),
                    const Divider(color: JianPalette.line),
                    _SelectRow(
                      icon: Icons.account_balance_wallet_outlined,
                      label: '预算（人均）',
                      value: _budget,
                      options: _budgetOptions,
                      onSelected: (value) => setState(() => _budget = value),
                    ),
                  ],
                ),
              ),
              const Gap(18),
              _ChipSection(
                icon: Icons.people_outline_rounded,
                title: '出行类型',
                options: _travelTypes,
                selected: {_travelType},
                singleSelect: true,
                onToggle: (value) => setState(() => _travelType = value),
              ),
              const Gap(18),
              _ChipSection(
                icon: Icons.favorite_border_rounded,
                title: '兴趣偏好（可多选）',
                options: _interestsOptions,
                selected: _interests,
                onToggle: (value) => setState(() {
                  if (_interests.contains(value)) {
                    _interests.remove(value);
                  } else {
                    _interests.add(value);
                  }
                }),
              ),
              const Gap(18),
              _ChipSection(
                icon: Icons.timelapse_rounded,
                title: '节奏偏好',
                options: _paceOptions,
                selected: {_pace},
                singleSelect: true,
                onToggle: (value) => setState(() => _pace = value),
              ),
              const Gap(18),
              JianSectionCard(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        const Icon(Icons.edit_note_rounded, color: JianPalette.sky),
                        const Gap(10),
                        Text(
                          '告诉我更多需求（选填）',
                          style: Theme.of(context).textTheme.titleLarge?.copyWith(
                            color: JianPalette.ink,
                            fontWeight: FontWeight.w800,
                          ),
                        ),
                      ],
                    ),
                    const Gap(14),
                    TextField(
                      key: const Key('async_prompt_input'),
                      controller: _notesController,
                      maxLines: 5,
                      maxLength: 200,
                      decoration: const InputDecoration(
                        hintText: '例如：想带孩子、有老人同行、喜欢海边度假，想体验当地特色美食...',
                        filled: true,
                        fillColor: Color(0xfff5f8fc),
                      ),
                    ),
                  ],
                ),
              ),
              const Gap(18),
              JianSectionCard(
                color: const Color(0xfff5faff),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Text(
                          '行程预览',
                          style: Theme.of(context).textTheme.titleLarge?.copyWith(
                            color: JianPalette.ink,
                            fontWeight: FontWeight.w900,
                          ),
                        ),
                        const Gap(8),
                        Text(
                          '（AI 生成后展示）',
                          style: Theme.of(context).textTheme.titleSmall?.copyWith(
                            color: JianPalette.muted,
                          ),
                        ),
                      ],
                    ),
                    const Gap(14),
                    Row(
                      children: [
                        ClipRRect(
                          borderRadius: BorderRadius.circular(18),
                          child: Image.asset(
                            'assets/images/west_lake_hangzhou.jpg',
                            width: 120,
                            height: 108,
                            fit: BoxFit.cover,
                          ),
                        ),
                        const Gap(14),
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Row(
                                children: [
                                  Expanded(
                                    child: Text(
                                      _destinationController.text.trim().isEmpty
                                          ? '杭州 4日游'
                                          : '${_destinationController.text.trim()} 行程',
                                      style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                                        color: JianPalette.ink,
                                        fontWeight: FontWeight.w900,
                                      ),
                                    ),
                                  ),
                                  const JianBadge(label: 'AI 推荐'),
                                ],
                              ),
                              const Gap(10),
                              Text(
                                '$_travelType · $_pace · ${_interests.join(' · ')}',
                                style: Theme.of(context).textTheme.titleSmall?.copyWith(
                                  color: JianPalette.muted,
                                ),
                              ),
                              const Gap(8),
                              Text(
                                _dateRange == null ? '日期待确定' : _dateLabel,
                                style: Theme.of(context).textTheme.titleSmall?.copyWith(
                                  color: JianPalette.muted,
                                ),
                              ),
                              const Gap(8),
                              Text(
                                '${_departureController.text.trim().isEmpty ? '上海出发' : '${_departureController.text.trim()} 出发'} · 人均预算 $_budget',
                                style: Theme.of(context).textTheme.titleSmall?.copyWith(
                                  color: JianPalette.muted,
                                ),
                              ),
                            ],
                          ),
                        ),
                      ],
                    ),
                    const Gap(12),
                    const Text(
                      'AI 生成的行程仅供参考，可自由调整和编辑。',
                      style: TextStyle(color: JianPalette.muted),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
      bottomNavigationBar: JianBottomBar(
        children: [
          Expanded(
            child: KeyedSubtree(
              key: const Key('async_submit_button'),
              child: JianPrimaryButton(
                label: _isSubmitting ? '生成中...' : '生成专属行程',
                icon: Icons.auto_awesome_rounded,
                onPressed: _isSubmitting ? null : _submitPlan,
                padding: const EdgeInsets.symmetric(vertical: 18),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _FormRow extends StatelessWidget {
  final IconData icon;
  final String label;
  final String value;
  final VoidCallback onTap;
  final String? keyName;

  const _FormRow({
    required this.icon,
    required this.label,
    required this.value,
    required this.onTap,
    this.keyName,
  });

  @override
  Widget build(BuildContext context) {
    return ListTile(
      key: keyName == null ? null : Key(keyName!),
      onTap: onTap,
      leading: Icon(icon, color: JianPalette.sky),
      title: Text(
        label,
        style: Theme.of(context).textTheme.titleLarge?.copyWith(
          color: JianPalette.ink,
          fontWeight: FontWeight.w800,
        ),
      ),
      subtitle: Text(
        value,
        style: Theme.of(context).textTheme.titleMedium?.copyWith(
          color: JianPalette.muted,
        ),
      ),
      trailing: const Icon(Icons.chevron_right_rounded, color: JianPalette.muted),
    );
  }
}

class _SelectRow extends StatelessWidget {
  final IconData icon;
  final String label;
  final String value;
  final List<String> options;
  final ValueChanged<String> onSelected;

  const _SelectRow({
    required this.icon,
    required this.label,
    required this.value,
    required this.options,
    required this.onSelected,
  });

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 12, horizontal: 16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(icon, color: JianPalette.sky),
              const Gap(10),
              Text(
                label,
                style: Theme.of(context).textTheme.titleLarge?.copyWith(
                  color: JianPalette.ink,
                  fontWeight: FontWeight.w800,
                ),
              ),
            ],
          ),
          const Gap(14),
          Wrap(
            spacing: 10,
            runSpacing: 10,
            children: [
              for (final option in options)
                JianChip(
                  label: option,
                  selected: value == option,
                  onTap: () => onSelected(option),
                ),
            ],
          ),
        ],
      ),
    );
  }
}

class _ChipSection extends StatelessWidget {
  final IconData icon;
  final String title;
  final List<String> options;
  final Set<String> selected;
  final void Function(String value) onToggle;
  final bool singleSelect;

  const _ChipSection({
    required this.icon,
    required this.title,
    required this.options,
    required this.selected,
    required this.onToggle,
    this.singleSelect = false,
  });

  @override
  Widget build(BuildContext context) {
    return JianSectionCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(icon, color: JianPalette.sky),
              const Gap(10),
              Text(
                title,
                style: Theme.of(context).textTheme.titleLarge?.copyWith(
                  color: JianPalette.ink,
                  fontWeight: FontWeight.w800,
                ),
              ),
            ],
          ),
          const Gap(14),
          Wrap(
            spacing: 10,
            runSpacing: 10,
            children: [
              for (final option in options)
                JianChip(
                  label: option,
                  selected: selected.contains(option),
                  onTap: () => onToggle(option),
                ),
            ],
          ),
        ],
      ),
    );
  }
}
