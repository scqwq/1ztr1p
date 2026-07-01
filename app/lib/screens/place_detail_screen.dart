import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/router/navigation.dart';
import 'package:f_1ztrip/screens/async_plan_screen.dart';
import 'package:f_1ztrip/widgets/jian_design.dart';
import 'package:flutter/material.dart';
import 'package:gap/gap.dart';

class PlaceDetailScreen extends StatelessWidget {
  final String name;
  final String subtitle;
  final String description;
  final String assetPath;

  const PlaceDetailScreen({
    super.key,
    required this.name,
    required this.subtitle,
    this.description = '',
    this.assetPath = 'assets/images/west_lake_hangzhou.jpg',
  });

  void _planWithAI(BuildContext context) {
    final prompt =
        '请帮我围绕$name设计一份旅行计划。地点背景：$subtitle。请给出适合游玩的区域、交通建议、按天行程和注意事项，并输出结构化计划。';
    pushAppRoute<void>(
      context,
      AppRoutes.asyncPlan,
      extra: AsyncPlanRouteExtra(initialPrompt: prompt),
      fallbackBuilder: (_) => AsyncPlanScreen(initialPrompt: prompt),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: JianPalette.canvas,
      body: Stack(
        children: [
          CustomScrollView(
            slivers: [
              SliverAppBar(
                pinned: true,
                expandedHeight: 360,
                backgroundColor: JianPalette.canvas,
                surfaceTintColor: Colors.transparent,
                leading: _HeroCircleButton(
                  icon: Icons.arrow_back_ios_new_rounded,
                  onTap: () => Navigator.of(context).maybePop(),
                ),
                actions: const [
                  _HeroCircleButton(icon: Icons.star_border_rounded),
                  Gap(8),
                  _HeroCircleButton(icon: Icons.ios_share_rounded),
                  Gap(12),
                ],
                flexibleSpace: FlexibleSpaceBar(
                  background: Stack(
                    fit: StackFit.expand,
                    children: [
                      Image.asset(assetPath, fit: BoxFit.cover),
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
                        right: 18,
                        bottom: 96,
                        child: Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 12,
                            vertical: 8,
                          ),
                          decoration: BoxDecoration(
                            color: Colors.black.withValues(alpha: 0.45),
                            borderRadius: BorderRadius.circular(16),
                          ),
                          child: Row(
                            children: [
                              const Icon(
                                Icons.photo_library_outlined,
                                color: Colors.white,
                                size: 18,
                              ),
                              const Gap(6),
                              Text(
                                '1/15',
                                style: Theme.of(context).textTheme.titleSmall?.copyWith(
                                  color: Colors.white,
                                  fontWeight: FontWeight.w700,
                                ),
                              ),
                            ],
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
              ),
              SliverToBoxAdapter(
                child: Transform.translate(
                  offset: const Offset(0, -28),
                  child: Padding(
                    padding: const EdgeInsets.fromLTRB(18, 0, 18, 120),
                    child: Column(
                      children: [
                        JianSectionCard(
                          padding: const EdgeInsets.fromLTRB(18, 18, 18, 20),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Row(
                                children: [
                                  Expanded(
                                    child: Text(
                                      name,
                                      style: Theme.of(context).textTheme.displaySmall?.copyWith(
                                        color: JianPalette.ink,
                                        fontWeight: FontWeight.w900,
                                      ),
                                    ),
                                  ),
                                  const JianBadge(label: '热门景点'),
                                  const Gap(8),
                                  const JianBadge(
                                    label: '文化',
                                    backgroundColor: JianPalette.badgeOrange,
                                    foregroundColor: Color(0xffff9a3d),
                                  ),
                                ],
                              ),
                              const Gap(14),
                              Row(
                                children: [
                                  Text(
                                    '★ 4.8分',
                                    style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                                      color: JianPalette.sky,
                                      fontWeight: FontWeight.w900,
                                    ),
                                  ),
                                  const Gap(12),
                                  Text(
                                    '12856条评价',
                                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                                      color: JianPalette.muted,
                                    ),
                                  ),
                                ],
                              ),
                              const Gap(20),
                              _DetailInfoRow(
                                icon: Icons.location_on_outlined,
                                title: subtitle,
                                actionLabel: '导航',
                              ),
                              const Gap(12),
                              const _DetailInfoRow(
                                icon: Icons.access_time_rounded,
                                title: '07:00 - 18:00（17:30停止入园）',
                              ),
                              const Gap(12),
                              const _DetailInfoRow(
                                icon: Icons.confirmation_number_outlined,
                                title: '门票价格：¥45 起',
                                actionLabel: '查看票务',
                              ),
                              const Gap(18),
                              JianSectionCard(
                                color: const Color(0xfff5f9ff),
                                padding: const EdgeInsets.all(16),
                                radius: 22,
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    Text(
                                      description.trim().isNotEmpty
                                          ? description
                                          : '$name 始建年代久远，是当地最受欢迎的文化地标之一，适合安排半日深度游览。',
                                      style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                                        color: JianPalette.muted,
                                        height: 1.7,
                                      ),
                                    ),
                                    const Gap(8),
                                    Align(
                                      alignment: Alignment.centerRight,
                                      child: TextButton(
                                        onPressed: () {},
                                        child: const Row(
                                          mainAxisSize: MainAxisSize.min,
                                          children: [
                                            Text('展开'),
                                            Icon(Icons.keyboard_arrow_down_rounded),
                                          ],
                                        ),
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
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              const Text(
                                '景区位置',
                                style: TextStyle(
                                  color: JianPalette.ink,
                                  fontSize: 18,
                                  fontWeight: FontWeight.w900,
                                ),
                              ),
                              const Gap(14),
                              ClipRRect(
                                borderRadius: BorderRadius.circular(22),
                                child: Image.asset(
                                  'assets/images/plane_window.jpg',
                                  height: 130,
                                  width: double.infinity,
                                  fit: BoxFit.cover,
                                ),
                              ),
                            ],
                          ),
                        ),
                        const Gap(18),
                        JianSectionCard(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: const [
                              Text(
                                '推荐游玩路线',
                                style: TextStyle(
                                  color: JianPalette.ink,
                                  fontSize: 18,
                                  fontWeight: FontWeight.w900,
                                ),
                              ),
                              Gap(14),
                              _RouteSuggestionRow(),
                              Gap(12),
                              Text(
                                '全程约 2 小时（仅供参考）',
                                style: TextStyle(color: JianPalette.muted),
                              ),
                            ],
                          ),
                        ),
                        const Gap(18),
                        JianSectionCard(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: const [
                              Text(
                                '游玩小贴士',
                                style: TextStyle(
                                  color: JianPalette.ink,
                                  fontSize: 18,
                                  fontWeight: FontWeight.w900,
                                ),
                              ),
                              Gap(14),
                              _TipRow(
                                icon: Icons.checkroom_outlined,
                                title: '着装建议',
                                body: '建议穿着舒适得体，避免过于暴露的衣物。',
                              ),
                              Gap(12),
                              _TipRow(
                                icon: Icons.notifications_none_rounded,
                                title: '参观礼仪',
                                body: '寺内请保持安静，不大声喧哗，尊重佛教文化。',
                              ),
                              Gap(12),
                              _TipRow(
                                icon: Icons.assignment_outlined,
                                title: '注意事项',
                                body: '部分殿堂内禁止拍照，请留意现场提示。',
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
                    icon: const Icon(Icons.star_border_rounded),
                    label: const Text('收藏'),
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
                  child: OutlinedButton.icon(
                    onPressed: () {},
                    icon: const Icon(Icons.chat_bubble_outline_rounded),
                    label: const Text('咨询'),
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
                    label: '立即购票  ¥45 起',
                    onPressed: () => _planWithAI(context),
                    padding: const EdgeInsets.symmetric(vertical: 18),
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

class _HeroCircleButton extends StatelessWidget {
  final IconData icon;
  final VoidCallback? onTap;

  const _HeroCircleButton({required this.icon, this.onTap});

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(left: 8, right: 8),
      child: Material(
        color: Colors.black.withValues(alpha: 0.36),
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

class _DetailInfoRow extends StatelessWidget {
  final IconData icon;
  final String title;
  final String? actionLabel;

  const _DetailInfoRow({
    required this.icon,
    required this.title,
    this.actionLabel,
  });

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        Icon(icon, color: JianPalette.muted, size: 20),
        const Gap(10),
        Expanded(
          child: Text(
            title,
            style: Theme.of(context).textTheme.titleMedium?.copyWith(
              color: JianPalette.ink,
              fontWeight: FontWeight.w600,
            ),
          ),
        ),
        if (actionLabel != null)
          Text(
            actionLabel!,
            style: Theme.of(context).textTheme.titleMedium?.copyWith(
              color: JianPalette.sky,
              fontWeight: FontWeight.w800,
            ),
          ),
      ],
    );
  }
}

class _RouteSuggestionRow extends StatelessWidget {
  const _RouteSuggestionRow();

  @override
  Widget build(BuildContext context) {
    final items = const [
      ('assets/icon/3d_clips/location.png', '天王殿', '约15分钟'),
      ('assets/icon/3d_clips/location.png', '大雄宝殿', '约20分钟'),
      ('assets/icon/3d_clips/location.png', '药师殿', '约15分钟'),
      ('assets/icon/3d_clips/location.png', '飞来峰造像', '约40分钟'),
      ('assets/icon/3d_clips/location.png', '永福寺', '约20分钟'),
    ];
    return Row(
      children: [
        for (var i = 0; i < items.length; i++) ...[
          Expanded(
            child: Column(
              children: [
                Image.asset(items[i].$1, width: 34, height: 34),
                const Gap(8),
                Text(
                  items[i].$2,
                  textAlign: TextAlign.center,
                  style: Theme.of(context).textTheme.titleSmall?.copyWith(
                    color: JianPalette.ink,
                    fontWeight: FontWeight.w700,
                  ),
                ),
                const Gap(4),
                Text(
                  items[i].$3,
                  textAlign: TextAlign.center,
                  style: Theme.of(context).textTheme.bodySmall?.copyWith(
                    color: JianPalette.muted,
                  ),
                ),
              ],
            ),
          ),
          if (i < items.length - 1)
            const Padding(
              padding: EdgeInsets.only(bottom: 28),
              child: Icon(Icons.arrow_forward_rounded, color: JianPalette.muted),
            ),
        ],
      ],
    );
  }
}

class _TipRow extends StatelessWidget {
  final IconData icon;
  final String title;
  final String body;

  const _TipRow({
    required this.icon,
    required this.title,
    required this.body,
  });

  @override
  Widget build(BuildContext context) {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Icon(icon, color: JianPalette.muted),
        const Gap(12),
        Expanded(
          child: RichText(
            text: TextSpan(
              style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                color: JianPalette.muted,
                height: 1.6,
              ),
              children: [
                TextSpan(
                  text: '$title：',
                  style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                    color: JianPalette.ink,
                    fontWeight: FontWeight.w800,
                  ),
                ),
                TextSpan(text: body),
              ],
            ),
          ),
        ),
      ],
    );
  }
}
