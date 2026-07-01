import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/router/navigation.dart';
import 'package:f_1ztrip/screens/async_plan_screen.dart';
import 'package:f_1ztrip/screens/async_plan_result_screen.dart';
import 'package:f_1ztrip/services/api_service.dart';
import 'package:f_1ztrip/utils/date_format.dart';
import 'package:f_1ztrip/widgets/app_toast.dart';
import 'package:f_1ztrip/widgets/jian_design.dart';
import 'package:f_1ztrip/widgets/travel_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:gap/gap.dart';

class ItineraryListScreen extends ConsumerStatefulWidget {
  const ItineraryListScreen({super.key});

  @override
  ConsumerState<ItineraryListScreen> createState() =>
      _ItineraryListScreenState();
}

class _ItineraryListScreenState extends ConsumerState<ItineraryListScreen> {
  bool _loading = true;
  int _selectedTab = 0;
  List<AsyncTask> _tasks = const [];

  static const _tabs = ['全部', '即将出发', '进行中', '已完成'];

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _loadTasks());
  }

  Future<void> _loadTasks() async {
    setState(() => _loading = true);
    try {
      final result = await ref.read(apiServiceProvider).listAsyncTasks(pageSize: 50);
      if (!mounted) return;
      setState(() => _tasks = result.tasks);
    } catch (e, stackTrace) {
      if (!mounted) return;
      final error = AppError.from(
        e,
        area: 'ITINERARY-LIST',
        stackTrace: stackTrace,
        fallbackTitle: '行程加载失败',
        fallbackMessage: '暂时无法加载 AI 规划历史。',
      );
      logAppError(error);
      showErrorToast(context, error);
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  List<AsyncTask> get _filteredTasks {
    if (_selectedTab == 0) return _tasks;
    if (_selectedTab == 1) {
      return _tasks.where((task) => task.status == 'pending').toList();
    }
    if (_selectedTab == 2) {
      return _tasks.where((task) => task.status == 'running').toList();
    }
    return _tasks.where((task) => task.status == 'succeeded').toList();
  }

  AsyncTask? get _heroTask {
    for (final status in ['running', 'pending', 'succeeded']) {
      final match = _tasks.where((task) => task.status == status);
      if (match.isNotEmpty) return match.first;
    }
    return null;
  }

  void _openTask(AsyncTask task) {
    pushAppRoute<void>(
      context,
      AppRoutes.asyncPlanResult,
      extra: AsyncPlanResultRouteExtra(asyncId: task.asyncId, title: task.title),
      fallbackBuilder: (_) =>
          AsyncPlanResultScreen(asyncId: task.asyncId, title: task.title),
    );
  }

  @override
  Widget build(BuildContext context) {
    final heroTask = _heroTask;
    return Scaffold(
      backgroundColor: JianPalette.canvas,
      body: JianGradientShell(
        height: 250,
        child: SafeArea(
          child: RefreshIndicator(
            onRefresh: _loadTasks,
            child: ListView(
              key: const Key('itinerary_list_scroll'),
              padding: const EdgeInsets.fromLTRB(18, 20, 18, 120),
              children: [
                Row(
                  children: [
                    Text(
                      '行程',
                      style: Theme.of(context).textTheme.displaySmall?.copyWith(
                        color: Colors.white,
                        fontWeight: FontWeight.w900,
                      ),
                    ),
                    const Spacer(),
                    OutlinedButton.icon(
                      onPressed: () => pushAppRoute<void>(
                        context,
                        AppRoutes.asyncPlan,
                        fallbackBuilder: (_) => const AsyncPlanScreen(),
                      ),
                      style: OutlinedButton.styleFrom(
                        foregroundColor: Colors.white,
                        side: BorderSide(color: Colors.white.withValues(alpha: 0.7)),
                        shape: const StadiumBorder(),
                      ),
                      icon: const Icon(Icons.add_rounded),
                      label: const Text('新建行程'),
                    ),
                  ],
                ),
                const Gap(20),
                JianSectionCard(
                  padding: const EdgeInsets.all(10),
                  child: Row(
                    children: [
                      for (var i = 0; i < _tabs.length; i++)
                        Expanded(
                          child: GestureDetector(
                            onTap: () => setState(() => _selectedTab = i),
                            child: AnimatedContainer(
                              duration: const Duration(milliseconds: 180),
                              padding: const EdgeInsets.symmetric(vertical: 14),
                              decoration: BoxDecoration(
                                color: _selectedTab == i
                                    ? JianPalette.sky
                                    : Colors.transparent,
                                borderRadius: BorderRadius.circular(22),
                              ),
                              child: Text(
                                _tabs[i],
                                textAlign: TextAlign.center,
                                style: Theme.of(context).textTheme.titleMedium?.copyWith(
                                  color: _selectedTab == i
                                      ? Colors.white
                                      : JianPalette.ink,
                                  fontWeight: FontWeight.w800,
                                ),
                              ),
                            ),
                          ),
                        ),
                    ],
                  ),
                ),
                const Gap(18),
                JianSectionCard(
                  padding: const EdgeInsets.fromLTRB(16, 16, 16, 14),
                  child: Row(
                    children: [
                      Container(
                        width: 56,
                        height: 56,
                        decoration: BoxDecoration(
                          gradient: jianHeroGradient,
                          borderRadius: BorderRadius.circular(18),
                        ),
                        child: const Icon(Icons.auto_awesome_rounded, color: Colors.white),
                      ),
                      const Gap(14),
                      const Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              'AI 帮你优化行程',
                              style: TextStyle(
                                color: JianPalette.ink,
                                fontSize: 18,
                                fontWeight: FontWeight.w900,
                              ),
                            ),
                            Gap(6),
                            Text(
                              '智能调整路线，推荐景点与餐厅',
                              style: TextStyle(color: JianPalette.muted),
                            ),
                          ],
                        ),
                      ),
                      JianPrimaryButton(
                        label: '去优化',
                        onPressed: null,
                        padding: EdgeInsets.symmetric(horizontal: 16, vertical: 12),
                      ),
                    ],
                  ),
                ),
                const Gap(20),
                if (_loading)
                  const Padding(
                    padding: EdgeInsets.only(top: 60),
                    child: Center(child: CircularProgressIndicator()),
                  )
                else ...[
                  if (heroTask != null)
                    _UpcomingItineraryCard(
                      task: heroTask,
                      onTap: () => _openTask(heroTask),
                    )
                  else
                    const _EmptyItineraryState(),
                  const Gap(18),
                  JianSectionCard(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: const [
                        Text(
                          '行程概览（6月1日 周日）',
                          style: TextStyle(
                            color: JianPalette.ink,
                            fontSize: 18,
                            fontWeight: FontWeight.w900,
                          ),
                        ),
                        Gap(18),
                        _ScheduleOverview(),
                      ],
                    ),
                  ),
                  const Gap(18),
                  JianSectionHeader(title: '我的行程', actionLabel: '查看全部'),
                  const Gap(12),
                  if (_filteredTasks.isEmpty)
                    const JianSectionCard(
                      child: Padding(
                        padding: EdgeInsets.symmetric(vertical: 12),
                        child: Text(
                          '当前分组还没有可展示的任务，先去创建一条 AI 行程吧。',
                          style: TextStyle(color: JianPalette.muted, height: 1.5),
                        ),
                      ),
                    )
                  else
                    for (final task in _filteredTasks.take(3)) ...[
                      _HistoryTripCard(task: task, onTap: () => _openTask(task)),
                      const Gap(12),
                    ],
                  const Gap(8),
                  Row(
                    children: const [
                      Expanded(
                        child: _ActionMetricCard(
                          iconAsset: 'assets/icon/3d_clips/picture.png',
                          title: '待办事项',
                          count: '3',
                          detail: '项待处理',
                        ),
                      ),
                      Gap(12),
                      Expanded(
                        child: _ActionMetricCard(
                          iconAsset: 'assets/icon/3d_clips/bag.png',
                          title: '行前清单',
                          count: '12',
                          detail: '项未完成',
                        ),
                      ),
                      Gap(12),
                      Expanded(
                        child: _ActionMetricCard(
                          iconAsset: 'assets/icon/3d_clips/credit-card.png',
                          title: '票务提醒',
                          count: '2',
                          detail: '条即将提醒',
                        ),
                      ),
                    ],
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _UpcomingItineraryCard extends StatelessWidget {
  final AsyncTask task;
  final VoidCallback onTap;

  const _UpcomingItineraryCard({required this.task, required this.onTap});

  @override
  Widget build(BuildContext context) {
    final title = task.title?.trim().isNotEmpty == true ? task.title!.trim() : '杭州 4日游';
    return JianSectionCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            '即将出发',
            style: TextStyle(
              color: JianPalette.ink,
              fontSize: 18,
              fontWeight: FontWeight.w900,
            ),
          ),
          const Gap(14),
          Row(
            children: [
              SizedBox(
                width: 176,
                height: 176,
                child: ClipRRect(
                  borderRadius: BorderRadius.circular(24),
                  child: const TravelPhotoImage(
                    photo: TravelPhotos.westLake,
                    height: 176,
                    borderRadius: 24,
                  ),
                ),
              ),
              const Gap(16),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    const JianBadge(label: '热门推荐'),
                    const Gap(12),
                    Text(
                      title,
                      style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                        color: JianPalette.ink,
                        fontWeight: FontWeight.w900,
                      ),
                    ),
                    const Gap(10),
                    Text(
                      formatDisplayDateTime(task.updatedAt) ?? '6月1日（周日） - 6月4日（周三）',
                      style: Theme.of(context).textTheme.titleSmall?.copyWith(
                        color: JianPalette.muted,
                      ),
                    ),
                    const Gap(12),
                    const Row(
                      children: [
                        Icon(Icons.wb_sunny_outlined, color: JianPalette.sky, size: 18),
                        Gap(8),
                        Text(
                          '24~31℃ 多云转晴',
                          style: TextStyle(color: JianPalette.muted, fontSize: 15),
                        ),
                      ],
                    ),
                    const Gap(12),
                    const Row(
                      children: [
                        CircleAvatar(radius: 16, backgroundImage: AssetImage('assets/images/plane_window.jpg')),
                        SizedBox(width: 8),
                        CircleAvatar(radius: 16, backgroundImage: AssetImage('assets/images/hotel_room.jpg')),
                        SizedBox(width: 8),
                        CircleAvatar(radius: 16, backgroundImage: AssetImage('assets/images/west_lake_hangzhou.jpg')),
                        SizedBox(width: 8),
                        Expanded(
                          child: Text(
                            '与 3 位好友同行',
                            style: TextStyle(color: JianPalette.muted, fontSize: 15),
                          ),
                        ),
                      ],
                    ),
                    const Gap(14),
                    JianPrimaryButton(
                      label: '查看详情',
                      onPressed: onTap,
                      padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 14),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _ScheduleOverview extends StatelessWidget {
  const _ScheduleOverview();

  @override
  Widget build(BuildContext context) {
    final items = const [
      ('09:30', Icons.flight_takeoff_rounded, '上海虹桥机场', '出发'),
      ('11:30', Icons.location_on_outlined, '杭州萧山机场', '到达'),
      ('13:00', Icons.directions_car_rounded, '入住酒店', '西湖区'),
      ('15:00', Icons.terrain_rounded, '西湖景区', '游览'),
    ];
    return Row(
      children: [
        for (var i = 0; i < items.length; i++) ...[
          if (i > 0)
            const Expanded(
              child: Divider(
                color: JianPalette.line,
                thickness: 2,
                endIndent: 10,
                indent: 10,
              ),
            ),
          Column(
            children: [
              Text(
                items[i].$1,
                style: Theme.of(context).textTheme.titleSmall?.copyWith(
                  color: JianPalette.muted,
                ),
              ),
              const Gap(10),
              Icon(items[i].$2, color: JianPalette.muted),
              const Gap(8),
              Text(
                items[i].$3,
                style: Theme.of(context).textTheme.titleSmall?.copyWith(
                  color: JianPalette.ink,
                  fontWeight: FontWeight.w700,
                ),
              ),
              const Gap(4),
              Text(
                items[i].$4,
                style: Theme.of(context).textTheme.bodySmall?.copyWith(
                  color: JianPalette.muted,
                ),
              ),
            ],
          ),
        ],
      ],
    );
  }
}

class _HistoryTripCard extends StatelessWidget {
  final AsyncTask task;
  final VoidCallback onTap;

  const _HistoryTripCard({required this.task, required this.onTap});

  @override
  Widget build(BuildContext context) {
    final title = task.title?.trim().isNotEmpty == true ? task.title!.trim() : 'AI 旅行规划';
    final status = switch (task.status) {
      'running' => '进行中',
      'pending' => '即将出发',
      'succeeded' => '已完成',
      _ => '草稿',
    };
    return Material(
      color: Colors.white,
      borderRadius: BorderRadius.circular(28),
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(28),
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Row(
            children: [
              ClipRRect(
                borderRadius: BorderRadius.circular(18),
                child: Image.asset(
                  task.status == 'succeeded'
                      ? 'assets/images/plane_window.jpg'
                      : 'assets/images/west_lake_hangzhou.jpg',
                  width: 116,
                  height: 92,
                  fit: BoxFit.cover,
                ),
              ),
              const Gap(14),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    JianBadge(label: status),
                    const Gap(8),
                    Text(
                      title,
                      style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                        color: JianPalette.ink,
                        fontWeight: FontWeight.w900,
                      ),
                    ),
                    const Gap(6),
                    Text(
                      formatDisplayDateTime(task.updatedAt) ?? '暂无更新时间',
                      style: Theme.of(context).textTheme.titleSmall?.copyWith(
                        color: JianPalette.muted,
                      ),
                    ),
                    const Gap(6),
                    Text(
                      task.prompt?.trim().isNotEmpty == true
                          ? task.prompt!.trim()
                          : '继续查看 AI 规划路线、景点和出行安排。',
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                        color: JianPalette.muted,
                      ),
                    ),
                  ],
                ),
              ),
              const Icon(Icons.chevron_right_rounded, color: JianPalette.muted),
            ],
          ),
        ),
      ),
    );
  }
}

class _ActionMetricCard extends StatelessWidget {
  final String iconAsset;
  final String title;
  final String count;
  final String detail;

  const _ActionMetricCard({
    required this.iconAsset,
    required this.title,
    required this.count,
    required this.detail,
  });

  @override
  Widget build(BuildContext context) {
    return JianSectionCard(
      padding: const EdgeInsets.all(14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Image.asset(iconAsset, width: 40, height: 40),
          const Gap(10),
          Text(
            title,
            style: Theme.of(context).textTheme.titleMedium?.copyWith(
              color: JianPalette.ink,
              fontWeight: FontWeight.w800,
            ),
          ),
          const Gap(8),
          RichText(
            text: TextSpan(
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                color: JianPalette.muted,
              ),
              children: [
                TextSpan(
                  text: count,
                  style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                    color: JianPalette.sky,
                    fontWeight: FontWeight.w900,
                  ),
                ),
                TextSpan(text: ' $detail'),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _EmptyItineraryState extends StatelessWidget {
  const _EmptyItineraryState();

  @override
  Widget build(BuildContext context) {
    return JianSectionCard(
      child: Column(
        children: [
          Image.asset('assets/icon/3d_clips/map.png', width: 64, height: 64),
          const Gap(14),
          Text(
            '还没有规划历史',
            style: Theme.of(context).textTheme.headlineSmall?.copyWith(
              color: JianPalette.ink,
              fontWeight: FontWeight.w900,
            ),
          ),
          const Gap(8),
          const Text(
            '从首页或搜索页创建一个 AI 行程后，会在这里看到。',
            textAlign: TextAlign.center,
            style: TextStyle(color: JianPalette.muted, height: 1.5),
          ),
        ],
      ),
    );
  }
}
