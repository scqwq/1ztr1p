import 'dart:async';

import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/logging/app_logger.dart';
import 'package:f_1ztrip/mock/trip_mock_data.dart';
import 'package:f_1ztrip/models/async_plan_presentation.dart';
import 'package:f_1ztrip/models/map_search.dart';
import 'package:f_1ztrip/models/ticket_plan_request.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/providers/map_search_provider.dart';
import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/router/navigation.dart';
import 'package:f_1ztrip/screens/async_plan_screen.dart';
import 'package:f_1ztrip/screens/destination_search_screen.dart';
import 'package:f_1ztrip/screens/ticket_async_plan_screen.dart';
import 'package:f_1ztrip/screens/user_profile_screen.dart';
import 'package:f_1ztrip/services/api_service.dart';
import 'package:f_1ztrip/services/location_service.dart';
import 'package:f_1ztrip/utils/date_format.dart';
import 'package:f_1ztrip/widgets/app_toast.dart';
import 'package:f_1ztrip/widgets/map_vector_config.dart';
import 'package:f_1ztrip/widgets/mock_map_canvas.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:gap/gap.dart';
import 'package:latlong2/latlong.dart';

const _jianIconAsset = 'assets/icon/1ztrip.png';
const _jianBlue = Color(0xff159df2);
const _jianCyan = Color(0xff19c7df);
const _jianTeal = Color(0xff33d7bd);
const _jianInk = Color(0xff073f5f);
const _jianMuted = Color(0xff6d8796);
const _jianSurface = Color(0xfff2fbff);

final _homeTravelPlansProvider =
    FutureProvider.autoDispose<List<_TravelPlanSummary>>((ref) async {
      final taskList = await ref
          .watch(apiServiceProvider)
          .listAsyncTasks(pageSize: 50);
      return taskList.tasks
          .map(_TravelPlanSummary.tryFromTask)
          .whereType<_TravelPlanSummary>()
          .toList();
    });

class TripShellScreen extends ConsumerStatefulWidget {
  const TripShellScreen({super.key});

  @override
  ConsumerState<TripShellScreen> createState() => _TripShellScreenState();
}

class _TripShellScreenState extends ConsumerState<TripShellScreen> {
  int _selectedIndex = 0;
  bool _startupLocateRequested = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _locateOnStartup());
  }

  Future<void> _locateOnStartup() async {
    if (!mounted || _startupLocateRequested) return;
    if (ref.read(startupLocationProvider) != null) return;
    _startupLocateRequested = true;
    final result = await ref.read(locationServiceProvider).getCurrentLocation();
    if (!mounted) return;
    ref.read(startupLocationProvider.notifier).state = result;
  }

  void _openDestinationSearch() {
    pushAppRoute<void>(
      context,
      AppRoutes.destinationSearch,
      fallbackBuilder: (_) => const DestinationSearchScreen(),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: _jianSurface,
      body: IndexedStack(
        index: _selectedIndex,
        children: [
          TripHomeScreen(onCreatePlan: _openDestinationSearch),
          const TicketPlanningTab(),
          const ExploreMapScreen(),
        ],
      ),
      floatingActionButton: _selectedIndex == 0
          ? FloatingActionButton(
              key: const Key('trip_create_fab'),
              tooltip: '创建计划',
              onPressed: _openDestinationSearch,
              backgroundColor: _jianBlue,
              foregroundColor: Colors.white,
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(20),
              ),
              child: const Icon(Icons.add_rounded, size: 34),
            )
          : null,
      floatingActionButtonLocation: FloatingActionButtonLocation.endFloat,
      bottomNavigationBar: TripBottomNavigation(
        selectedIndex: _selectedIndex,
        onTabSelected: (index) => setState(() => _selectedIndex = index),
      ),
    );
  }
}

class TripHomeScreen extends ConsumerWidget {
  final VoidCallback onCreatePlan;

  const TripHomeScreen({super.key, required this.onCreatePlan});

  void _openSearch(BuildContext context) {
    pushAppRoute<void>(
      context,
      AppRoutes.destinationSearch,
      fallbackBuilder: (_) => const DestinationSearchScreen(),
    );
  }

  void _openAllPlans(BuildContext context) {
    pushAppRoute<void>(
      context,
      AppRoutes.asyncPlan,
      fallbackBuilder: (_) => const AsyncPlanScreen(),
    );
  }

  void _openPlan(BuildContext context, _TravelPlanSummary plan) {
    pushAppRoute<void>(
      context,
      AppRoutes.asyncPlan,
      extra: AsyncPlanRouteExtra(
        initialAsyncId: plan.id,
        initialTitle: plan.title,
      ),
      fallbackBuilder: (_) =>
          AsyncPlanScreen(initialAsyncId: plan.id, initialTitle: plan.title),
    );
  }

  Future<void> _refreshHomePlans(BuildContext context, WidgetRef ref) async {
    try {
      await ref
          .read(apiServiceProvider)
          .listAsyncTasks(pageSize: 50, forceRefresh: true);
      ref.invalidate(_homeTravelPlansProvider);
      await ref.read(_homeTravelPlansProvider.future);
    } catch (e, stackTrace) {
      final error = AppError.from(
        e,
        area: 'TRIP-HOME-REFRESH',
        stackTrace: stackTrace,
        fallbackTitle: '行程刷新失败',
        fallbackMessage: '暂时无法更新行程，请稍后重试。',
      );
      logAppError(error, module: 'TripHome');
      if (context.mounted) {
        showErrorToast(context, error);
      }
    }
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final plans = ref.watch(_homeTravelPlansProvider);
    return SafeArea(
      child: LayoutBuilder(
        builder: (context, constraints) {
          final horizontalPadding = constraints.maxWidth >= 640 ? 32.0 : 22.0;
          return RefreshIndicator(
            key: const Key('trip_home_refresh'),
            color: _jianBlue,
            onRefresh: () => _refreshHomePlans(context, ref),
            child: ListView(
              key: const Key('trip_home_scroll'),
              physics: const AlwaysScrollableScrollPhysics(),
              padding: EdgeInsets.fromLTRB(
                horizontalPadding,
                24,
                horizontalPadding,
                40,
              ),
              children: [
                _TripHomeHeader(onSearch: () => _openSearch(context)),
                const Gap(24),
                _HomePlanBanner(onCreatePlan: onCreatePlan),
                const Gap(28),
                _MyPlansSection(
                  plans: plans,
                  wide: constraints.maxWidth >= 640,
                  onCreatePlan: onCreatePlan,
                  onOpenAll: () => _openAllPlans(context),
                  onOpenPlan: (plan) => _openPlan(context, plan),
                  onRetry: () => _refreshHomePlans(context, ref),
                ),
              ],
            ),
          );
        },
      ),
    );
  }
}

class _MyPlansSection extends StatelessWidget {
  final AsyncValue<List<_TravelPlanSummary>> plans;
  final bool wide;
  final VoidCallback onCreatePlan;
  final VoidCallback onOpenAll;
  final ValueChanged<_TravelPlanSummary> onOpenPlan;
  final Future<void> Function() onRetry;

  const _MyPlansSection({
    required this.plans,
    required this.wide,
    required this.onCreatePlan,
    required this.onOpenAll,
    required this.onOpenPlan,
    required this.onRetry,
  });

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            Text(
              '我的计划',
              style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                color: _jianInk,
                fontWeight: FontWeight.w900,
              ),
            ),
            const Spacer(),
            TextButton.icon(
              key: const Key('home_view_all_plans_button'),
              onPressed: onOpenAll,
              label: const Text('查看全部'),
              icon: const Icon(Icons.chevron_right_rounded),
              iconAlignment: IconAlignment.end,
              style: TextButton.styleFrom(foregroundColor: _jianBlue),
            ),
          ],
        ),
        const Gap(14),
        plans.when(
          loading: () => const _PlanLoadingState(),
          error: (_, _) => _PlanErrorState(onRetry: onRetry),
          data: (items) => items.isEmpty
              ? _PlanEmptyState(onCreatePlan: onCreatePlan)
              : SizedBox(
                  height: 238,
                  child: ListView.separated(
                    scrollDirection: Axis.horizontal,
                    itemCount: items.length,
                    separatorBuilder: (_, _) => const Gap(16),
                    itemBuilder: (context, index) {
                      final plan = items[index];
                      return SizedBox(
                        width: wide ? 360 : 284,
                        child: _PlanCard(
                          plan: plan,
                          onTap: () => onOpenPlan(plan),
                        ),
                      );
                    },
                  ),
                ),
        ),
      ],
    );
  }
}

class _PlanLoadingState extends StatelessWidget {
  const _PlanLoadingState();

  @override
  Widget build(BuildContext context) {
    return _PlanStatePanel(
      key: const Key('home_plans_loading'),
      icon: Icons.sync_rounded,
      title: '正在同步计划',
      body: '稍等一下，简旅正在整理你最近制定的行程。',
      child: const Padding(
        padding: EdgeInsets.only(top: 14),
        child: LinearProgressIndicator(
          minHeight: 6,
          color: _jianBlue,
          backgroundColor: Color(0xffe5f5fb),
        ),
      ),
    );
  }
}

class _PlanEmptyState extends StatelessWidget {
  final VoidCallback onCreatePlan;

  const _PlanEmptyState({required this.onCreatePlan});

  @override
  Widget build(BuildContext context) {
    return _PlanStatePanel(
      key: const Key('home_plans_empty'),
      icon: Icons.add_location_alt_rounded,
      title: '还没有行程计划',
      body: '先从一个目的地开始，生成后的行程会出现在这里。',
      child: Padding(
        padding: const EdgeInsets.only(top: 14),
        child: FilledButton.icon(
          key: const Key('home_empty_create_plan_button'),
          onPressed: onCreatePlan,
          icon: const Icon(Icons.add_rounded),
          label: const Text('创建计划'),
          style: FilledButton.styleFrom(
            backgroundColor: _jianBlue,
            foregroundColor: Colors.white,
            shape: const StadiumBorder(),
          ),
        ),
      ),
    );
  }
}

class _PlanErrorState extends StatelessWidget {
  final Future<void> Function() onRetry;

  const _PlanErrorState({required this.onRetry});

  @override
  Widget build(BuildContext context) {
    return _PlanStatePanel(
      key: const Key('home_plans_error'),
      icon: Icons.cloud_off_rounded,
      title: '计划暂时加载失败',
      body: '请稍后重试，已完成的任务还可以从异步规划页查看。',
      child: Padding(
        padding: const EdgeInsets.only(top: 14),
        child: OutlinedButton.icon(
          key: const Key('home_retry_plans_button'),
          onPressed: () => unawaited(onRetry()),
          icon: const Icon(Icons.refresh_rounded),
          label: const Text('重试'),
          style: OutlinedButton.styleFrom(
            foregroundColor: _jianBlue,
            side: BorderSide(color: _jianBlue.withValues(alpha: 0.38)),
            shape: const StadiumBorder(),
          ),
        ),
      ),
    );
  }
}

class _PlanStatePanel extends StatelessWidget {
  final IconData icon;
  final String title;
  final String body;
  final Widget child;

  const _PlanStatePanel({
    super.key,
    required this.icon,
    required this.title,
    required this.body,
    required this.child,
  });

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(26),
        border: Border.all(color: _jianBlue.withValues(alpha: 0.10)),
      ),
      child: Padding(
        padding: const EdgeInsets.all(18),
        child: Row(
          children: [
            CircleAvatar(
              radius: 28,
              backgroundColor: const Color(0xffe8f8ff),
              foregroundColor: _jianBlue,
              child: Icon(icon, size: 30),
            ),
            const Gap(14),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    title,
                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                      color: _jianInk,
                      fontWeight: FontWeight.w900,
                    ),
                  ),
                  const Gap(5),
                  Text(
                    body,
                    style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                      color: _jianMuted,
                      height: 1.35,
                    ),
                  ),
                  child,
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _TripHomeHeader extends StatelessWidget {
  final VoidCallback onSearch;

  const _TripHomeHeader({required this.onSearch});

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        const _JianTripLogo(size: 48),
        const Gap(12),
        Expanded(
          child: Text(
            '简旅',
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: Theme.of(context).textTheme.headlineSmall?.copyWith(
              color: _jianInk,
              fontWeight: FontWeight.w900,
            ),
          ),
        ),
        IconButton(
          key: const Key('trip_home_search_button'),
          tooltip: '搜索',
          onPressed: onSearch,
          icon: const Icon(Icons.search_rounded),
          color: _jianInk,
          iconSize: 34,
        ),
        const Gap(10),
        IconButton.filledTonal(
          tooltip: '个人中心',
          onPressed: () {
            pushAppRoute<void>(
              context,
              AppRoutes.profile,
              fallbackBuilder: (_) => const UserProfileScreen(),
            );
          },
          icon: const Icon(Icons.person_outline_rounded),
          style: IconButton.styleFrom(
            backgroundColor: Colors.white,
            foregroundColor: _jianMuted,
          ),
        ),
      ],
    );
  }
}

class _HomePlanBanner extends StatelessWidget {
  final VoidCallback onCreatePlan;

  const _HomePlanBanner({required this.onCreatePlan});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(28),
        gradient: const LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [_jianTeal, _jianCyan, _jianBlue],
        ),
        boxShadow: [
          BoxShadow(
            color: _jianBlue.withValues(alpha: 0.22),
            blurRadius: 26,
            offset: const Offset(0, 12),
          ),
        ],
      ),
      child: Stack(
        children: [
          Positioned(
            right: -34,
            top: -28,
            child: Icon(
              Icons.explore_rounded,
              size: 148,
              color: Colors.white.withValues(alpha: 0.16),
            ),
          ),
          Padding(
            padding: const EdgeInsets.all(22),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                DecoratedBox(
                  decoration: BoxDecoration(
                    color: Colors.white.withValues(alpha: 0.18),
                    borderRadius: BorderRadius.circular(999),
                  ),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 12,
                      vertical: 7,
                    ),
                    child: Text(
                      'AI 旅行灵感台',
                      style: Theme.of(context).textTheme.labelLarge?.copyWith(
                        color: Colors.white,
                        fontWeight: FontWeight.w900,
                      ),
                    ),
                  ),
                ),
                const Gap(18),
                Text(
                  '把想去的地方，整理成会动的路线',
                  style: Theme.of(context).textTheme.headlineMedium?.copyWith(
                    color: Colors.white,
                    fontWeight: FontWeight.w900,
                    height: 1.12,
                  ),
                ),
                const Gap(10),
                Text(
                  '从一个目的地开始，简旅会帮你拆成地点、区域和可执行计划。',
                  style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                    color: Colors.white.withValues(alpha: 0.88),
                    height: 1.45,
                  ),
                ),
                const Gap(20),
                FilledButton.icon(
                  key: const Key('home_create_plan_button'),
                  onPressed: onCreatePlan,
                  icon: const Icon(Icons.add_location_alt_rounded),
                  label: const Text('创建计划'),
                  style: FilledButton.styleFrom(
                    backgroundColor: Colors.white,
                    foregroundColor: _jianInk,
                    shape: const StadiumBorder(),
                    padding: const EdgeInsets.symmetric(
                      horizontal: 20,
                      vertical: 14,
                    ),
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

class _TravelPlanSummary {
  final String id;
  final String title;
  final String summary;
  final String statusLabel;
  final String routeHint;
  final String updatedLabel;
  final int? placeCount;
  final double progress;

  const _TravelPlanSummary({
    required this.id,
    required this.title,
    required this.summary,
    required this.statusLabel,
    required this.routeHint,
    required this.updatedLabel,
    required this.progress,
    this.placeCount,
  });

  static _TravelPlanSummary? tryFromTask(AsyncTask task) {
    if (task.planType != 'async_plan' && task.planType != 'trip_async_plan') {
      return null;
    }
    if (task.status != 'pending' &&
        task.status != 'running' &&
        task.status != 'succeeded') {
      return null;
    }

    final presentation = AsyncPlanPresentation.tryParse(task.presentation);
    final title = _compact(
      _planTitle(task, presentation),
      fallback: '旅行规划',
      maxLength: 24,
    );
    final resultText = _plainResult(task.result);
    final summary = _compact(
      _firstText([
        task.currentSummary,
        task.tripRoute?.summary,
        presentation?.summary,
        _firstParagraph(resultText),
      ]),
      fallback: task.isRunning ? '计划正在生成中，完成后会自动整理成结果。' : '已生成行程计划。',
      maxLength: 58,
    );
    final sections = presentation?.sections ?? const <PlanTimelineSection>[];
    final section = sections.isNotEmpty ? sections.first : null;
    final routeHint = _compact(
      _firstText([section?.subtitle, section?.title]),
      fallback: '行程规划',
      maxLength: 18,
    );
    final placeCount = presentation == null
        ? null
        : sections.fold<int>(0, (sum, section) => sum + section.items.length);

    return _TravelPlanSummary(
      id: task.asyncId,
      title: title,
      summary: summary,
      statusLabel: task.status == 'succeeded' ? '已完成' : '生成中',
      routeHint: routeHint,
      updatedLabel: formatDisplayDateTime(task.updatedAt) ?? '刚刚更新',
      placeCount: placeCount == 0 ? null : placeCount,
      progress: switch (task.status) {
        'pending' => 0.2,
        'running' => 0.55,
        _ => 1.0,
      },
    );
  }

  static String _firstText(List<String?> values) {
    for (final value in values) {
      final text = value?.trim();
      if (text != null && text.isNotEmpty) return text;
    }
    return '';
  }

  static String _planTitle(
    AsyncTask task,
    AsyncPlanPresentation? presentation,
  ) {
    final route = task.tripRoute;
    final routeTitle = _cleanPlanTitle(route?.title);
    if (routeTitle.isNotEmpty) return routeTitle;

    final destination = _cleanDestination(route?.destination);
    if (destination.isNotEmpty) return _titleFromDestination(destination);

    for (final candidate in [presentation?.title, task.title]) {
      final title = _cleanPlanTitle(candidate);
      if (title.isNotEmpty) return title;

      final promptTitle = _titleFromPrompt(candidate);
      if (promptTitle.isNotEmpty) return promptTitle;
    }

    final promptTitle = _titleFromPrompt(task.prompt);
    if (promptTitle.isNotEmpty) return promptTitle;

    return '';
  }

  static String _cleanPlanTitle(String? value) {
    final text = value
        ?.replaceAll(RegExp(r'\*\*|__|`'), '')
        .replaceAll(RegExp(r'\s+'), ' ')
        .trim();
    if (text == null || text.isEmpty) return '';
    if (_looksLikeBadPlanTitle(text)) return '';
    return text;
  }

  static String _cleanDestination(String? value) {
    final text = value?.replaceAll(RegExp(r'\s+'), '').trim();
    if (text == null || text.isEmpty) return '';
    if (_looksLikeBadPlanTitle(text)) return '';
    return text;
  }

  static String _titleFromPrompt(String? value) {
    final text = value?.replaceAll(RegExp(r'\s+'), ' ').trim();
    if (text == null || text.isEmpty) return '';
    if (_looksLikeBadPlanTitle(text)) return '';

    final normalized = text
        .replaceFirst(RegExp(r'^(请帮我|帮我|请|我想|想要|我要)\s*'), '')
        .trim();
    final destMatch = RegExp(
      r'目的地[是为:：]?\s*([^。！!，,；;\n]+)',
    ).firstMatch(normalized);
    final planMatch = RegExp(r'规划\s*([^。！!，,；;\n]+)').firstMatch(normalized);
    final destination = _cleanPromptDestination(
      destMatch?.group(1) ?? planMatch?.group(1) ?? '',
    );
    if (destination.isEmpty) return '';
    return _titleFromDestination(destination);
  }

  static String _cleanPromptDestination(String value) {
    final text = value
        .replaceFirst(RegExp(r'^(一次|一个|一趟|一下)\s*'), '')
        .replaceFirst(RegExp(r'(的)?(行程|路线|计划)$'), '')
        .replaceFirst(RegExp(r'(吧|一下)$'), '')
        .replaceAll(RegExp(r'\s+'), '')
        .trim();
    if (text.isEmpty || _looksLikeBadPlanTitle(text)) return '';
    return text;
  }

  static String _titleFromDestination(String destination) {
    if (destination.endsWith('规划') || destination.endsWith('计划')) {
      return destination;
    }
    if (destination.endsWith('旅行') || destination.endsWith('旅游')) {
      return '$destination规划';
    }
    return '$destination旅行规划';
  }

  static bool _looksLikeBadPlanTitle(String value) {
    final text = value.trim();
    if (text.isEmpty) return true;
    if (RegExp(r'^[\s\-_=#*`~|:：。.!！?？,，、；;]+$').hasMatch(text)) {
      return true;
    }
    if (RegExp(
      r'(\b(from_id|to_id|segments|stops|route_nodes|phase_nodes|timeline_sections|presentation_schema_version|source_status|trip_route|ticket_choices)\b|[\{\}\[\]]|schema|字段|引用同一天|stop id|json)',
      caseSensitive: false,
    ).hasMatch(text)) {
      return true;
    }
    return RegExp(
      r'^(好的|好|让我|我先|明白|下面|当然|正在加载|已加载|接下来)[，,!！。\s]*',
    ).hasMatch(text);
  }

  static String _plainResult(String value) {
    return stripPlanPresentationBlocks(value)
        .replaceAll(RegExp(r'```[\s\S]*?```'), ' ')
        .replaceAll(RegExp(r'\s+'), ' ')
        .trim();
  }

  static String _firstParagraph(String value) {
    final text = value.trim();
    if (text.isEmpty) return '';
    return text.split(RegExp(r'(?:\r?\n){2,}|。')).first.trim();
  }

  static String _compact(
    String value, {
    required String fallback,
    required int maxLength,
  }) {
    final text = value.replaceAll(RegExp(r'\s+'), ' ').trim();
    if (text.isEmpty) return fallback;
    final runes = text.runes.toList();
    if (runes.length <= maxLength) return text;
    return '${String.fromCharCodes(runes.take(maxLength))}...';
  }
}

class _PlanCard extends StatelessWidget {
  final _TravelPlanSummary plan;
  final VoidCallback onTap;

  const _PlanCard({required this.plan, required this.onTap});

  @override
  Widget build(BuildContext context) {
    return Semantics(
      button: true,
      label: '打开计划${plan.title}',
      child: Material(
        color: Colors.white,
        borderRadius: BorderRadius.circular(26),
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          key: Key('plan_card_${plan.id}'),
          onTap: onTap,
          child: DecoratedBox(
            decoration: BoxDecoration(
              border: Border.all(color: _jianBlue.withValues(alpha: 0.10)),
              borderRadius: BorderRadius.circular(26),
              boxShadow: [
                BoxShadow(
                  color: _jianBlue.withValues(alpha: 0.08),
                  blurRadius: 22,
                  offset: const Offset(0, 10),
                ),
              ],
            ),
            child: Padding(
              padding: const EdgeInsets.all(12),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      DecoratedBox(
                        decoration: BoxDecoration(
                          borderRadius: BorderRadius.circular(18),
                          gradient: const LinearGradient(
                            begin: Alignment.topLeft,
                            end: Alignment.bottomRight,
                            colors: [_jianTeal, _jianCyan, _jianBlue],
                          ),
                        ),
                        child: const SizedBox(
                          width: 72,
                          height: 72,
                          child: Icon(
                            Icons.route_rounded,
                            color: Colors.white,
                            size: 34,
                          ),
                        ),
                      ),
                      const Gap(12),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Row(
                              children: [
                                Flexible(
                                  child: Text(
                                    plan.statusLabel,
                                    maxLines: 1,
                                    overflow: TextOverflow.ellipsis,
                                    style: Theme.of(context)
                                        .textTheme
                                        .labelLarge
                                        ?.copyWith(
                                          color: _jianBlue,
                                          fontWeight: FontWeight.w900,
                                        ),
                                  ),
                                ),
                                const Gap(6),
                                const Icon(
                                  Icons.trip_origin_rounded,
                                  color: _jianTeal,
                                  size: 14,
                                ),
                              ],
                            ),
                            const Gap(5),
                            Text(
                              plan.title,
                              maxLines: 2,
                              overflow: TextOverflow.ellipsis,
                              style: Theme.of(context).textTheme.titleLarge
                                  ?.copyWith(
                                    color: _jianInk,
                                    fontWeight: FontWeight.w900,
                                    height: 1.12,
                                  ),
                            ),
                          ],
                        ),
                      ),
                    ],
                  ),
                  const Gap(10),
                  Text(
                    plan.summary,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                      color: _jianMuted,
                      height: 1.35,
                    ),
                  ),
                  const Spacer(),
                  ClipRRect(
                    borderRadius: BorderRadius.circular(999),
                    child: LinearProgressIndicator(
                      value: plan.progress,
                      minHeight: 6,
                      backgroundColor: const Color(0xffe5f5fb),
                      color: _jianBlue,
                    ),
                  ),
                  const Gap(8),
                  Row(
                    children: [
                      _PlanMetaChip(
                        icon: Icons.place_rounded,
                        label: plan.routeHint,
                      ),
                      const Gap(8),
                      _PlanMetaChip(
                        icon: Icons.calendar_month_rounded,
                        label: plan.updatedLabel,
                      ),
                    ],
                  ),
                  const Gap(8),
                  Row(
                    children: [
                      Text(
                        plan.placeCount == null
                            ? 'AI 行程'
                            : '${plan.placeCount} 个地点',
                        style: Theme.of(context).textTheme.labelLarge?.copyWith(
                          color: _jianInk,
                          fontWeight: FontWeight.w800,
                        ),
                      ),
                      const Spacer(),
                      Text(
                        '查看详情',
                        style: Theme.of(
                          context,
                        ).textTheme.labelMedium?.copyWith(color: _jianMuted),
                      ),
                    ],
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _PlanMetaChip extends StatelessWidget {
  final IconData icon;
  final String label;

  const _PlanMetaChip({required this.icon, required this.label});

  @override
  Widget build(BuildContext context) {
    return Flexible(
      child: DecoratedBox(
        decoration: BoxDecoration(
          color: const Color(0xffeffaff),
          borderRadius: BorderRadius.circular(999),
        ),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 5),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(icon, color: _jianBlue, size: 14),
              const Gap(4),
              Flexible(
                child: Text(
                  label,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.labelMedium?.copyWith(
                    color: _jianInk,
                    fontWeight: FontWeight.w800,
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class TicketPlanningTab extends StatefulWidget {
  const TicketPlanningTab({super.key});

  @override
  State<TicketPlanningTab> createState() => _TicketPlanningTabState();
}

class _TicketPlanningTabState extends State<TicketPlanningTab> {
  final _originController = TextEditingController();
  final _destinationController = TextEditingController();
  final _budgetController = TextEditingController();
  final _latestArrivalController = TextEditingController();
  final _seatController = TextEditingController();
  final _noteController = TextEditingController();
  DateTime? _departureDate;
  String _preference = '综合最优';
  bool _acceptTransfer = true;

  @override
  void dispose() {
    _originController.dispose();
    _destinationController.dispose();
    _budgetController.dispose();
    _latestArrivalController.dispose();
    _seatController.dispose();
    _noteController.dispose();
    super.dispose();
  }

  Future<void> _pickDepartureDate() async {
    final today = DateUtils.dateOnly(DateTime.now());
    final picked = await showDatePicker(
      context: context,
      initialDate: _departureDate ?? today,
      firstDate: today,
      lastDate: DateTime(today.year + 1, today.month, today.day),
      helpText: '选择出发日期',
      cancelText: '取消',
      confirmText: '确定',
    );
    if (picked == null) return;
    setState(() => _departureDate = picked);
  }

  void _swapRoute() {
    setState(() {
      final origin = _originController.text;
      _originController.text = _destinationController.text;
      _destinationController.text = origin;
    });
  }

  Future<void> _pickTicketCity({required bool origin}) async {
    final controller = origin ? _originController : _destinationController;
    final selected = await Navigator.of(context).push<Object?>(
      MaterialPageRoute(
        builder: (_) => DestinationSearchScreen(
          selectionMode: true,
          title: origin ? '选择出发城市' : '选择到达城市',
          initialQuery: controller.text.trim(),
        ),
      ),
    );
    final value = switch (selected) {
      String result => result.trim(),
      DestinationSearchSelection result =>
        (result.city?.name ?? result.poi?.cityName ?? '').trim(),
      _ => '',
    };
    if (value.isEmpty) return;
    setState(() => controller.text = value);
  }

  void _submitTicketPlan() {
    final origin = _originController.text.trim();
    final destination = _destinationController.text.trim();
    if (origin.isEmpty) {
      showErrorMessageToast(context, '请先填写出发地。', title: '缺少出发地');
      return;
    }
    if (destination.isEmpty) {
      showErrorMessageToast(context, '请先填写目的地。', title: '缺少目的地');
      return;
    }
    if (origin == destination) {
      showErrorMessageToast(context, '出发地和目的地不能相同。', title: '路线无效');
      return;
    }
    final departureDate = _departureDate;
    if (departureDate == null) {
      showErrorMessageToast(context, '请选择计划出发日期。', title: '缺少日期');
      return;
    }

    final request = _buildTicketRequest(
      origin: origin,
      destination: destination,
      departureDate: departureDate,
    );
    final title = '$origin 到 $destination 车票规划';
    pushAppRoute<void>(
      context,
      AppRoutes.ticketAsyncPlan,
      extra: TicketAsyncPlanRouteExtra(initialTitle: title, request: request),
      fallbackBuilder: (_) =>
          TicketAsyncPlanScreen(initialTitle: title, request: request),
    );
  }

  TicketPlanRequest _buildTicketRequest({
    required String origin,
    required String destination,
    required DateTime departureDate,
  }) {
    final machineDate = _formatMachineDate(departureDate);
    return TicketPlanRequest(
      origin: origin,
      destination: destination,
      travelDate: machineDate,
      displayDate: _formatDate(departureDate),
      objective: '返回最佳中转路线的方案集合，综合考虑价格、耗时、换乘次数、换乘风险和可靠性。',
      preference: _preference,
      acceptTransfer: _acceptTransfer,
      budget: _budgetController.text.trim(),
      seat: _seatController.text.trim(),
      latestArrival: _latestArrivalController.text.trim(),
      notes: _noteController.text.trim(),
    );
  }

  String _formatDate(DateTime value) {
    final local = value.toLocal();
    String two(int number) => number.toString().padLeft(2, '0');
    return '${local.year}年${two(local.month)}月${two(local.day)}日';
  }

  String _formatMachineDate(DateTime value) {
    final local = value.toLocal();
    String two(int number) => number.toString().padLeft(2, '0');
    return '${local.year}-${two(local.month)}-${two(local.day)}';
  }

  @override
  Widget build(BuildContext context) {
    final dateLabel = _departureDate == null
        ? '选择出发日期'
        : _formatDate(_departureDate!);
    return SafeArea(
      child: LayoutBuilder(
        builder: (context, constraints) {
          final horizontalPadding = constraints.maxWidth >= 640 ? 32.0 : 22.0;
          return ListView(
            key: const Key('ticket_planning_scroll'),
            padding: EdgeInsets.fromLTRB(
              horizontalPadding,
              24,
              horizontalPadding,
              116,
            ),
            children: [
              const _TicketHero(),
              const Gap(22),
              _TicketFormCard(
                originController: _originController,
                destinationController: _destinationController,
                budgetController: _budgetController,
                latestArrivalController: _latestArrivalController,
                seatController: _seatController,
                noteController: _noteController,
                preference: _preference,
                dateLabel: dateLabel,
                acceptTransfer: _acceptTransfer,
                onPreferenceChanged: (value) =>
                    setState(() => _preference = value),
                onAcceptTransferChanged: (value) =>
                    setState(() => _acceptTransfer = value),
                onPickDate: _pickDepartureDate,
                onSwapRoute: _swapRoute,
                onPickOrigin: () => _pickTicketCity(origin: true),
                onPickDestination: () => _pickTicketCity(origin: false),
                onSubmit: _submitTicketPlan,
              ),
            ],
          );
        },
      ),
    );
  }
}

class _TicketHero extends StatelessWidget {
  const _TicketHero();

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        const _JianTripLogo(size: 46),
        const Gap(12),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                '火车票',
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                  color: _jianInk,
                  fontWeight: FontWeight.w900,
                ),
              ),
              const Gap(4),
              Text(
                '用 Agent 查询直达、中转与拆票方案集合',
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                  color: _jianMuted,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ],
          ),
        ),
        IconButton.filledTonal(
          tooltip: '车票助手',
          onPressed: () {},
          icon: const Icon(Icons.train_rounded),
          style: IconButton.styleFrom(
            backgroundColor: Colors.white,
            foregroundColor: _jianBlue,
          ),
        ),
      ],
    );
  }
}

class _TicketFormCard extends StatelessWidget {
  final TextEditingController originController;
  final TextEditingController destinationController;
  final TextEditingController budgetController;
  final TextEditingController latestArrivalController;
  final TextEditingController seatController;
  final TextEditingController noteController;
  final String preference;
  final String dateLabel;
  final bool acceptTransfer;
  final ValueChanged<String> onPreferenceChanged;
  final ValueChanged<bool> onAcceptTransferChanged;
  final VoidCallback onPickDate;
  final VoidCallback onSwapRoute;
  final VoidCallback onPickOrigin;
  final VoidCallback onPickDestination;
  final VoidCallback onSubmit;

  const _TicketFormCard({
    required this.originController,
    required this.destinationController,
    required this.budgetController,
    required this.latestArrivalController,
    required this.seatController,
    required this.noteController,
    required this.preference,
    required this.dateLabel,
    required this.acceptTransfer,
    required this.onPreferenceChanged,
    required this.onAcceptTransferChanged,
    required this.onPickDate,
    required this.onSwapRoute,
    required this.onPickOrigin,
    required this.onPickDestination,
    required this.onSubmit,
  });

  @override
  Widget build(BuildContext context) {
    final isWide = MediaQuery.sizeOf(context).width >= 720;
    final originField = _StationSearchField(
      key: const Key('ticket_origin_input'),
      controller: originController,
      label: '出发地',
      hintText: '上海 / 上海虹桥',
      icon: Icons.trip_origin_rounded,
      onTap: onPickOrigin,
    );
    final destinationField = _StationSearchField(
      key: const Key('ticket_destination_input'),
      controller: destinationController,
      label: '到达地',
      hintText: '杭州 / 杭州东',
      icon: Icons.flag_rounded,
      onTap: onPickDestination,
    );
    final dateButton = _DateSearchButton(
      dateLabel: dateLabel,
      onPickDate: onPickDate,
    );
    final submitButton = FilledButton.icon(
      key: const Key('ticket_submit_button'),
      onPressed: onSubmit,
      icon: const Icon(Icons.auto_awesome_rounded),
      label: const Text('智能查询'),
      style: FilledButton.styleFrom(
        backgroundColor: const Color(0xffff8a1f),
        foregroundColor: Colors.white,
        minimumSize: const Size.fromHeight(64),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
        textStyle: Theme.of(
          context,
        ).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.w900),
      ),
    );
    final swapButton = Center(
      child: IconButton.filledTonal(
        key: const Key('ticket_swap_route_button'),
        tooltip: '交换出发地和到达地',
        onPressed: onSwapRoute,
        icon: Icon(isWide ? Icons.swap_horiz_rounded : Icons.swap_vert_rounded),
        style: IconButton.styleFrom(
          backgroundColor: const Color(0xffedf9ff),
          foregroundColor: _jianBlue,
          fixedSize: const Size(44, 44),
        ),
      ),
    );
    return Material(
      color: Colors.white,
      borderRadius: BorderRadius.circular(22),
      clipBehavior: Clip.antiAlias,
      elevation: 0,
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                _ModePill(
                  selected: true,
                  icon: Icons.train_rounded,
                  label: '高铁动车',
                  onTap: () => onPreferenceChanged('综合最优'),
                ),
                const Gap(10),
                _ModePill(
                  selected: preference == '最便宜',
                  icon: Icons.school_rounded,
                  label: '学生票',
                  onTap: () => onPreferenceChanged('最便宜'),
                ),
                const Spacer(),
                Text(
                  '智能查票',
                  style: Theme.of(context).textTheme.labelLarge?.copyWith(
                    color: _jianMuted,
                    fontWeight: FontWeight.w900,
                  ),
                ),
              ],
            ),
            const Gap(16),
            if (isWide)
              Row(
                crossAxisAlignment: CrossAxisAlignment.center,
                children: [
                  Flexible(flex: 5, child: originField),
                  Padding(
                    padding: const EdgeInsets.symmetric(horizontal: 10),
                    child: swapButton,
                  ),
                  Flexible(flex: 5, child: destinationField),
                  const Gap(12),
                  Flexible(flex: 4, child: dateButton),
                  const Gap(12),
                  Flexible(flex: 3, child: submitButton),
                ],
              )
            else
              Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  originField,
                  Padding(
                    padding: const EdgeInsets.symmetric(vertical: 8),
                    child: swapButton,
                  ),
                  destinationField,
                  const Gap(12),
                  dateButton,
                  const Gap(12),
                  submitButton,
                ],
              ),
            const Gap(14),
            Wrap(
              spacing: 10,
              runSpacing: 10,
              children: [
                for (final item in const ['综合最优', '最快', '最便宜', '少换乘'])
                  ChoiceChip(
                    key: Key('ticket_preference_$item'),
                    label: Text(item),
                    selected: preference == item,
                    onSelected: (_) => onPreferenceChanged(item),
                    selectedColor: const Color(0xffdcf8ff),
                    backgroundColor: const Color(0xfff4fbfe),
                    side: BorderSide(color: _jianBlue.withValues(alpha: 0.12)),
                    labelStyle: Theme.of(context).textTheme.labelLarge
                        ?.copyWith(
                          color: preference == item ? _jianBlue : _jianMuted,
                          fontWeight: FontWeight.w900,
                        ),
                  ),
              ],
            ),
            const Gap(10),
            _InlineSwitch(
              key: const Key('ticket_transfer_switch'),
              value: acceptTransfer,
              onChanged: onAcceptTransferChanged,
              label: acceptTransfer ? '接受合理中转或拆票' : '优先直达',
            ),
            const Gap(18),
            Theme(
              data: Theme.of(
                context,
              ).copyWith(dividerColor: Colors.transparent),
              child: ExpansionTile(
                tilePadding: EdgeInsets.zero,
                childrenPadding: EdgeInsets.zero,
                title: Text(
                  '高级条件',
                  style: Theme.of(context).textTheme.titleMedium?.copyWith(
                    color: _jianInk,
                    fontWeight: FontWeight.w900,
                  ),
                ),
                subtitle: const Text('预算、座席、到达时间和补充要求'),
                iconColor: _jianBlue,
                collapsedIconColor: _jianMuted,
                children: [
                  const Gap(8),
                  _TicketTextField(
                    controller: budgetController,
                    label: '预算上限（可选）',
                    hintText: '例如 500',
                    icon: Icons.savings_rounded,
                    keyboardType: TextInputType.number,
                  ),
                  const Gap(12),
                  _TicketTextField(
                    controller: seatController,
                    label: '座席偏好（可选）',
                    hintText: '例如 二等座 / 一等座 / 卧铺',
                    icon: Icons.event_seat_rounded,
                  ),
                  const Gap(12),
                  _TicketTextField(
                    controller: latestArrivalController,
                    label: '最晚到达（可选）',
                    hintText: '例如 18:00 前到达',
                    icon: Icons.schedule_rounded,
                  ),
                  const Gap(12),
                  _TicketTextField(
                    controller: noteController,
                    label: '补充要求（可选）',
                    hintText: '例如 带老人，换乘要宽松一些',
                    icon: Icons.edit_note_rounded,
                    maxLines: 3,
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

class _ModePill extends StatelessWidget {
  final bool selected;
  final IconData icon;
  final String label;
  final VoidCallback onTap;

  const _ModePill({
    required this.selected,
    required this.icon,
    required this.label,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      borderRadius: BorderRadius.circular(999),
      onTap: onTap,
      child: DecoratedBox(
        decoration: BoxDecoration(
          color: selected ? const Color(0xfffff1df) : const Color(0xfff4fbfe),
          borderRadius: BorderRadius.circular(999),
          border: Border.all(
            color: selected
                ? const Color(0xffff8a1f).withValues(alpha: 0.36)
                : _jianBlue.withValues(alpha: 0.12),
          ),
        ),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(
                icon,
                size: 16,
                color: selected ? const Color(0xffff8a1f) : _jianMuted,
              ),
              const Gap(6),
              Text(
                label,
                style: Theme.of(context).textTheme.labelLarge?.copyWith(
                  color: selected ? const Color(0xffa84e00) : _jianMuted,
                  fontWeight: FontWeight.w900,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _StationSearchField extends StatelessWidget {
  final TextEditingController controller;
  final String label;
  final String hintText;
  final IconData icon;
  final VoidCallback onTap;

  const _StationSearchField({
    super.key,
    required this.controller,
    required this.label,
    required this.hintText,
    required this.icon,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final value = controller.text.trim();
    return Material(
      color: const Color(0xfff6fcff),
      borderRadius: BorderRadius.circular(16),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onTap,
        child: DecoratedBox(
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(16),
            border: Border.all(color: _jianBlue.withValues(alpha: 0.12)),
          ),
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
            child: Row(
              children: [
                Icon(icon, color: _jianBlue, size: 22),
                const Gap(10),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Text(
                        label,
                        style: Theme.of(context).textTheme.labelMedium
                            ?.copyWith(
                              color: _jianMuted,
                              fontWeight: FontWeight.w800,
                            ),
                      ),
                      const Gap(4),
                      Text(
                        value.isEmpty ? hintText : value,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: Theme.of(context).textTheme.titleLarge?.copyWith(
                          color: value.isEmpty ? _jianMuted : _jianInk,
                          fontWeight: FontWeight.w900,
                        ),
                      ),
                    ],
                  ),
                ),
                const Gap(8),
                const Icon(
                  Icons.chevron_right_rounded,
                  color: _jianMuted,
                  size: 22,
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _DateSearchButton extends StatelessWidget {
  final String dateLabel;
  final VoidCallback onPickDate;

  const _DateSearchButton({required this.dateLabel, required this.onPickDate});

  @override
  Widget build(BuildContext context) {
    return OutlinedButton.icon(
      key: const Key('ticket_date_button'),
      onPressed: onPickDate,
      icon: const Icon(Icons.calendar_month_rounded),
      label: Align(alignment: Alignment.centerLeft, child: Text(dateLabel)),
      style: OutlinedButton.styleFrom(
        foregroundColor: _jianInk,
        backgroundColor: const Color(0xfff6fcff),
        side: BorderSide(color: _jianBlue.withValues(alpha: 0.14)),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
        minimumSize: const Size.fromHeight(64),
        alignment: Alignment.centerLeft,
        textStyle: Theme.of(
          context,
        ).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.w900),
      ),
    );
  }
}

class _InlineSwitch extends StatelessWidget {
  final bool value;
  final ValueChanged<bool> onChanged;
  final String label;

  const _InlineSwitch({
    super.key,
    required this.value,
    required this.onChanged,
    required this.label,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      borderRadius: BorderRadius.circular(16),
      onTap: () => onChanged(!value),
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 2),
        child: Row(
          children: [
            Switch.adaptive(
              value: value,
              onChanged: onChanged,
              activeThumbColor: _jianBlue,
              activeTrackColor: _jianBlue.withValues(alpha: 0.22),
            ),
            const Gap(8),
            Expanded(
              child: Text(
                label,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.titleMedium?.copyWith(
                  color: _jianInk,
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

class _TicketTextField extends StatelessWidget {
  final TextEditingController controller;
  final String label;
  final String hintText;
  final IconData icon;
  final TextInputType? keyboardType;
  final int maxLines;

  const _TicketTextField({
    required this.controller,
    required this.label,
    required this.hintText,
    required this.icon,
    this.keyboardType,
    this.maxLines = 1,
  });

  @override
  Widget build(BuildContext context) {
    return TextField(
      controller: controller,
      keyboardType: keyboardType,
      maxLines: maxLines,
      textInputAction: maxLines == 1
          ? TextInputAction.next
          : TextInputAction.newline,
      decoration: InputDecoration(
        labelText: label,
        hintText: hintText,
        prefixIcon: Icon(icon),
        filled: true,
        fillColor: const Color(0xfff6fcff),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(18),
          borderSide: BorderSide(color: _jianBlue.withValues(alpha: 0.12)),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(18),
          borderSide: BorderSide(color: _jianBlue.withValues(alpha: 0.12)),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(18),
          borderSide: const BorderSide(color: _jianBlue, width: 1.4),
        ),
      ),
    );
  }
}

class ExploreMapScreen extends ConsumerStatefulWidget {
  const ExploreMapScreen({super.key});

  @override
  ConsumerState<ExploreMapScreen> createState() => _ExploreMapScreenState();
}

class _ExploreMapScreenState extends ConsumerState<ExploreMapScreen> {
  static const _locateZoom = 15.2;
  static const _zoomStep = 1.0;
  static const _minZoom = 4.0;
  static const _maxZoom = 18.0;
  static const _locationFocusOffset = Offset(0, -160);
  static const _nearbyRadius = 1800;
  static const _sheetInitialExtent = 0.36;

  final _mapController = TripMapController();
  LatLng? _currentLocation;
  LatLng? _appliedStartupLocation;
  String? _locationStatus;
  bool _isLocating = false;
  double _sheetExtent = _sheetInitialExtent;
  int _selectedFilter = 0;
  CitySearchResult? _selectedCity;
  PoiSearchResult? _selectedPoi;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      await _applyStartupLocation(ref.read(startupLocationProvider));
      if (_currentLocation == null) {
        await _bootstrapNearby();
      }
    });
  }

  LatLng get _activeCenter =>
      _currentLocation ??
      _selectedPoi?.coordinate ??
      _selectedCity?.coordinate ??
      dalianMapCenter;

  String get _activeCategory {
    final filters = mockExploreRegion.filters;
    if (_selectedFilter >= filters.length) {
      return filters.first;
    }
    return filters[_selectedFilter];
  }

  Future<void> _bootstrapNearby() async {
    await _loadNearby(_activeCenter);
  }

  Future<void> _loadNearby(LatLng center) async {
    await ref
        .read(nearbyPoiProvider.notifier)
        .search(
          lat: center.latitude,
          lng: center.longitude,
          radius: _nearbyRadius,
          category: _activeCategory,
        );
  }

  Future<void> _applyStartupLocation(LocationResult? result) async {
    if (!mounted) return;
    final position = result?.position;
    if (position == null) return;
    final latLng = LatLng(position.latitude, position.longitude);
    if (_sameCoordinate(_appliedStartupLocation, latLng)) return;
    _appliedStartupLocation = latLng;
    await _applyCurrentLocation(latLng, refreshNearby: true);
  }

  Future<void> _applyCurrentLocation(
    LatLng latLng, {
    required bool refreshNearby,
  }) async {
    _mapController.move(latLng, _locateZoom, offset: _locationFocusOffset);
    setState(() {
      _currentLocation = latLng;
      _selectedPoi = null;
      _locationStatus = null;
    });
    if (refreshNearby) {
      await _loadNearby(latLng);
    }
  }

  void _selectPoi(PoiSearchResult poi) {
    setState(() => _selectedPoi = poi);
    _mapController.move(poi.coordinate, 15.0, offset: _locationFocusOffset);
  }

  Future<void> _openSearch() async {
    final result = await pushAppRoute<DestinationSearchSelection>(
      context,
      AppRoutes.destinationSearch,
      extra: DestinationSearchRouteExtra(
        selectionMode: true,
        title: '搜索城市或地点',
        hintText: '输入城市名或景点名',
        selectedCity: _selectedCity,
      ),
      fallbackBuilder: (_) => DestinationSearchScreen(
        selectionMode: true,
        title: '搜索城市或地点',
        hintText: '输入城市名或景点名',
        selectedCity: _selectedCity,
      ),
    );
    if (!mounted || result == null) return;

    if (result.city != null) {
      final city = result.city!;
      setState(() {
        _selectedCity = city;
        _selectedPoi = null;
      });
      _mapController.move(city.coordinate, 12.8, offset: _locationFocusOffset);
      await _loadNearby(city.coordinate);
      return;
    }

    if (result.poi != null) {
      final poi = result.poi!;
      _selectPoi(poi);
    }
  }

  Future<void> _locate() async {
    if (_isLocating) return;
    setState(() {
      _isLocating = true;
      _locationStatus = '正在定位...';
    });

    final result = await ref.read(locationServiceProvider).getCurrentLocation();
    if (!mounted) return;

    final position = result.position;
    if (position != null) {
      final latLng = LatLng(position.latitude, position.longitude);
      await _applyCurrentLocation(latLng, refreshNearby: true);
      if (!mounted) return;
      setState(() => _isLocating = false);
      if (!mounted) return;
      showSuccessToast(context, '已定位到当前位置');
      return;
    }

    final message = _locationFailureMessage(result.failureReason);
    setState(() {
      _locationStatus = message;
      _isLocating = false;
    });
    showErrorMessageToast(context, message, title: '定位失败');
  }

  Future<void> _recenterToCurrentLocation() async {
    final currentLocation = _currentLocation;
    if (currentLocation == null) {
      await _locate();
      return;
    }
    await _applyCurrentLocation(currentLocation, refreshNearby: false);
  }

  String _locationFailureMessage(LocationFailureReason? reason) {
    return switch (reason) {
      LocationFailureReason.serviceDisabled => '定位服务未开启，请打开系统定位后重试。',
      LocationFailureReason.permissionDenied => '没有定位权限，请允许简旅访问位置后重试。',
      LocationFailureReason.permissionDeniedForever => '定位权限已被永久拒绝，请到系统设置中开启。',
      _ => '暂时无法获取当前位置，请稍后重试。',
    };
  }

  void _zoomBy(double delta) {
    final camera = _mapController.camera;
    final nextZoom = (camera.zoom + delta).clamp(_minZoom, _maxZoom);
    if (nextZoom == camera.zoom) return;
    _mapController.move(camera.center, nextZoom);
  }

  @override
  Widget build(BuildContext context) {
    ref.listen<LocationResult?>(startupLocationProvider, (previous, next) {
      unawaited(_applyStartupLocation(next));
    });
    final nearbyState = ref.watch(nearbyPoiProvider);
    final nearbyPois = nearbyState.data;
    final activePoi =
        _selectedPoi ?? (nearbyPois.isNotEmpty ? nearbyPois.first : null);
    final markerData = nearbyPois.isNotEmpty
        ? [for (final poi in nearbyPois) markerFromPoi(poi)]
        : [
            for (final place in mockExploreRegion.places)
              MapPoiMarkerData(
                id: place.name,
                name: place.name,
                coordinate: place.coordinate,
                icon: place.icon,
              ),
          ];
    final cityTitle =
        _selectedCity?.name ??
        activePoi?.cityName ??
        mockExploreRegion.cityName;
    final nativeMapPaused = ref.watch(nativeMapPausedProvider);
    return LayoutBuilder(
      builder: (context, constraints) {
        final sheetHeight = constraints.maxHeight * _sheetExtent;
        final floatingBottom = (sheetHeight + 22).clamp(
          104.0,
          constraints.maxHeight - 96,
        );
        return Stack(
          fit: StackFit.expand,
          children: [
            if (nativeMapPaused)
              const ColoredBox(
                key: Key('explore_native_map_paused_background'),
                color: jianTripMapBackground,
              )
            else
              TripMapCanvas(
                pois: markerData,
                controller: _mapController,
                initialCenter: _activeCenter,
                currentLocation: _currentLocation,
                selectedPoiId: activePoi?.poiId,
                onPoiTap: (poiId) {
                  for (final poi in nearbyPois) {
                    if (poi.poiId != poiId) continue;
                    _selectPoi(poi);
                    return;
                  }
                },
              ),
            SafeArea(
              child: Padding(
                padding: const EdgeInsets.fromLTRB(22, 28, 22, 0),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Row(
                                mainAxisSize: MainAxisSize.min,
                                children: [
                                  Text(
                                    cityTitle,
                                    style: Theme.of(context)
                                        .textTheme
                                        .headlineSmall
                                        ?.copyWith(
                                          color: _jianInk,
                                          fontWeight: FontWeight.w900,
                                        ),
                                  ),
                                  const Gap(4),
                                  const Icon(Icons.keyboard_arrow_down_rounded),
                                ],
                              ),
                              Text(
                                mockExploreRegion.weather,
                                style: Theme.of(context).textTheme.titleSmall
                                    ?.copyWith(
                                      color: _jianMuted,
                                      fontWeight: FontWeight.w700,
                                    ),
                              ),
                            ],
                          ),
                        ),
                        IconButton(
                          tooltip: '搜索',
                          onPressed: _openSearch,
                          icon: const Icon(Icons.search_rounded),
                          color: _jianInk,
                          iconSize: 34,
                        ),
                        const Gap(8),
                        IconButton.filledTonal(
                          tooltip: '个人中心',
                          onPressed: () {
                            pushAppRoute<void>(
                              context,
                              AppRoutes.profile,
                              fallbackBuilder: (_) => const UserProfileScreen(),
                            );
                          },
                          icon: const Icon(Icons.person_outline_rounded),
                          style: IconButton.styleFrom(
                            backgroundColor: Colors.white.withValues(
                              alpha: 0.82,
                            ),
                            foregroundColor: _jianMuted,
                          ),
                        ),
                      ],
                    ),
                    const Gap(18),
                    SizedBox(
                      height: 48,
                      child: ListView.separated(
                        scrollDirection: Axis.horizontal,
                        itemCount: mockExploreRegion.filters.length,
                        separatorBuilder: (_, _) => const Gap(10),
                        itemBuilder: (context, index) {
                          final filter = mockExploreRegion.filters[index];
                          return _ExploreFilterChip(
                            label: filter,
                            icon: _filterIcon(filter),
                            selected: index == _selectedFilter,
                            onTap: () async {
                              setState(() {
                                _selectedFilter = index;
                                _selectedPoi = null;
                              });
                              await _loadNearby(_activeCenter);
                            },
                          );
                        },
                      ),
                    ),
                  ],
                ),
              ),
            ),
            Positioned(
              right: 22,
              bottom: floatingBottom,
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  IconButton.filled(
                    key: const Key('explore_recenter_button'),
                    tooltip: '回到当前位置',
                    onPressed: _isLocating ? null : _recenterToCurrentLocation,
                    icon: const Icon(Icons.center_focus_strong_rounded),
                    style: IconButton.styleFrom(
                      backgroundColor: _jianBlue,
                      foregroundColor: Colors.white,
                    ),
                  ),
                  const Gap(10),
                  IconButton.filled(
                    key: const Key('explore_locate_button'),
                    tooltip: '定位',
                    onPressed: _isLocating ? null : _locate,
                    icon: _isLocating
                        ? const SizedBox.square(
                            dimension: 18,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : const Icon(Icons.my_location_rounded),
                    style: IconButton.styleFrom(
                      backgroundColor: Colors.white,
                      foregroundColor: _jianBlue,
                    ),
                  ),
                ],
              ),
            ),
            Positioned(
              left: 22,
              bottom: floatingBottom,
              child: _ExploreZoomControls(
                onZoomIn: () => _zoomBy(_zoomStep),
                onZoomOut: () => _zoomBy(-_zoomStep),
              ),
            ),
            if (_locationStatus != null)
              Positioned(
                right: 22,
                bottom: floatingBottom + 56,
                child: _LocationStatusChip(label: _locationStatus!),
              ),
            NotificationListener<DraggableScrollableNotification>(
              onNotification: (notification) {
                if ((_sheetExtent - notification.extent).abs() > 0.005) {
                  setState(() => _sheetExtent = notification.extent);
                }
                return false;
              },
              child: _ExploreRegionSheet(
                region: mockExploreRegion,
                pois: nearbyPois,
                activePoi: activePoi,
                partial: nearbyState.partial,
                loading:
                    nearbyState.status == MapQueryStatus.loading &&
                    nearbyPois.isEmpty,
                refreshing:
                    nearbyState.status == MapQueryStatus.loading &&
                    nearbyPois.isNotEmpty,
                message: nearbyState.status == MapQueryStatus.error
                    ? nearbyState.message
                    : '',
                initialExtent: _sheetInitialExtent,
                onPoiSelected: _selectPoi,
              ),
            ),
          ],
        );
      },
    );
  }
}

bool _sameCoordinate(LatLng? a, LatLng b) {
  if (a == null) return false;
  return (a.latitude - b.latitude).abs() < 0.000001 &&
      (a.longitude - b.longitude).abs() < 0.000001;
}

class _ExploreZoomControls extends StatelessWidget {
  final VoidCallback onZoomIn;
  final VoidCallback onZoomOut;

  const _ExploreZoomControls({required this.onZoomIn, required this.onZoomOut});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(24),
        boxShadow: [
          BoxShadow(
            color: _jianBlue.withValues(alpha: 0.14),
            blurRadius: 18,
            offset: const Offset(0, 8),
          ),
        ],
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          IconButton(
            key: const Key('explore_zoom_in_button'),
            tooltip: '放大地图',
            onPressed: onZoomIn,
            icon: const Icon(Icons.add_rounded),
            color: _jianBlue,
          ),
          SizedBox(
            width: 28,
            child: Divider(
              height: 1,
              thickness: 1,
              color: _jianBlue.withValues(alpha: 0.12),
            ),
          ),
          IconButton(
            key: const Key('explore_zoom_out_button'),
            tooltip: '缩小地图',
            onPressed: onZoomOut,
            icon: const Icon(Icons.remove_rounded),
            color: _jianBlue,
          ),
        ],
      ),
    );
  }
}

class _LocationStatusChip extends StatelessWidget {
  final String label;

  const _LocationStatusChip({required this.label});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: Colors.white.withValues(alpha: 0.94),
        borderRadius: BorderRadius.circular(999),
        boxShadow: [
          BoxShadow(
            color: _jianInk.withValues(alpha: 0.10),
            blurRadius: 14,
            offset: const Offset(0, 6),
          ),
        ],
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(Icons.my_location_rounded, color: _jianBlue, size: 17),
            const Gap(6),
            ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 220),
              child: Text(
                label,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.labelLarge?.copyWith(
                  color: _jianInk,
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

class _ExploreFilterChip extends StatelessWidget {
  final String label;
  final IconData icon;
  final bool selected;
  final VoidCallback onTap;

  const _ExploreFilterChip({
    required this.label,
    required this.icon,
    required this.selected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return FilterChip(
      key: Key('explore_filter_$label'),
      selected: selected,
      showCheckmark: false,
      avatar: Icon(icon, size: 19),
      label: Text(label),
      onSelected: (_) => onTap(),
      backgroundColor: Colors.white.withValues(alpha: 0.92),
      selectedColor: const Color(0xffe3fbff),
      side: BorderSide(color: _jianBlue.withValues(alpha: 0.10)),
      shape: const StadiumBorder(),
      labelStyle: Theme.of(context).textTheme.titleSmall?.copyWith(
        color: _jianInk,
        fontWeight: FontWeight.w800,
      ),
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
    );
  }
}

class _ExploreRegionSheet extends StatelessWidget {
  final MockExploreRegion region;
  final List<PoiSearchResult> pois;
  final PoiSearchResult? activePoi;
  final bool partial;
  final bool loading;
  final bool refreshing;
  final String message;
  final double initialExtent;
  final ValueChanged<PoiSearchResult> onPoiSelected;

  const _ExploreRegionSheet({
    required this.region,
    required this.pois,
    this.activePoi,
    this.partial = false,
    this.loading = false,
    this.refreshing = false,
    this.message = '',
    required this.initialExtent,
    required this.onPoiSelected,
  });

  @override
  Widget build(BuildContext context) {
    final firstPlace = region.places.first;
    final poi = activePoi;
    final title = poi?.district.trim().isNotEmpty == true
        ? poi!.district
        : region.districtName;
    final summary = poi == null
        ? region.summary
        : '${poi.cityName} · ${poi.category.trim().isEmpty ? 'POI' : poi.category}'
              '${partial ? ' · 部分结果已展示' : ''}';
    final metricOne = poi?.source.toUpperCase() ?? firstPlace.planCount;
    final metricTwo = poi?.distanceMeters == null
        ? firstPlace.distance
        : '距离 ${(poi!.distanceMeters! / 1000).toStringAsFixed(1)}km';
    final description = poi?.subtitle ?? firstPlace.description;
    final fallbackImageAsset = poi == null
        ? firstPlace.assetPath
        : region.places.last.assetPath;
    final imageUrl = poi?.primaryPhotoUrl;
    final showMissingImagePlaceholder = poi != null;
    final placeName = poi?.name ?? firstPlace.name;
    return DraggableScrollableSheet(
      key: const Key('explore_poi_drawer'),
      minChildSize: 0.30,
      initialChildSize: initialExtent,
      maxChildSize: 0.82,
      snap: true,
      snapSizes: const [0.30, 0.36, 0.82],
      builder: (context, scrollController) {
        return DecoratedBox(
          decoration: BoxDecoration(
            color: Colors.white,
            borderRadius: const BorderRadius.vertical(top: Radius.circular(28)),
            boxShadow: [
              BoxShadow(
                color: _jianBlue.withValues(alpha: 0.13),
                blurRadius: 24,
                offset: const Offset(0, -8),
              ),
            ],
          ),
          child: SafeArea(
            top: false,
            child: ListView(
              key: const Key('explore_poi_drawer_scroll'),
              controller: scrollController,
              padding: const EdgeInsets.fromLTRB(22, 10, 22, 18),
              children: [
                Center(
                  child: Container(
                    width: 44,
                    height: 4,
                    decoration: BoxDecoration(
                      color: Colors.black12,
                      borderRadius: BorderRadius.circular(999),
                    ),
                  ),
                ),
                const Gap(26),
                Row(
                  crossAxisAlignment: CrossAxisAlignment.center,
                  children: [
                    Expanded(
                      child: Text(
                        title,
                        style: Theme.of(context).textTheme.headlineMedium
                            ?.copyWith(
                              color: _jianInk,
                              fontWeight: FontWeight.w900,
                            ),
                      ),
                    ),
                    if (refreshing)
                      const SizedBox.square(
                        dimension: 18,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      ),
                  ],
                ),
                const Gap(18),
                if (loading)
                  const Padding(
                    padding: EdgeInsets.symmetric(vertical: 12),
                    child: Center(child: CircularProgressIndicator()),
                  )
                else
                  Text(
                    message.trim().isNotEmpty ? message : summary,
                    style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                      color: _jianInk.withValues(alpha: 0.86),
                      height: 1.45,
                    ),
                  ),
                const Gap(18),
                const Divider(height: 1),
                const Gap(16),
                _ExploreActivePoiCard(
                  fallbackImageAsset: fallbackImageAsset,
                  imageUrl: imageUrl,
                  showMissingImagePlaceholder: showMissingImagePlaceholder,
                  placeName: placeName,
                  metricOne: metricOne,
                  metricTwo: metricTwo,
                  description: description,
                ),
                const Gap(22),
                _ExploreNearbyPoiSection(
                  pois: pois,
                  activePoiId: activePoi?.poiId,
                  loading: loading,
                  message: message,
                  onPoiSelected: onPoiSelected,
                ),
              ],
            ),
          ),
        );
      },
    );
  }
}

class _ExploreActivePoiCard extends StatelessWidget {
  final String fallbackImageAsset;
  final String? imageUrl;
  final bool showMissingImagePlaceholder;
  final String placeName;
  final String metricOne;
  final String metricTwo;
  final String description;

  const _ExploreActivePoiCard({
    required this.fallbackImageAsset,
    this.imageUrl,
    this.showMissingImagePlaceholder = false,
    required this.placeName,
    required this.metricOne,
    required this.metricTwo,
    required this.description,
  });

  @override
  Widget build(BuildContext context) {
    return Row(
      key: const Key('explore_active_poi_card'),
      children: [
        _ExplorePoiImage(
          imageUrl: imageUrl,
          fallbackImageAsset: fallbackImageAsset,
          showMissingImagePlaceholder: showMissingImagePlaceholder,
          semanticLabel: placeName,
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
                      placeName,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.titleLarge?.copyWith(
                        color: _jianInk,
                        fontWeight: FontWeight.w900,
                      ),
                    ),
                  ),
                  IconButton(
                    key: const Key('add_explore_place_button'),
                    tooltip: '添加地点',
                    onPressed: () {},
                    icon: const Icon(Icons.add_rounded),
                    color: _jianBlue,
                  ),
                ],
              ),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [
                  _SmallMetric(label: metricOne),
                  _SmallMetric(label: metricTwo),
                ],
              ),
              const Gap(8),
              Text(
                description,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                  color: _jianMuted,
                  height: 1.35,
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }
}

class _ExplorePoiImage extends StatelessWidget {
  final String? imageUrl;
  final String fallbackImageAsset;
  final bool showMissingImagePlaceholder;
  final String semanticLabel;

  const _ExplorePoiImage({
    this.imageUrl,
    required this.fallbackImageAsset,
    this.showMissingImagePlaceholder = false,
    required this.semanticLabel,
  });

  @override
  Widget build(BuildContext context) {
    final url = imageUrl?.trim() ?? '';
    return ClipRRect(
      borderRadius: BorderRadius.circular(12),
      child: SizedBox(
        width: 88,
        height: 88,
        child: url.isEmpty
            ? _fallbackImageOrPlaceholder(context)
            : Image.network(
                url,
                fit: BoxFit.cover,
                semanticLabel: semanticLabel,
                loadingBuilder: (context, child, loadingProgress) {
                  if (loadingProgress == null) {
                    return child;
                  }
                  return DecoratedBox(
                    decoration: const BoxDecoration(color: _jianSurface),
                    child: Center(
                      child: SizedBox.square(
                        dimension: 18,
                        child: CircularProgressIndicator(
                          strokeWidth: 2,
                          value: loadingProgress.expectedTotalBytes == null
                              ? null
                              : loadingProgress.cumulativeBytesLoaded /
                                    loadingProgress.expectedTotalBytes!,
                        ),
                      ),
                    ),
                  );
                },
                errorBuilder: (context, _, _) =>
                    _fallbackImageOrPlaceholder(context),
              ),
      ),
    );
  }

  Widget _fallbackImageOrPlaceholder(BuildContext context) {
    if (showMissingImagePlaceholder) {
      return _missingImagePlaceholder(context);
    }
    return _fallbackImage();
  }

  Widget _missingImagePlaceholder(BuildContext context) {
    return DecoratedBox(
      key: const Key('explore_poi_no_image_placeholder'),
      decoration: BoxDecoration(
        color: _jianSurface,
        border: Border.all(color: _jianBlue.withValues(alpha: 0.12)),
      ),
      child: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(
              Icons.image_not_supported_rounded,
              size: 24,
              color: _jianMuted.withValues(alpha: 0.78),
            ),
            const Gap(4),
            Text(
              '暂无图片',
              maxLines: 1,
              style: Theme.of(context).textTheme.labelSmall?.copyWith(
                color: _jianMuted,
                fontWeight: FontWeight.w800,
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _fallbackImage() {
    return Image.asset(
      fallbackImageAsset,
      fit: BoxFit.cover,
      semanticLabel: semanticLabel,
    );
  }
}

class _ExploreNearbyPoiSection extends StatelessWidget {
  final List<PoiSearchResult> pois;
  final String? activePoiId;
  final bool loading;
  final String message;
  final ValueChanged<PoiSearchResult> onPoiSelected;

  const _ExploreNearbyPoiSection({
    required this.pois,
    required this.activePoiId,
    required this.loading,
    required this.message,
    required this.onPoiSelected,
  });

  @override
  Widget build(BuildContext context) {
    if (loading) {
      return const SizedBox.shrink();
    }

    if (pois.isEmpty) {
      final label = message.trim().isNotEmpty ? message : '附近暂时没有匹配地点。';
      return Padding(
        padding: const EdgeInsets.only(top: 4, bottom: 12),
        child: Text(
          label,
          style: Theme.of(
            context,
          ).textTheme.bodyMedium?.copyWith(color: _jianMuted),
        ),
      );
    }

    return Column(
      key: const Key('explore_nearby_poi_list'),
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          '附近地点',
          style: Theme.of(context).textTheme.titleMedium?.copyWith(
            color: _jianInk,
            fontWeight: FontWeight.w900,
          ),
        ),
        const Gap(10),
        for (var index = 0; index < pois.length; index++) ...[
          _ExploreNearbyPoiTile(
            poi: pois[index],
            selected: pois[index].poiId == activePoiId,
            onTap: () => onPoiSelected(pois[index]),
          ),
          if (index != pois.length - 1) const Divider(height: 1),
        ],
      ],
    );
  }
}

class _ExploreNearbyPoiTile extends StatelessWidget {
  final PoiSearchResult poi;
  final bool selected;
  final VoidCallback onTap;

  const _ExploreNearbyPoiTile({
    required this.poi,
    required this.selected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final category = poi.category.trim().isEmpty ? 'POI' : poi.category;
    final distance = poi.distanceMeters == null
        ? poi.cityName
        : '${(poi.distanceMeters! / 1000).toStringAsFixed(1)}km';
    return Material(
      color: Colors.transparent,
      child: InkWell(
        key: Key('explore_poi_${poi.poiId}'),
        borderRadius: BorderRadius.circular(16),
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 12),
          child: Row(
            children: [
              CircleAvatar(
                radius: 20,
                backgroundColor: selected
                    ? _jianBlue.withValues(alpha: 0.13)
                    : _jianSurface,
                foregroundColor: selected ? _jianBlue : _jianMuted,
                child: Icon(mapIconForCategory(poi.category), size: 21),
              ),
              const Gap(12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Expanded(
                          child: Text(
                            poi.name,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: Theme.of(context).textTheme.titleMedium
                                ?.copyWith(
                                  color: _jianInk,
                                  fontWeight: FontWeight.w900,
                                ),
                          ),
                        ),
                        if (selected)
                          const Icon(
                            Icons.check_circle_rounded,
                            color: _jianBlue,
                            size: 18,
                          ),
                      ],
                    ),
                    const Gap(5),
                    Text(
                      poi.address.trim().isEmpty ? poi.cityName : poi.address,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(
                        context,
                      ).textTheme.bodyMedium?.copyWith(color: _jianMuted),
                    ),
                  ],
                ),
              ),
              const Gap(12),
              ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 92),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: [
                    Text(
                      category,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      textAlign: TextAlign.end,
                      style: Theme.of(context).textTheme.labelLarge?.copyWith(
                        color: _jianBlue,
                        fontWeight: FontWeight.w800,
                      ),
                    ),
                    const Gap(5),
                    Text(
                      distance,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      textAlign: TextAlign.end,
                      style: Theme.of(
                        context,
                      ).textTheme.labelMedium?.copyWith(color: _jianMuted),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _SmallMetric extends StatelessWidget {
  final String label;

  const _SmallMetric({required this.label});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: const Color(0xfff1f1f1),
        borderRadius: BorderRadius.circular(8),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
        child: Text(
          label,
          style: Theme.of(context).textTheme.labelLarge?.copyWith(
            color: _jianMuted,
            fontWeight: FontWeight.w700,
          ),
        ),
      ),
    );
  }
}

class TripBottomNavigation extends StatelessWidget {
  final int selectedIndex;
  final ValueChanged<int> onTabSelected;

  const TripBottomNavigation({
    super.key,
    required this.selectedIndex,
    required this.onTabSelected,
  });

  @override
  Widget build(BuildContext context) {
    return ColoredBox(
      color: Colors.white,
      child: SafeArea(
        top: false,
        child: SizedBox(
          height: 86,
          child: Row(
            children: [
              Expanded(
                child: _BottomNavItem(
                  label: '行程',
                  icon: Icons.work_rounded,
                  selected: selectedIndex == 0,
                  onTap: () => onTabSelected(0),
                ),
              ),
              Expanded(
                child: _BottomNavItem(
                  label: '车票',
                  icon: Icons.confirmation_number_rounded,
                  selected: selectedIndex == 1,
                  onTap: () => onTabSelected(1),
                ),
              ),
              Expanded(
                child: _BottomNavItem(
                  label: '探索',
                  icon: Icons.explore_rounded,
                  selected: selectedIndex == 2,
                  onTap: () => onTabSelected(2),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _BottomNavItem extends StatelessWidget {
  final String label;
  final IconData icon;
  final bool selected;
  final VoidCallback onTap;

  const _BottomNavItem({
    required this.label,
    required this.icon,
    required this.selected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final color = selected ? _jianBlue : _jianMuted.withValues(alpha: 0.55);
    return InkWell(
      onTap: onTap,
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Icon(icon, color: color, size: 31),
          const Gap(4),
          Text(
            label,
            style: Theme.of(context).textTheme.titleSmall?.copyWith(
              color: color,
              fontWeight: FontWeight.w900,
            ),
          ),
        ],
      ),
    );
  }
}

class _JianTripLogo extends StatelessWidget {
  final double size;

  const _JianTripLogo({required this.size});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(14),
        boxShadow: [
          BoxShadow(
            color: _jianBlue.withValues(alpha: 0.20),
            blurRadius: 14,
            offset: const Offset(0, 6),
          ),
        ],
      ),
      child: ClipRRect(
        borderRadius: BorderRadius.circular(14),
        child: Image.asset(
          _jianIconAsset,
          width: size,
          height: size,
          fit: BoxFit.cover,
          semanticLabel: '简旅图标',
          errorBuilder: (context, error, stackTrace) {
            return Container(
              width: size,
              height: size,
              color: _jianBlue,
              alignment: Alignment.center,
              child: const Icon(Icons.route_rounded, color: Colors.white),
            );
          },
        ),
      ),
    );
  }
}

IconData _filterIcon(String label) {
  return switch (label) {
    '景点' => Icons.park_rounded,
    '美食' => Icons.restaurant_rounded,
    '饮品' => Icons.local_cafe_rounded,
    '购物' => Icons.shopping_bag_rounded,
    '住宿' => Icons.hotel_rounded,
    _ => Icons.place_rounded,
  };
}
