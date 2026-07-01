import 'dart:async';

import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/models/async_plan_presentation.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/services/api_service.dart';
import 'package:f_1ztrip/utils/china_city_coords.dart';
import 'package:f_1ztrip/utils/date_format.dart';
import 'package:f_1ztrip/widgets/app_toast.dart';
import 'package:f_1ztrip/widgets/jian_design.dart';
import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:gap/gap.dart';
import 'package:latlong2/latlong.dart';

const _mapTileUrl =
    'https://basemaps.cartocdn.com/light_all/{z}/{x}/{y}{r}.png';

class AsyncPlanResultScreen extends ConsumerStatefulWidget {
  final String asyncId;
  final String? title;

  const AsyncPlanResultScreen({super.key, required this.asyncId, this.title});

  @override
  ConsumerState<AsyncPlanResultScreen> createState() =>
      _AsyncPlanResultScreenState();
}

class _AsyncPlanResultScreenState extends ConsumerState<AsyncPlanResultScreen> {
  Timer? _pollTimer;
  AsyncTask? _task;
  bool _isLoading = true;
  bool _isQuerying = false;
  String? _errorMessage;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _fetchTask());
  }

  @override
  void dispose() {
    _pollTimer?.cancel();
    super.dispose();
  }

  Future<void> _fetchTask() async {
    if (_isQuerying) return;
    setState(() {
      _isQuerying = true;
      _errorMessage = null;
    });
    try {
      final task = await ref.read(apiServiceProvider).getAsyncTask(widget.asyncId);
      if (!mounted) return;
      setState(() {
        _task = task;
        _isLoading = false;
      });
      if (task.isRunning) {
        _startPolling();
      } else {
        _pollTimer?.cancel();
        _pollTimer = null;
      }
    } catch (e, stackTrace) {
      if (!mounted) return;
      final error = AppError.from(
        e,
        area: 'ASYNC-RESULT',
        stackTrace: stackTrace,
        fallbackTitle: '规划详情加载失败',
        fallbackMessage: '暂时无法读取规划结果，请稍后重试。',
      );
      logAppError(error);
      showErrorToast(context, error);
      setState(() {
        _isLoading = false;
        _errorMessage = error.message;
      });
    } finally {
      if (mounted) setState(() => _isQuerying = false);
    }
  }

  void _startPolling() {
    if (_pollTimer?.isActive == true) return;
    _pollTimer = Timer.periodic(
      const Duration(seconds: 10),
      (_) => _fetchTask(),
    );
  }

  @override
  Widget build(BuildContext context) {
    final task = _task;
    final presentation = task == null ? null : AsyncPlanPresentation.fromTask(task);
    return Scaffold(
      backgroundColor: JianPalette.canvas,
      body: _isLoading
          ? const Center(child: CircularProgressIndicator())
          : _errorMessage != null
              ? _ResultErrorState(message: _errorMessage!, onRetry: _fetchTask)
              : presentation == null || task == null
                  ? _ResultErrorState(
                      message: '还没有可展示的规划结果。',
                      onRetry: _fetchTask,
                    )
                  : _ResultContent(
                      task: task,
                      presentation: presentation,
                      screenTitle: widget.title,
                      isRefreshing: _isQuerying,
                      onRetry: _fetchTask,
                    ),
    );
  }
}

class _ResultContent extends StatelessWidget {
  final AsyncTask task;
  final AsyncPlanPresentation presentation;
  final String? screenTitle;
  final bool isRefreshing;
  final Future<void> Function() onRetry;

  const _ResultContent({
    required this.task,
    required this.presentation,
    required this.screenTitle,
    required this.isRefreshing,
    required this.onRetry,
  });

  @override
  Widget build(BuildContext context) {
    final progress = switch (task.status) {
      'succeeded' => 1.0,
      'running' => 0.6,
      'pending' => 0.25,
      _ => 0.15,
    };
    return Stack(
      children: [
        CustomScrollView(
          slivers: [
            SliverAppBar(
              pinned: true,
              expandedHeight: 310,
              backgroundColor: JianPalette.canvas,
              surfaceTintColor: Colors.transparent,
              leading: _HeroIconButton(
                icon: Icons.arrow_back_ios_new_rounded,
                onTap: () => Navigator.of(context).maybePop(),
              ),
              actions: [
                _HeroIconButton(icon: Icons.ios_share_rounded, onTap: () {}),
                const Gap(8),
              ],
              flexibleSpace: FlexibleSpaceBar(
                background: Stack(
                  fit: StackFit.expand,
                  children: [
                    Image.asset(
                      'assets/images/west_lake_hangzhou.jpg',
                      fit: BoxFit.cover,
                    ),
                    DecoratedBox(
                      decoration: BoxDecoration(
                        gradient: LinearGradient(
                          begin: Alignment.topCenter,
                          end: Alignment.bottomCenter,
                          colors: [
                            Colors.transparent,
                            Colors.black.withValues(alpha: 0.18),
                            JianPalette.canvas,
                          ],
                        ),
                      ),
                    ),
                    Positioned(
                      left: 22,
                      right: 22,
                      top: MediaQuery.paddingOf(context).top + 72,
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            widgetTitle,
                            style: Theme.of(context).textTheme.displaySmall?.copyWith(
                              color: Colors.white,
                              fontWeight: FontWeight.w900,
                            ),
                          ),
                          const Gap(14),
                          _HeroMetaLine(
                            icon: Icons.calendar_month_rounded,
                            text: formatDisplayDateTime(task.updatedAt) ?? '6月1日 - 6月4日（共4天3晚）',
                          ),
                          const Gap(10),
                          const _HeroMetaLine(
                            icon: Icons.wb_sunny_outlined,
                            text: '杭州 20~28℃  多云转晴',
                          ),
                          const Gap(10),
                          const _HeroMetaLine(
                            icon: Icons.person_outline_rounded,
                            text: '出行人数：2人',
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),
            SliverToBoxAdapter(
              child: Transform.translate(
                offset: const Offset(0, -24),
                child: Padding(
                  padding: const EdgeInsets.fromLTRB(18, 0, 18, 120),
                  child: Column(
                    children: [
                      JianSectionCard(
                        child: Row(
                          children: [
                            Expanded(
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    '行程完成度',
                                    style: Theme.of(context).textTheme.titleLarge?.copyWith(
                                      color: JianPalette.sky,
                                      fontWeight: FontWeight.w800,
                                    ),
                                  ),
                                  const Gap(12),
                                  ClipRRect(
                                    borderRadius: BorderRadius.circular(999),
                                    child: LinearProgressIndicator(
                                      value: progress,
                                      minHeight: 10,
                                      backgroundColor: JianPalette.line,
                                      valueColor: const AlwaysStoppedAnimation(
                                        JianPalette.cyan,
                                      ),
                                    ),
                                  ),
                                ],
                              ),
                            ),
                            const Gap(12),
                            Text(
                              '${(progress * 100).round()}%',
                              style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                                color: JianPalette.sky,
                                fontWeight: FontWeight.w900,
                              ),
                            ),
                          ],
                        ),
                      ),
                      const Gap(18),
                      if (presentation.notices.isNotEmpty)
                        JianSectionCard(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              const Text(
                                'AI 行程优化建议',
                                style: TextStyle(
                                  color: JianPalette.sky,
                                  fontSize: 18,
                                  fontWeight: FontWeight.w900,
                                ),
                              ),
                              const Gap(12),
                              for (final notice in presentation.notices.take(3)) ...[
                                _NoticeTile(notice: notice),
                                const Gap(10),
                              ],
                            ],
                          ),
                        ),
                      if (presentation.notices.isNotEmpty) const Gap(18),
                      JianSectionCard(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            _DayTabs(sections: presentation.sections),
                            const Gap(18),
                            if (presentation.sections.isEmpty)
                              _EmptySections(task: task)
                            else
                              for (final section in presentation.sections)
                                _TimelineSectionCard(section: section),
                          ],
                        ),
                      ),
                      const Gap(18),
                      if (presentation.ticketOptions.isNotEmpty)
                        JianSectionCard(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              const JianSectionHeader(title: '预订信息', actionLabel: '查看全部订单'),
                              const Gap(14),
                              _ResultMapSection(options: presentation.ticketOptions),
                              const Gap(14),
                              SizedBox(
                                height: 198,
                                child: ListView.separated(
                                  scrollDirection: Axis.horizontal,
                                  itemCount: presentation.ticketOptions.length,
                                  separatorBuilder: (_, _) => const Gap(12),
                                  itemBuilder: (context, index) => SizedBox(
                                    width: 290,
                                    child: _TicketOptionCard(
                                      option: presentation.ticketOptions[index],
                                    ),
                                  ),
                                ),
                              ),
                            ],
                          ),
                        ),
                      const Gap(18),
                      JianSectionCard(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Row(
                              children: [
                                Text(
                                  '规划摘要',
                                  style: Theme.of(context).textTheme.titleLarge?.copyWith(
                                    color: JianPalette.ink,
                                    fontWeight: FontWeight.w900,
                                  ),
                                ),
                                const Spacer(),
                                if (isRefreshing)
                                  const SizedBox(
                                    width: 18,
                                    height: 18,
                                    child: CircularProgressIndicator(strokeWidth: 2),
                                  )
                                else
                                  IconButton(
                                    onPressed: onRetry,
                                    icon: const Icon(Icons.refresh_rounded),
                                  ),
                              ],
                            ),
                            const Gap(12),
                            Text(
                              presentation.summary.isNotEmpty
                                  ? presentation.summary
                                  : task.result.trim().isNotEmpty
                                      ? task.result.trim()
                                      : 'AI 正在继续丰富这份规划内容。',
                              style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                                color: JianPalette.muted,
                                height: 1.7,
                              ),
                            ),
                          ],
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ],
        ),
        Align(
          alignment: Alignment.bottomCenter,
          child: JianBottomBar(
            children: [
              Expanded(
                child: OutlinedButton.icon(
                  onPressed: () {},
                  icon: const Icon(Icons.bookmark_border_rounded),
                  label: const Text('收藏行程'),
                  style: OutlinedButton.styleFrom(
                    foregroundColor: JianPalette.ink,
                    side: const BorderSide(color: JianPalette.line),
                    shape: const StadiumBorder(),
                    padding: const EdgeInsets.symmetric(vertical: 16),
                  ),
                ),
              ),
              const Gap(12),
              Expanded(
                flex: 2,
                child: JianPrimaryButton(
                  label: task.isRunning ? '继续生成中' : '导出行程',
                  icon: task.isRunning
                      ? Icons.auto_awesome_rounded
                      : Icons.download_rounded,
                  onPressed: () {},
                  padding: const EdgeInsets.symmetric(vertical: 18),
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }

  String get widgetTitle =>
      presentation.title.trim().isNotEmpty
          ? presentation.title
          : screenTitle ?? task.title ?? '规划详情';
}

class _HeroIconButton extends StatelessWidget {
  final IconData icon;
  final VoidCallback onTap;

  const _HeroIconButton({required this.icon, required this.onTap});

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(left: 10, right: 2),
      child: Material(
        color: Colors.black.withValues(alpha: 0.34),
        shape: const CircleBorder(),
        child: InkWell(
          onTap: onTap,
          customBorder: const CircleBorder(),
          child: Padding(
            padding: const EdgeInsets.all(12),
            child: Icon(icon, color: Colors.white),
          ),
        ),
      ),
    );
  }
}

class _HeroMetaLine extends StatelessWidget {
  final IconData icon;
  final String text;

  const _HeroMetaLine({required this.icon, required this.text});

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        Icon(icon, size: 20, color: Colors.white),
        const Gap(10),
        Text(
          text,
          style: Theme.of(context).textTheme.titleMedium?.copyWith(
            color: Colors.white,
            fontWeight: FontWeight.w600,
          ),
        ),
      ],
    );
  }
}

class _DayTabs extends StatelessWidget {
  final List<PlanTimelineSection> sections;

  const _DayTabs({required this.sections});

  @override
  Widget build(BuildContext context) {
    final effective = sections.isEmpty
        ? const [PlanTimelineSection(title: 'Day1', items: [])]
        : sections.take(4).toList();
    return Row(
      children: [
        for (var i = 0; i < effective.length; i++) ...[
          Expanded(
            child: Container(
              padding: const EdgeInsets.symmetric(vertical: 14),
              decoration: BoxDecoration(
                color: i == 0 ? JianPalette.sky : JianPalette.canvas,
                borderRadius: BorderRadius.circular(18),
              ),
              child: Text(
                effective[i].title,
                textAlign: TextAlign.center,
                style: Theme.of(context).textTheme.titleMedium?.copyWith(
                  color: i == 0 ? Colors.white : JianPalette.ink,
                  fontWeight: FontWeight.w800,
                ),
              ),
            ),
          ),
          if (i < effective.length - 1) const Gap(10),
        ],
      ],
    );
  }
}

class _TimelineSectionCard extends StatelessWidget {
  final PlanTimelineSection section;

  const _TimelineSectionCard({required this.section});

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            section.title,
            style: Theme.of(context).textTheme.headlineSmall?.copyWith(
              color: JianPalette.ink,
              fontWeight: FontWeight.w900,
            ),
          ),
          if (section.subtitle.isNotEmpty) ...[
            const Gap(6),
            Text(
              section.subtitle,
              style: Theme.of(context).textTheme.titleSmall?.copyWith(
                color: JianPalette.muted,
              ),
            ),
          ],
          const Gap(14),
          for (var i = 0; i < section.items.length; i++)
            Padding(
              padding: const EdgeInsets.only(bottom: 12),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Column(
                    children: [
                      Container(
                        width: 14,
                        height: 14,
                        decoration: BoxDecoration(
                          shape: BoxShape.circle,
                          color: i == 0 ? JianPalette.sky : Colors.white,
                          border: Border.all(
                            color: i == 0 ? JianPalette.sky : JianPalette.line,
                            width: 2,
                          ),
                        ),
                      ),
                      if (i < section.items.length - 1)
                        Container(
                          width: 2,
                          height: 92,
                          color: JianPalette.line,
                          margin: const EdgeInsets.symmetric(vertical: 6),
                        ),
                    ],
                  ),
                  const Gap(14),
                  Expanded(
                    child: Container(
                      padding: const EdgeInsets.all(12),
                      decoration: BoxDecoration(
                        color: Colors.white,
                        borderRadius: BorderRadius.circular(22),
                      ),
                      child: Row(
                        children: [
                          ClipRRect(
                            borderRadius: BorderRadius.circular(18),
                            child: Image.asset(
                              i.isEven
                                  ? 'assets/images/west_lake_hangzhou.jpg'
                                  : 'assets/images/plane_window.jpg',
                              width: 112,
                              height: 82,
                              fit: BoxFit.cover,
                            ),
                          ),
                          const Gap(14),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(
                                  section.items[i].title,
                                  style: Theme.of(context).textTheme.titleLarge?.copyWith(
                                    color: JianPalette.ink,
                                    fontWeight: FontWeight.w800,
                                  ),
                                ),
                                const Gap(8),
                                Text(
                                  section.items[i].subtitle.isNotEmpty
                                      ? section.items[i].subtitle
                                      : '建议游玩 2-3 小时',
                                  style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                                    color: JianPalette.muted,
                                    height: 1.4,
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
                ],
              ),
            ),
        ],
      ),
    );
  }
}

class _TicketOptionCard extends StatelessWidget {
  final TicketPlanOption option;

  const _TicketOptionCard({required this.option});

  @override
  Widget build(BuildContext context) {
    return JianSectionCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              JianBadge(label: option.badge),
              const Spacer(),
              Text(
                option.estimatedPrice.isNotEmpty ? option.estimatedPrice : '待确认',
                style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                  color: JianPalette.sky,
                  fontWeight: FontWeight.w900,
                ),
              ),
            ],
          ),
          const Gap(12),
          Text(
            option.label,
            style: Theme.of(context).textTheme.titleLarge?.copyWith(
              color: JianPalette.ink,
              fontWeight: FontWeight.w900,
            ),
          ),
          const Gap(6),
          Text(
            option.routeSummary,
            style: Theme.of(context).textTheme.bodyMedium?.copyWith(
              color: JianPalette.muted,
              height: 1.5,
            ),
          ),
          const Gap(12),
          for (final metric in option.metricLabels.take(3)) ...[
            Row(
              children: [
                const Icon(Icons.check_circle_outline_rounded, size: 18, color: JianPalette.cyan),
                const Gap(8),
                Expanded(
                  child: Text(
                    metric,
                    style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                      color: JianPalette.ink,
                    ),
                  ),
                ),
              ],
            ),
            const Gap(8),
          ],
        ],
      ),
    );
  }
}

class _NoticeTile extends StatelessWidget {
  final PlanNotice notice;

  const _NoticeTile({required this.notice});

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: const Color(0xfff6faff),
        borderRadius: BorderRadius.circular(20),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Icon(Icons.bolt_rounded, color: JianPalette.sky),
          const Gap(10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  notice.title,
                  style: Theme.of(context).textTheme.titleMedium?.copyWith(
                    color: JianPalette.ink,
                    fontWeight: FontWeight.w800,
                  ),
                ),
                const Gap(4),
                Text(
                  notice.body,
                  style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                    color: JianPalette.muted,
                    height: 1.5,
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

class _ResultMapSection extends StatelessWidget {
  final List<TicketPlanOption> options;

  const _ResultMapSection({required this.options});

  @override
  Widget build(BuildContext context) {
    final coords = coordsFromTicketOptions(options);
    final center = centerOfCoords(coords, const LatLng(30.2460, 120.1406));
    return ClipRRect(
      borderRadius: BorderRadius.circular(24),
      child: SizedBox(
        height: 180,
        child: Stack(
          children: [
            FlutterMap(
              options: MapOptions(
                initialCenter: center,
                initialZoom: coords.length >= 2 ? 5.6 : 11.8,
              ),
              children: [
                TileLayer(
                  urlTemplate: _mapTileUrl,
                  retinaMode: MediaQuery.devicePixelRatioOf(context) > 1,
                  maxZoom: 20,
                  maxNativeZoom: 20,
                  userAgentPackageName: 'com.aimmetal.f_1ztrip',
                  tileDisplay: const TileDisplay.instantaneous(),
                ),
                if (coords.length >= 2)
                  PolylineLayer(
                    polylines: [
                      Polyline(
                        points: coords,
                        color: JianPalette.sky,
                        strokeWidth: 5,
                      ),
                    ],
                  ),
                MarkerLayer(
                  markers: [
                    for (var i = 0; i < coords.length; i++)
                      Marker(
                        point: coords[i],
                        width: 38,
                        height: 38,
                        child: Container(
                          decoration: BoxDecoration(
                            color: JianPalette.sky,
                            shape: BoxShape.circle,
                            border: Border.all(color: Colors.white, width: 3),
                          ),
                          alignment: Alignment.center,
                          child: Text(
                            '${i + 1}',
                            style: Theme.of(context).textTheme.titleSmall?.copyWith(
                              color: Colors.white,
                              fontWeight: FontWeight.w800,
                            ),
                          ),
                        ),
                      ),
                  ],
                ),
              ],
            ),
            Positioned(
              left: 14,
              right: 14,
              bottom: 14,
              child: Container(
                padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
                decoration: BoxDecoration(
                  color: Colors.white.withValues(alpha: 0.92),
                  borderRadius: BorderRadius.circular(18),
                ),
                child: Text(
                  coords.length >= 2 ? '已根据车站/城市绘制简化路线' : '暂无精确坐标，先展示行程地图概览',
                  style: Theme.of(context).textTheme.titleSmall?.copyWith(
                    color: JianPalette.ink,
                    fontWeight: FontWeight.w700,
                  ),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _EmptySections extends StatelessWidget {
  final AsyncTask task;

  const _EmptySections({required this.task});

  @override
  Widget build(BuildContext context) {
    return Text(
      task.result.trim().isNotEmpty
          ? task.result.trim()
          : 'AI 还在整理更细的行程信息，请稍后刷新。',
      style: Theme.of(context).textTheme.bodyLarge?.copyWith(
        color: JianPalette.muted,
        height: 1.7,
      ),
    );
  }
}

class _ResultErrorState extends StatelessWidget {
  final String message;
  final Future<void> Function() onRetry;

  const _ResultErrorState({required this.message, required this.onRetry});

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: JianSectionCard(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const Icon(Icons.error_outline_rounded, color: JianPalette.sky, size: 40),
              const Gap(14),
              Text(
                message,
                textAlign: TextAlign.center,
                style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                  color: JianPalette.muted,
                  height: 1.5,
                ),
              ),
              const Gap(16),
              JianPrimaryButton(label: '重新加载', onPressed: onRetry),
            ],
          ),
        ),
      ),
    );
  }
}
