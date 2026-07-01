import 'package:f_1ztrip/providers/message_center_provider.dart';
import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/router/navigation.dart';
import 'package:f_1ztrip/screens/message_center_screen.dart';
import 'package:f_1ztrip/screens/notification_settings_screen.dart';
import 'package:f_1ztrip/screens/profile_settings_screen.dart';
import 'package:f_1ztrip/widgets/jian_design.dart';
import 'package:f_1ztrip/widgets/travel_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:gap/gap.dart';

class UserProfileScreen extends ConsumerWidget {
  final bool showCloseButton;

  const UserProfileScreen({super.key, this.showCloseButton = true});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final unreadCount = ref
        .watch(messageCenterProvider)
        .maybeWhen(data: (data) => data.unreadCount, orElse: () => 0);
    return Scaffold(
      backgroundColor: JianPalette.canvas,
      body: JianGradientShell(
        height: 300,
        child: SafeArea(
          child: ListView(
            padding: const EdgeInsets.fromLTRB(18, 16, 18, 120),
            children: [
              Row(
                children: [
                  if (showCloseButton)
                    IconButton(
                      onPressed: () => Navigator.of(context).maybePop(),
                      icon: const Icon(
                        Icons.arrow_back_ios_new_rounded,
                        color: Colors.white,
                      ),
                    )
                  else
                    const ZTripBrandMark(size: 50),
                  if (!showCloseButton) ...[
                    const Gap(12),
                    Text(
                      '简旅',
                      style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                        color: Colors.white,
                        fontWeight: FontWeight.w900,
                      ),
                    ),
                  ],
                  const Spacer(),
                  IconButton(
                    onPressed: () => pushAppRoute<void>(
                      context,
                      AppRoutes.settings,
                      fallbackBuilder: (_) => const ProfileSettingsScreen(),
                    ),
                    icon: const Icon(Icons.qr_code_scanner_rounded, color: Colors.white),
                  ),
                  IconButton(
                    onPressed: () => pushAppRoute<void>(
                      context,
                      AppRoutes.notifications,
                      fallbackBuilder: (_) => const NotificationSettingsScreen(),
                    ),
                    icon: const Icon(Icons.notifications_none_rounded, color: Colors.white),
                  ),
                ],
              ),
              const Gap(22),
              Row(
                children: [
                  Container(
                    width: 108,
                    height: 108,
                    decoration: BoxDecoration(
                      shape: BoxShape.circle,
                      border: Border.all(color: Colors.white, width: 4),
                      image: const DecorationImage(
                        image: AssetImage('assets/images/plane_window.jpg'),
                        fit: BoxFit.cover,
                      ),
                    ),
                  ),
                  const Gap(18),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: const [
                        Text(
                          '旅行者小简',
                          style: TextStyle(
                            color: Colors.white,
                            fontSize: 30,
                            fontWeight: FontWeight.w900,
                          ),
                        ),
                        Gap(10),
                        Row(
                          children: [
                            JianBadge(
                              label: '银卡会员',
                              backgroundColor: Colors.white24,
                              foregroundColor: Colors.white,
                            ),
                            Gap(12),
                            Text(
                              '1200 成长值',
                              style: TextStyle(
                                color: Colors.white,
                                fontSize: 18,
                                fontWeight: FontWeight.w600,
                              ),
                            ),
                          ],
                        ),
                      ],
                    ),
                  ),
                ],
              ),
              const Gap(18),
              JianSectionCard(
                padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 18),
                child: const Row(
                  children: [
                    Expanded(
                      child: _ProfileMetric(
                        iconAsset: 'assets/icon/3d_clips/bag.png',
                        value: '12',
                        label: '已出行',
                      ),
                    ),
                    Expanded(
                      child: _ProfileMetric(
                        iconAsset: 'assets/icon/3d_clips/sun.png',
                        value: '3',
                        label: '待出行',
                      ),
                    ),
                    Expanded(
                      child: _ProfileMetric(
                        iconAsset: 'assets/icon/3d_clips/heart.png',
                        value: '28',
                        label: '收藏',
                      ),
                    ),
                    Expanded(
                      child: _ProfileMetric(
                        iconAsset: 'assets/icon/3d_clips/credit-card.png',
                        value: '5',
                        label: '优惠券',
                      ),
                    ),
                  ],
                ),
              ),
              const Gap(18),
              JianSectionCard(
                padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
                child: Column(
                  children: [
                    _ProfileActionTile(
                      iconAsset: 'assets/icon/3d_clips/picture.png',
                      title: '我的订单',
                      subtitle: '机票 · 酒店 · 门票',
                    ),
                    const Divider(color: JianPalette.line),
                    const _ProfileActionTile(
                      iconAsset: 'assets/icon/3d_clips/thumb.png',
                      title: '常用旅客',
                      subtitle: '管理出行人信息',
                    ),
                    const Divider(color: JianPalette.line),
                    const _ProfileActionTile(
                      iconAsset: 'assets/icon/3d_clips/wallet.png',
                      title: '发票报销',
                      subtitle: '申请发票与报销',
                    ),
                    const Divider(color: JianPalette.line),
                    const _ProfileActionTile(
                      iconAsset: 'assets/icon/3d_clips/credit-card.png',
                      title: '钱包',
                      subtitle: '余额 · 银行卡 · 退款',
                    ),
                    const Divider(color: JianPalette.line),
                    _ProfileActionTile(
                      iconAsset: 'assets/icon/3d_clips/map.png',
                      title: '消息中心',
                      subtitle: unreadCount > 0 ? '$unreadCount 条未读通知' : '系统消息与通知',
                      onTap: () => pushAppRoute<void>(
                        context,
                        AppRoutes.messages,
                        fallbackBuilder: (_) => const MessageCenterScreen(),
                      ),
                    ),
                    const Divider(color: JianPalette.line),
                    _ProfileActionTile(
                      iconAsset: 'assets/icon/3d_clips/location.png',
                      title: '设置',
                      subtitle: '账户与偏好设置',
                      onTap: () => pushAppRoute<void>(
                        context,
                        AppRoutes.settings,
                        fallbackBuilder: (_) => const ProfileSettingsScreen(),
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
                    const JianSectionHeader(title: '最近浏览', actionLabel: '全部收藏'),
                    const Gap(14),
                    SizedBox(
                      height: 204,
                      child: ListView(
                        scrollDirection: Axis.horizontal,
                        children: const [
                          _RecentBrowseCard(
                            title: '杭州 西湖',
                            subtitle: '浙江 · 杭州',
                            imageAsset: 'assets/images/west_lake_hangzhou.jpg',
                          ),
                          Gap(12),
                          _RecentBrowseCard(
                            title: '桂林 漓江',
                            subtitle: '广西 · 桂林',
                            imageAsset: 'assets/images/plane_window.jpg',
                          ),
                          Gap(12),
                          _RecentBrowseCard(
                            title: '上海 外滩',
                            subtitle: '上海 · 黄浦',
                            imageAsset: 'assets/images/hotel_room.jpg',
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
                  children: const [
                    JianSectionHeader(title: '帮助与服务'),
                    Gap(16),
                    Row(
                      children: [
                        Expanded(
                          child: _HelpServiceItem(
                            iconAsset: 'assets/icon/3d_clips/thumb.png',
                            title: '在线客服',
                            subtitle: '7×24小时',
                          ),
                        ),
                        Expanded(
                          child: _HelpServiceItem(
                            iconAsset: 'assets/icon/3d_clips/map.png',
                            title: '帮助中心',
                            subtitle: '常见问题',
                          ),
                        ),
                        Expanded(
                          child: _HelpServiceItem(
                            iconAsset: 'assets/icon/3d_clips/location.png',
                            title: '安全中心',
                            subtitle: '账号与隐私',
                          ),
                        ),
                        Expanded(
                          child: _HelpServiceItem(
                            iconAsset: 'assets/icon/3d_clips/picture.png',
                            title: '意见反馈',
                            subtitle: '告诉我们',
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

class _ProfileMetric extends StatelessWidget {
  final String iconAsset;
  final String value;
  final String label;

  const _ProfileMetric({
    required this.iconAsset,
    required this.value,
    required this.label,
  });

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Image.asset(iconAsset, width: 36, height: 36),
        const Gap(10),
        Text(
          value,
          style: Theme.of(context).textTheme.displaySmall?.copyWith(
            color: JianPalette.ink,
            fontWeight: FontWeight.w900,
          ),
        ),
        const Gap(4),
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

class _ProfileActionTile extends StatelessWidget {
  final String iconAsset;
  final String title;
  final String subtitle;
  final VoidCallback? onTap;

  const _ProfileActionTile({
    required this.iconAsset,
    required this.title,
    required this.subtitle,
    this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return ListTile(
      onTap: onTap,
      contentPadding: const EdgeInsets.symmetric(vertical: 6),
      leading: Image.asset(iconAsset, width: 42, height: 42),
      title: Text(
        title,
        style: Theme.of(context).textTheme.titleLarge?.copyWith(
          color: JianPalette.ink,
          fontWeight: FontWeight.w800,
        ),
      ),
      subtitle: Text(
        subtitle,
        style: Theme.of(context).textTheme.bodyMedium?.copyWith(
          color: JianPalette.muted,
        ),
      ),
      trailing: const Icon(Icons.chevron_right_rounded, color: JianPalette.muted),
    );
  }
}

class _RecentBrowseCard extends StatelessWidget {
  final String title;
  final String subtitle;
  final String imageAsset;

  const _RecentBrowseCard({
    required this.title,
    required this.subtitle,
    required this.imageAsset,
  });

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: 150,
      child: Stack(
        children: [
          ClipRRect(
            borderRadius: BorderRadius.circular(24),
            child: Image.asset(
              imageAsset,
              width: 150,
              height: 204,
              fit: BoxFit.cover,
            ),
          ),
          Positioned.fill(
            child: DecoratedBox(
              decoration: BoxDecoration(
                borderRadius: BorderRadius.circular(24),
                gradient: LinearGradient(
                  begin: Alignment.topCenter,
                  end: Alignment.bottomCenter,
                  colors: [
                    Colors.transparent,
                    Colors.black.withValues(alpha: 0.58),
                  ],
                ),
              ),
            ),
          ),
          Positioned(
            right: 12,
            top: 12,
            child: Icon(Icons.favorite_border_rounded, color: Colors.white.withValues(alpha: 0.92)),
          ),
          Positioned(
            left: 14,
            right: 14,
            bottom: 16,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                    color: Colors.white,
                    fontWeight: FontWeight.w900,
                  ),
                ),
                const Gap(4),
                Text(
                  subtitle,
                  style: Theme.of(context).textTheme.titleSmall?.copyWith(
                    color: Colors.white.withValues(alpha: 0.92),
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

class _HelpServiceItem extends StatelessWidget {
  final String iconAsset;
  final String title;
  final String subtitle;

  const _HelpServiceItem({
    required this.iconAsset,
    required this.title,
    required this.subtitle,
  });

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Image.asset(iconAsset, width: 40, height: 40),
        const Gap(10),
        Text(
          title,
          style: Theme.of(context).textTheme.titleMedium?.copyWith(
            color: JianPalette.ink,
            fontWeight: FontWeight.w700,
          ),
        ),
        const Gap(4),
        Text(
          subtitle,
          textAlign: TextAlign.center,
          style: Theme.of(context).textTheme.bodySmall?.copyWith(
            color: JianPalette.muted,
          ),
        ),
      ],
    );
  }
}
