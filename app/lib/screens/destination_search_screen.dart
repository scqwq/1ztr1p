import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/router/navigation.dart';
import 'package:f_1ztrip/screens/async_plan_screen.dart';
import 'package:f_1ztrip/screens/place_detail_screen.dart';
import 'package:f_1ztrip/widgets/jian_design.dart';
import 'package:flutter/material.dart';
import 'package:gap/gap.dart';
import 'package:go_router/go_router.dart';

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
  int _selectedTab = 0;

  static const _tabs = ['综合', '景点', '酒店', '攻略', '美食'];

  static const _allResults = [
    _SearchResultData(
      type: '行程',
      title: '杭州 4日游',
      subtitle: '西湖 · 灵隐寺 · 西溪湿地 · 宋城',
      meta: '6月1日 - 6月4日（4天3晚）',
      badges: ['纯玩无购物', '24h接送机', '当地向导'],
      score: '4.8分',
      extra: '¥1280 起/人',
      imageAsset: 'assets/images/west_lake_hangzhou.jpg',
      accent: Color(0xff25c4c0),
    ),
    _SearchResultData(
      type: '景点',
      title: '西湖',
      subtitle: '杭州市西湖区龙井路1号',
      meta: '距离 2.1km ｜ 开放时间 06:30-21:30',
      badges: ['湖光山色', '三潭印月', '断桥残雪'],
      score: '4.8分',
      extra: '¥0 起',
      imageAsset: 'assets/images/west_lake_hangzhou.jpg',
      accent: Color(0xff25c4c0),
    ),
    _SearchResultData(
      type: '酒店',
      title: '杭州西湖亚朵酒店',
      subtitle: '豪华型 ｜ 西湖区 文二西路1068号',
      meta: '距离 1.8km ｜ 2019年开业',
      badges: ['近西湖景区', '免费停车', '健身房'],
      score: '4.7分',
      extra: '¥476 起',
      imageAsset: 'assets/images/hotel_room.jpg',
      accent: Color(0xff8d74ff),
    ),
    _SearchResultData(
      type: '攻略',
      title: '杭州旅游攻略（2024 最新版）',
      subtitle: '5天4晚经典路线 · 含必去景点推荐',
      meta: '小简旅行攻略组 ｜ 2.3万阅读',
      badges: ['行程规划', '交通指南', '美食打卡'],
      score: '已认证',
      extra: '收藏查看',
      imageAsset: 'assets/images/plane_window.jpg',
      accent: Color(0xffffa24a),
    ),
    _SearchResultData(
      type: '美食',
      title: '杭州必吃美食推荐',
      subtitle: '地道杭帮菜 · 小吃 · 网红打卡',
      meta: '靠近西湖 · 适合晚餐',
      badges: ['杭帮菜', '小吃', '网红餐厅'],
      score: '4.6分',
      extra: '¥88 起',
      imageAsset: 'assets/images/beijing_tianjin_train.jpg',
      accent: Color(0xffffa24a),
    ),
  ];

  @override
  void initState() {
    super.initState();
    _controller.text = widget.initialQuery ?? '杭州';
    _controller.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  List<_SearchResultData> get _visibleResults {
    final query = _controller.text.trim();
    final tab = _tabs[_selectedTab];
    return _allResults.where((item) {
      final matchesTab = tab == '综合' || item.type == tab;
      final matchesQuery =
          query.isEmpty ||
          item.title.contains(query) ||
          item.subtitle.contains(query) ||
          item.type.contains(query);
      return matchesTab && matchesQuery;
    }).toList();
  }

  void _openResult(_SearchResultData result) {
    if (widget.selectionMode) {
      Navigator.of(context).pop(result.title);
      return;
    }
    if (result.type == '行程') {
      final prompt =
          '请围绕${result.title}为我生成一份高保真旅行计划，重点包含${result.subtitle}，并给出按天路线和注意事项。';
      pushAppRoute<void>(
        context,
        AppRoutes.asyncPlan,
        extra: AsyncPlanRouteExtra(
          initialPrompt: prompt,
          autoSubmit: true,
          initialTitle: result.title,
        ),
        fallbackBuilder: (_) => AsyncPlanScreen(
          initialPrompt: prompt,
          autoSubmit: true,
          initialTitle: result.title,
        ),
      );
      return;
    }
    pushAppRoute<void>(
      context,
      AppRoutes.placeDetail,
      extra: PlaceDetailRouteExtra(
        name: result.title,
        subtitle: result.subtitle,
        description: '${result.title} 已加入发现结果，可以继续查看细节，再让简旅帮你加入路线。',
      ),
      fallbackBuilder: (_) => PlaceDetailScreen(
        name: result.title,
        subtitle: result.subtitle,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final results = _visibleResults;
    return Scaffold(
      backgroundColor: JianPalette.canvas,
      body: JianGradientShell(
        height: 210,
        child: SafeArea(
          child: Column(
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(18, 16, 18, 12),
                child: Row(
                  children: [
                    IconButton(
                      tooltip: '返回',
                      onPressed: () => context.pop(),
                      icon: const Icon(
                        Icons.arrow_back_ios_new_rounded,
                        color: Colors.white,
                      ),
                    ),
                    Expanded(
                      child: JianSearchPill(
                        hint: widget.hintText ?? '搜索目的地 / 景点 / 酒店 / 攻略',
                        controller: _controller,
                        readOnly: false,
                        onChanged: (_) => setState(() {}),
                        trailing: _controller.text.isEmpty
                            ? null
                            : IconButton(
                                icon: const Icon(
                                  Icons.cancel_rounded,
                                  color: JianPalette.muted,
                                ),
                                onPressed: () => _controller.clear(),
                              ),
                      ),
                    ),
                  ],
                ),
              ),
              Container(
                decoration: const BoxDecoration(
                  color: Colors.white,
                  borderRadius: BorderRadius.vertical(top: Radius.circular(34)),
                ),
                child: Column(
                  children: [
                    const Gap(14),
                    SizedBox(
                      height: 44,
                      child: ListView.separated(
                        padding: const EdgeInsets.symmetric(horizontal: 18),
                        scrollDirection: Axis.horizontal,
                        itemCount: _tabs.length,
                        separatorBuilder: (_, _) => const Gap(18),
                        itemBuilder: (context, index) => GestureDetector(
                          onTap: () => setState(() => _selectedTab = index),
                          child: Column(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              Text(
                                _tabs[index],
                                style: Theme.of(context).textTheme.titleLarge?.copyWith(
                                  color: _selectedTab == index
                                      ? JianPalette.sky
                                      : JianPalette.ink,
                                  fontWeight: FontWeight.w800,
                                ),
                              ),
                              const Spacer(),
                              AnimatedContainer(
                                duration: const Duration(milliseconds: 180),
                                width: 28,
                                height: 4,
                                decoration: BoxDecoration(
                                  color: _selectedTab == index
                                      ? JianPalette.sky
                                      : Colors.transparent,
                                  borderRadius: BorderRadius.circular(999),
                                ),
                              ),
                            ],
                          ),
                        ),
                      ),
                    ),
                    const Gap(16),
                    SizedBox(
                      height: 48,
                      child: ListView(
                        padding: const EdgeInsets.symmetric(horizontal: 18),
                        scrollDirection: Axis.horizontal,
                        children: const [
                          JianChip(label: '推荐排序', selected: true),
                          Gap(10),
                          JianChip(label: '全部分类'),
                          Gap(10),
                          JianChip(label: '全城位置'),
                          Gap(10),
                          JianChip(label: '筛选', icon: Icons.tune_rounded),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
              Expanded(
                child: ListView(
                  padding: const EdgeInsets.fromLTRB(18, 12, 18, 140),
                  children: [
                    Text(
                      widget.selectionMode
                          ? '为你找到 ${results.length} 个可选城市'
                          : '为你找到 ${results.length * 1128} 条结果',
                      style: Theme.of(context).textTheme.titleMedium?.copyWith(
                        color: JianPalette.muted,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    const Gap(12),
                    for (final result in results) ...[
                      _SearchResultCard(
                        result: result,
                        onTap: () => _openResult(result),
                      ),
                      const Gap(14),
                    ],
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
      bottomNavigationBar: widget.selectionMode
          ? null
          : SafeArea(
              child: Padding(
                padding: const EdgeInsets.fromLTRB(54, 0, 54, 18),
                child: JianSectionCard(
                  padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 14),
                  radius: 999,
                  child: Row(
                    mainAxisAlignment: MainAxisAlignment.spaceEvenly,
                    children: const [
                      _BottomDiscoverAction(
                        icon: Icons.map_outlined,
                        label: '地图模式',
                      ),
                      SizedBox(
                        height: 28,
                        child: VerticalDivider(color: JianPalette.line),
                      ),
                      _BottomDiscoverAction(
                        icon: Icons.auto_awesome_rounded,
                        label: '智能筛选',
                      ),
                    ],
                  ),
                ),
              ),
            ),
    );
  }
}

class _SearchResultData {
  final String type;
  final String title;
  final String subtitle;
  final String meta;
  final List<String> badges;
  final String score;
  final String extra;
  final String imageAsset;
  final Color accent;

  const _SearchResultData({
    required this.type,
    required this.title,
    required this.subtitle,
    required this.meta,
    required this.badges,
    required this.score,
    required this.extra,
    required this.imageAsset,
    required this.accent,
  });
}

class _SearchResultCard extends StatelessWidget {
  final _SearchResultData result;
  final VoidCallback onTap;

  const _SearchResultCard({required this.result, required this.onTap});

  @override
  Widget build(BuildContext context) {
    return Material(
      color: Colors.white,
      borderRadius: BorderRadius.circular(28),
      child: InkWell(
        key: Key('add_destination_${result.title}'),
        onTap: onTap,
        borderRadius: BorderRadius.circular(28),
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Stack(
                children: [
                  ClipRRect(
                    borderRadius: BorderRadius.circular(22),
                    child: Image.asset(
                      result.imageAsset,
                      width: 132,
                      height: 132,
                      fit: BoxFit.cover,
                    ),
                  ),
                  Positioned(
                    left: 10,
                    top: 10,
                    child: Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 10,
                        vertical: 5,
                      ),
                      decoration: BoxDecoration(
                        color: result.accent,
                        borderRadius: BorderRadius.circular(12),
                      ),
                      child: Text(
                        result.type,
                        style: Theme.of(context).textTheme.labelMedium?.copyWith(
                          color: Colors.white,
                          fontWeight: FontWeight.w800,
                        ),
                      ),
                    ),
                  ),
                ],
              ),
              const Gap(16),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      result.title,
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                        color: JianPalette.ink,
                        fontWeight: FontWeight.w900,
                      ),
                    ),
                    const Gap(8),
                    Text(
                      result.meta,
                      style: Theme.of(context).textTheme.titleSmall?.copyWith(
                        color: JianPalette.muted,
                      ),
                    ),
                    const Gap(8),
                    Text(
                      result.subtitle,
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                        color: JianPalette.muted,
                        height: 1.4,
                      ),
                    ),
                    const Gap(10),
                    Wrap(
                      spacing: 8,
                      runSpacing: 8,
                      children: [
                        for (final badge in result.badges)
                          JianBadge(
                            label: badge,
                            backgroundColor: JianPalette.canvas,
                            foregroundColor: JianPalette.sky,
                          ),
                      ],
                    ),
                    const Gap(12),
                    Row(
                      children: [
                        Text(
                          result.score,
                          style: Theme.of(context).textTheme.titleMedium?.copyWith(
                            color: JianPalette.sky,
                            fontWeight: FontWeight.w900,
                          ),
                        ),
                        const Spacer(),
                        Text(
                          result.extra,
                          style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                            color: JianPalette.sky,
                            fontWeight: FontWeight.w900,
                          ),
                        ),
                      ],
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

class _BottomDiscoverAction extends StatelessWidget {
  final IconData icon;
  final String label;

  const _BottomDiscoverAction({required this.icon, required this.label});

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(icon, color: JianPalette.sky),
        const Gap(8),
        Text(
          label,
          style: Theme.of(context).textTheme.titleMedium?.copyWith(
            color: JianPalette.ink,
            fontWeight: FontWeight.w700,
          ),
        ),
      ],
    );
  }
}
