import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/router/navigation.dart';
import 'package:f_1ztrip/screens/login_screen.dart';
import 'package:f_1ztrip/screens/notification_settings_screen.dart';
import 'package:f_1ztrip/widgets/jian_design.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:gap/gap.dart';

class ProfileSettingsScreen extends ConsumerStatefulWidget {
  const ProfileSettingsScreen({super.key});

  @override
  ConsumerState<ProfileSettingsScreen> createState() =>
      _ProfileSettingsScreenState();
}

class _ProfileSettingsScreenState extends ConsumerState<ProfileSettingsScreen> {
  bool _darkMode = false;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: JianPalette.canvas,
      body: JianGradientShell(
        height: 240,
        child: SafeArea(
          child: ListView(
            padding: const EdgeInsets.fromLTRB(18, 18, 18, 30),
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
                      '个人资料与设置',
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
              const Gap(20),
              JianSectionCard(
                child: Row(
                  children: [
                    Stack(
                      children: [
                        ClipOval(
                          child: Image.asset(
                            'assets/images/west_lake_hangzhou.jpg',
                            width: 92,
                            height: 92,
                            fit: BoxFit.cover,
                          ),
                        ),
                        Positioned(
                          right: 0,
                          bottom: 0,
                          child: Container(
                            width: 34,
                            height: 34,
                            decoration: BoxDecoration(
                              color: JianPalette.cyan,
                              shape: BoxShape.circle,
                              border: Border.all(color: Colors.white, width: 3),
                            ),
                            child: const Icon(
                              Icons.camera_alt_outlined,
                              size: 16,
                              color: Colors.white,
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
                          Row(
                            children: const [
                              Expanded(
                                child: Text(
                                  '简小旅',
                                  style: TextStyle(
                                    color: JianPalette.ink,
                                    fontSize: 28,
                                    fontWeight: FontWeight.w900,
                                  ),
                                ),
                              ),
                              JianBadge(label: 'Lv.5'),
                            ],
                          ),
                          const Gap(8),
                          const Text(
                            '快乐旅行，探索世界',
                            style: TextStyle(color: JianPalette.muted, fontSize: 16),
                          ),
                          const Gap(12),
                          const _SettingsMetaRow(
                            icon: Icons.phone_outlined,
                            text: '138****8888',
                          ),
                          const Gap(8),
                          const _SettingsMetaRow(
                            icon: Icons.mail_outline_rounded,
                            text: 'jianlv@12trip.com',
                          ),
                        ],
                      ),
                    ),
                    TextButton.icon(
                      onPressed: () {},
                      icon: const Icon(Icons.edit_outlined),
                      label: const Text('编辑资料'),
                    ),
                  ],
                ),
              ),
              const Gap(18),
              const _SettingsGroup(
                entries: [
                  _SettingsEntry(
                    title: '常用旅客',
                    subtitle: '2位旅客',
                    icon: Icons.people_outline_rounded,
                    color: JianPalette.sky,
                  ),
                  _SettingsEntry(
                    title: '证件信息',
                    subtitle: '护照、身份证等',
                    icon: Icons.badge_outlined,
                    color: JianPalette.cyan,
                  ),
                  _SettingsEntry(
                    title: '支付方式',
                    subtitle: '2 张银行卡',
                    icon: Icons.account_balance_wallet_outlined,
                    color: Color(0xffffb64a),
                  ),
                ],
              ),
              const Gap(18),
              _SettingsGroup(
                entries: [
                  _SettingsEntry(
                    title: '通知设置',
                    subtitle: '消息通知、推送设置',
                    icon: Icons.notifications_none_rounded,
                    color: const Color(0xff8d74ff),
                    onTap: () => pushAppRoute<void>(
                      context,
                      AppRoutes.notifications,
                      fallbackBuilder: (_) => const NotificationSettingsScreen(),
                    ),
                  ),
                  const _SettingsEntry(
                    title: '隐私与安全',
                    subtitle: '账号安全、隐私管理',
                    icon: Icons.shield_outlined,
                    color: JianPalette.sky,
                  ),
                  _SettingsSwitchEntry(
                    title: '深色模式',
                    value: _darkMode,
                    onChanged: (value) => setState(() => _darkMode = value),
                  ),
                  const _SettingsEntry(
                    title: '关于简旅',
                    subtitle: '版本 2.3.0',
                    icon: Icons.info_outline_rounded,
                    color: JianPalette.sky,
                  ),
                ],
              ),
              const Gap(18),
              JianSectionCard(
                color: const Color(0xfff5faff),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        const Icon(
                          Icons.work_outline_rounded,
                          color: JianPalette.sky,
                        ),
                        const Gap(8),
                        Text(
                          '旅行偏好',
                          style: Theme.of(context).textTheme.titleLarge?.copyWith(
                            color: JianPalette.sky,
                            fontWeight: FontWeight.w900,
                          ),
                        ),
                      ],
                    ),
                    const Gap(14),
                    const Row(
                      children: [
                        Expanded(
                          child: _PreferenceCell(
                            iconAsset: 'assets/icon/3d_clips/sun.png',
                            label: '出行偏好',
                            value: '飞机优先',
                          ),
                        ),
                        Expanded(
                          child: _PreferenceCell(
                            iconAsset: 'assets/icon/3d_clips/bag.png',
                            label: '住宿偏好',
                            value: '舒适型',
                          ),
                        ),
                        Expanded(
                          child: _PreferenceCell(
                            iconAsset: 'assets/icon/3d_clips/location.png',
                            label: '景点偏好',
                            value: '自然风光',
                          ),
                        ),
                        Expanded(
                          child: _PreferenceCell(
                            iconAsset: 'assets/icon/3d_clips/map.png',
                            label: '提前预订',
                            value: '7-15 天',
                          ),
                        ),
                      ],
                    ),
                    const Gap(16),
                    Row(
                      children: [
                        const Expanded(
                          child: Text(
                            '完善偏好，获得更精准的推荐',
                            style: TextStyle(color: JianPalette.muted),
                          ),
                        ),
                        TextButton(
                          onPressed: () {},
                          child: const Row(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              Text('去设置'),
                              Icon(Icons.chevron_right_rounded),
                            ],
                          ),
                        ),
                      ],
                    ),
                  ],
                ),
              ),
              const Gap(18),
              JianSectionCard(
                child: Center(
                  child: TextButton.icon(
                    onPressed: () async {
                      await ref.read(authStateProvider.notifier).logout();
                      if (context.mounted) {
                        goAppRoute(
                          context,
                          AppRoutes.login,
                          fallbackBuilder: (_) => const LoginScreen(),
                        );
                      }
                    },
                    icon: const Icon(Icons.logout_rounded, color: Colors.redAccent),
                    label: const Text(
                      '退出登录',
                      style: TextStyle(
                        color: Colors.redAccent,
                        fontSize: 18,
                        fontWeight: FontWeight.w800,
                      ),
                    ),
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

class _SettingsMetaRow extends StatelessWidget {
  final IconData icon;
  final String text;

  const _SettingsMetaRow({required this.icon, required this.text});

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        Icon(icon, color: JianPalette.muted, size: 18),
        const Gap(10),
        Text(
          text,
          style: Theme.of(context).textTheme.titleMedium?.copyWith(
            color: JianPalette.ink,
            fontWeight: FontWeight.w600,
          ),
        ),
      ],
    );
  }
}

class _SettingsGroup extends StatelessWidget {
  final List<Widget> entries;

  const _SettingsGroup({required this.entries});

  @override
  Widget build(BuildContext context) {
    return JianSectionCard(
      padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 4),
      child: Column(children: entries),
    );
  }
}

class _SettingsEntry extends StatelessWidget {
  final String title;
  final String subtitle;
  final IconData icon;
  final Color color;
  final VoidCallback? onTap;

  const _SettingsEntry({
    required this.title,
    required this.subtitle,
    required this.icon,
    required this.color,
    this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return ListTile(
      onTap: onTap,
      contentPadding: const EdgeInsets.symmetric(vertical: 6),
      leading: Container(
        width: 48,
        height: 48,
        decoration: BoxDecoration(
          color: color.withValues(alpha: 0.16),
          borderRadius: BorderRadius.circular(14),
        ),
        child: Icon(icon, color: color),
      ),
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

class _SettingsSwitchEntry extends StatelessWidget {
  final String title;
  final bool value;
  final ValueChanged<bool> onChanged;

  const _SettingsSwitchEntry({
    required this.title,
    required this.value,
    required this.onChanged,
  });

  @override
  Widget build(BuildContext context) {
    return ListTile(
      contentPadding: const EdgeInsets.symmetric(vertical: 6),
      leading: Container(
        width: 48,
        height: 48,
        decoration: BoxDecoration(
          color: JianPalette.sky.withValues(alpha: 0.16),
          borderRadius: BorderRadius.circular(14),
        ),
        child: const Icon(Icons.dark_mode_outlined, color: JianPalette.sky),
      ),
      title: Text(
        title,
        style: Theme.of(context).textTheme.titleLarge?.copyWith(
          color: JianPalette.ink,
          fontWeight: FontWeight.w800,
        ),
      ),
      trailing: Switch(value: value, onChanged: onChanged),
    );
  }
}

class _PreferenceCell extends StatelessWidget {
  final String iconAsset;
  final String label;
  final String value;

  const _PreferenceCell({
    required this.iconAsset,
    required this.label,
    required this.value,
  });

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Image.asset(iconAsset, width: 34, height: 34),
        const Gap(10),
        Text(
          label,
          style: Theme.of(context).textTheme.titleSmall?.copyWith(
            color: JianPalette.ink,
            fontWeight: FontWeight.w700,
          ),
        ),
        const Gap(6),
        Text(
          value,
          style: Theme.of(context).textTheme.titleSmall?.copyWith(
            color: JianPalette.sky,
            fontWeight: FontWeight.w800,
          ),
        ),
      ],
    );
  }
}
