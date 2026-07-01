import 'package:f_1ztrip/mock/trip_mock_data.dart';
import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/router/navigation.dart';
import 'package:f_1ztrip/screens/async_plan_screen.dart';
import 'package:flutter/material.dart';
import 'package:gap/gap.dart';
import 'package:go_router/go_router.dart';

const _jianIconAsset = 'assets/icon/1ztrip.png';
const _jianBlue = Color(0xff159df2);
const _jianInk = Color(0xff073f5f);
const _jianMuted = Color(0xff6d8796);
const _jianSurface = Color(0xfff2fbff);
const _jianLine = Color(0xffd7f0f7);

class DestinationSearchScreen extends StatefulWidget {
  final bool selectionMode;
  final String? title;
  final String? hintText;
  final String? initialQuery;

  const DestinationSearchScreen({
    super.key,
    this.selectionMode = false,
    this.title,
    this.hintText,
    this.initialQuery,
  });

  @override
  State<DestinationSearchScreen> createState() =>
      _DestinationSearchScreenState();
}

class _DestinationSearchScreenState extends State<DestinationSearchScreen> {
  final _controller = TextEditingController();

  @override
  void initState() {
    super.initState();
    _controller.text = widget.initialQuery ?? '';
    _controller.addListener(_onQueryChanged);
  }

  @override
  void dispose() {
    _controller.removeListener(_onQueryChanged);
    _controller.dispose();
    super.dispose();
  }

  void _onQueryChanged() {
    setState(() {});
  }

  List<MockDestination> get _results {
    final query = _controller.text.trim();
    final source = widget.selectionMode ? mockTrainCities : mockDestinations;
    if (query.isEmpty) return widget.selectionMode ? source : const [];
    return source
        .where(
          (destination) =>
              destination.name.contains(query) ||
              destination.subtitle.contains(query),
        )
        .toList();
  }

  void _openDraft({MockDestination? destination}) {
    final prompt = destination == null
        ? '请帮我创建一个新的旅行计划。我还没有确定目的地，希望先整理出适合我的方向、地点和路线。请用清晰小节输出，便于前端渲染成卡片和时间线。'
        : '请帮我规划${destination.name}旅行，目的地是${destination.subtitle}。请先整理适合游玩的区域、地点和可执行路线。请用清晰小节输出，便于前端渲染成卡片和时间线。';
    pushAppRoute<void>(
      context,
      AppRoutes.asyncPlan,
      extra: AsyncPlanRouteExtra(initialPrompt: prompt),
      fallbackBuilder: (_) => AsyncPlanScreen(initialPrompt: prompt),
    );
  }

  void _selectDestination(MockDestination destination) {
    if (widget.selectionMode) {
      Navigator.of(context).pop(destination.name);
      return;
    }
    _openDraft(destination: destination);
  }

  @override
  Widget build(BuildContext context) {
    final results = _results;
    return Scaffold(
      backgroundColor: _jianSurface,
      body: SafeArea(
        child: ListView(
          keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
          padding: const EdgeInsets.fromLTRB(22, 18, 22, 28),
          children: [
            Row(
              children: [
                IconButton(
                  tooltip: '返回',
                  onPressed: () => context.pop(),
                  icon: const Icon(Icons.arrow_back_ios_new_rounded),
                  color: _jianInk,
                ),
                if (!widget.selectionMode) ...[
                  const Spacer(),
                  FilledButton(
                    key: const Key('create_empty_plan_button'),
                    style: FilledButton.styleFrom(
                      backgroundColor: _jianBlue,
                      foregroundColor: Colors.white,
                      shape: const StadiumBorder(),
                      padding: const EdgeInsets.symmetric(
                        horizontal: 18,
                        vertical: 12,
                      ),
                    ),
                    onPressed: () => _openDraft(),
                    child: const Text('创建空计划'),
                  ),
                ],
              ],
            ),
            Gap(widget.selectionMode ? 56 : 112),
            Align(
              alignment: Alignment.centerLeft,
              child: ClipRRect(
                borderRadius: BorderRadius.circular(18),
                child: Image.asset(
                  _jianIconAsset,
                  width: 54,
                  height: 54,
                  fit: BoxFit.cover,
                  semanticLabel: '简旅图标',
                ),
              ),
            ),
            const Gap(18),
            Text(
              widget.title ?? (widget.selectionMode ? '搜索城市' : '你想去哪里？'),
              style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                color: _jianInk,
                fontWeight: FontWeight.w900,
              ),
            ),
            const Gap(28),
            _DestinationInput(
              controller: _controller,
              hintText:
                  widget.hintText ??
                  (widget.selectionMode ? '输入城市名，例如 北京 / 上海' : '输入目的地或告诉我你的想法'),
            ),
            if (widget.selectionMode || _controller.text.trim().isNotEmpty) ...[
              const Gap(26),
              if (results.isEmpty)
                _NoDestinationResult(query: _controller.text.trim())
              else
                for (final destination in results)
                  _DestinationResultTile(
                    destination: destination,
                    icon: widget.selectionMode
                        ? Icons.check_rounded
                        : Icons.add_rounded,
                    tooltip: widget.selectionMode
                        ? '选择${destination.name}'
                        : '添加${destination.name}',
                    onSelected: () => _selectDestination(destination),
                  ),
            ],
          ],
        ),
      ),
    );
  }
}

class _DestinationInput extends StatelessWidget {
  final TextEditingController controller;
  final String hintText;

  const _DestinationInput({required this.controller, required this.hintText});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: _jianLine, width: 4),
        boxShadow: [
          BoxShadow(
            color: _jianBlue.withValues(alpha: 0.08),
            blurRadius: 18,
            offset: const Offset(0, 8),
          ),
        ],
      ),
      child: TextField(
        key: const Key('destination_search_input'),
        controller: controller,
        textInputAction: TextInputAction.search,
        style: Theme.of(context).textTheme.titleLarge?.copyWith(
          color: _jianInk,
          fontWeight: FontWeight.w800,
        ),
        decoration: InputDecoration(
          hintText: hintText,
          hintStyle: Theme.of(context).textTheme.titleMedium?.copyWith(
            color: _jianMuted.withValues(alpha: 0.55),
            fontWeight: FontWeight.w800,
          ),
          prefixIcon: const Icon(Icons.auto_awesome_rounded, color: _jianBlue),
          suffixIcon: controller.text.isEmpty
              ? null
              : IconButton(
                  key: const Key('clear_destination_query'),
                  tooltip: '清空',
                  onPressed: controller.clear,
                  icon: const Icon(Icons.cancel_rounded),
                ),
          filled: false,
          border: InputBorder.none,
          enabledBorder: InputBorder.none,
          focusedBorder: InputBorder.none,
          contentPadding: const EdgeInsets.symmetric(
            horizontal: 18,
            vertical: 18,
          ),
        ),
      ),
    );
  }
}

class _DestinationResultTile extends StatelessWidget {
  final MockDestination destination;
  final IconData icon;
  final String tooltip;
  final VoidCallback onSelected;

  const _DestinationResultTile({
    required this.destination,
    this.icon = Icons.add_rounded,
    required this.tooltip,
    required this.onSelected,
  });

  @override
  Widget build(BuildContext context) {
    final color = destination.highlighted ? _jianInk : _jianMuted;
    return Semantics(
      button: true,
      label: '选择${destination.name}',
      child: ListTile(
        contentPadding: EdgeInsets.zero,
        title: Text(
          destination.name,
          style: Theme.of(context).textTheme.headlineSmall?.copyWith(
            color: color,
            fontWeight: FontWeight.w800,
          ),
        ),
        subtitle: Padding(
          padding: const EdgeInsets.only(top: 4),
          child: Text(
            destination.subtitle,
            style: Theme.of(context).textTheme.bodyLarge?.copyWith(
              color: destination.highlighted
                  ? _jianMuted
                  : _jianMuted.withValues(alpha: 0.72),
              fontWeight: FontWeight.w600,
            ),
          ),
        ),
        trailing: IconButton(
          key: Key('add_destination_${destination.name}'),
          tooltip: tooltip,
          onPressed: onSelected,
          icon: Icon(icon),
          color: _jianBlue,
        ),
        onTap: onSelected,
      ),
    );
  }
}

class _NoDestinationResult extends StatelessWidget {
  final String query;

  const _NoDestinationResult({required this.query});

  @override
  Widget build(BuildContext context) {
    return Text(
      '没有找到“$query”，可以换个关键词试试。',
      style: Theme.of(context).textTheme.bodyLarge?.copyWith(color: _jianMuted),
    );
  }
}

class MockPlanDraftScreen extends StatelessWidget {
  final MockDestination? destination;

  const MockPlanDraftScreen({super.key, this.destination});

  @override
  Widget build(BuildContext context) {
    final title = destination?.name ?? '新的空计划';
    return Scaffold(
      appBar: AppBar(title: const Text('计划草稿')),
      backgroundColor: _jianSurface,
      body: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 560),
          child: Padding(
            padding: const EdgeInsets.all(24),
            child: Card(
              child: Padding(
                padding: const EdgeInsets.all(20),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    CircleAvatar(
                      backgroundColor: _jianLine,
                      foregroundColor: _jianBlue,
                      child: const Icon(Icons.route_rounded),
                    ),
                    const Gap(14),
                    Text(
                      title,
                      style: Theme.of(context).textTheme.headlineSmall
                          ?.copyWith(
                            color: _jianInk,
                            fontWeight: FontWeight.w900,
                          ),
                    ),
                    const Gap(8),
                    Text(
                      '这里是 mock 计划草稿占位。后续可以把目的地、日期、偏好接入异步规划接口。',
                      style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                        color: _jianMuted,
                        height: 1.45,
                      ),
                    ),
                    const Gap(18),
                    SizedBox(
                      width: double.infinity,
                      child: FilledButton.icon(
                        onPressed: () => context.pop(),
                        icon: const Icon(Icons.check_rounded),
                        label: const Text('先放在这里'),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
