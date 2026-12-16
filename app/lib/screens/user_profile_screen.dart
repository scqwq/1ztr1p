import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/providers/message_center_provider.dart';
import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/router/navigation.dart';
import 'package:f_1ztrip/screens/message_center_screen.dart';
import 'package:f_1ztrip/screens/model_settings_screen.dart';
import 'package:f_1ztrip/screens/notification_settings_screen.dart';
import 'package:f_1ztrip/screens/login_screen.dart';
import 'package:f_1ztrip/widgets/travel_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:gap/gap.dart';

class UserProfileScreen extends ConsumerWidget {
  const UserProfileScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final colorScheme = Theme.of(context).colorScheme;
    final unreadCount = ref
        .watch(messageCenterProvider)
        .maybeWhen(data: (data) => data.unreadCount, orElse: () => 0);
    return Scaffold(
      backgroundColor: colorScheme.surfaceContainerLowest,
      body: SafeArea(
        child: ListView(
          padding: const EdgeInsets.fromLTRB(24, 18, 24, 32),
          children: [
            Row(
              children: [
                IconButton.filledTonal(
                  tooltip: '关闭',
                  onPressed: () => Navigator.pop(context),
                  icon: const Icon(Icons.close_rounded),
                ),
                const Spacer(),
                FilledButton.tonalIcon(
                  onPressed: () {},
                  icon: const Icon(Icons.person_add_alt_1_rounded),
                  label: const Text('完善账户'),
                ),
              ],
            ),
            const Gap(36),
            const _ProfileHeader(),
            const Gap(54),
            const _SectionTitle(title: '您的账户'),
            const Gap(10),
            _ProfileActionTile(
              icon: Icons.notifications_none_rounded,
              title: '消息中心',
              badgeLabel: unreadCount > 0 ? '$unreadCount' : null,
              onTap: () => pushAppRoute<void>(
                context,
                AppRoutes.messages,
                fallbackBuilder: (_) => const MessageCenterScreen(),
              ),
            ),
            const _ProfileActionTile(
              icon: Icons.help_outline_rounded,
              title: '帮助与反馈',
            ),
            const _ProfileActionTile(
              icon: Icons.description_outlined,
              title: '行程报告',
            ),
            const Gap(34),
            const _SectionTitle(title: '设置'),
            const Gap(10),
            _ProfileActionTile(
              icon: Icons.tune_rounded,
              title: '模型配置',
              onTap: () => Navigator.of(context).push(
                MaterialPageRoute<void>(
                  builder: (_) => const ModelSettingsScreen(),
                ),
              ),
            ),
            const _ProfileActionTile(
              icon: Icons.shield_outlined,
              title: '安全和隐私',
              subtitle: '管理登录状态和隐私偏好',
            ),
            _ProfileActionTile(
              icon: Icons.notifications_active_outlined,
              title: '通知',
              subtitle: '设置任务完成和行程提醒',
              onTap: () => pushAppRoute<void>(
                context,
                AppRoutes.notifications,
                fallbackBuilder: (_) => const NotificationSettingsScreen(),
              ),
            ),
            const Gap(22),
            OutlinedButton.icon(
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
              icon: const Icon(Icons.logout_rounded),
              label: const Text('退出登录'),
            ),
          ],
        ),
      ),
    );
  }
}

class _ProfileHeader extends StatelessWidget {
  const _ProfileHeader();

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Column(
      children: [
        Stack(
          clipBehavior: Clip.none,
          children: [
            DecoratedBox(
              decoration: BoxDecoration(
                color: colorScheme.primaryContainer,
                shape: BoxShape.circle,
              ),
              child: SizedBox(
                width: 112,
                height: 112,
                child: Center(
                  child: Text(
                    '简',
                    style: Theme.of(context).textTheme.displaySmall?.copyWith(
                      color: colorScheme.onPrimaryContainer,
                      fontWeight: FontWeight.w900,
                    ),
                  ),
                ),
              ),
            ),
            Positioned(
              right: -2,
              bottom: 10,
              child: DecoratedBox(
                decoration: BoxDecoration(
                  color: colorScheme.primary,
                  shape: BoxShape.circle,
                  border: Border.all(
                    color: colorScheme.surfaceContainerLowest,
                    width: 3,
                  ),
                ),
                child: Padding(
                  padding: const EdgeInsets.all(8),
                  child: Icon(
                    Icons.camera_alt_outlined,
                    color: colorScheme.onPrimary,
                    size: 20,
                  ),
                ),
              ),
            ),
          ],
        ),
        const Gap(24),
        Text(
          '简旅用户',
          textAlign: TextAlign.center,
          style: Theme.of(context).textTheme.displaySmall?.copyWith(
            color: colorScheme.onSurface,
            fontWeight: FontWeight.w900,
          ),
        ),
        const Gap(8),
        Text(
          '个人账户',
          style: Theme.of(context).textTheme.titleLarge?.copyWith(
            color: colorScheme.onSurfaceVariant,
            fontWeight: FontWeight.w600,
          ),
        ),
        const Gap(18),
        DecoratedBox(
          decoration: BoxDecoration(
            color: colorScheme.surfaceContainerHigh,
            borderRadius: BorderRadius.circular(999),
          ),
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                const ZTripBrandMark(size: 24),
                const Gap(8),
                Text(
                  '@1ztrip',
                  style: Theme.of(context).textTheme.titleMedium?.copyWith(
                    color: colorScheme.onSurface,
                    fontWeight: FontWeight.w800,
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

class _SectionTitle extends StatelessWidget {
  final String title;

  const _SectionTitle({required this.title});

  @override
  Widget build(BuildContext context) {
    return Text(
      title,
      style: Theme.of(
        context,
      ).textTheme.headlineSmall?.copyWith(fontWeight: FontWeight.w900),
    );
  }
}

class _ProfileActionTile extends StatelessWidget {
  final IconData icon;
  final String title;
  final String? subtitle;
  final String? badgeLabel;
  final VoidCallback? onTap;

  const _ProfileActionTile({
    required this.icon,
    required this.title,
    this.subtitle,
    this.badgeLabel,
    this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return ListTile(
      onTap: onTap,
      contentPadding: const EdgeInsets.symmetric(vertical: 8),
      leading: Container(
        width: 56,
        height: 56,
        decoration: BoxDecoration(
          shape: BoxShape.circle,
          border: Border.all(color: colorScheme.outlineVariant),
          color: colorScheme.surface,
        ),
        child: Icon(icon, color: colorScheme.primary),
      ),
      title: Text(
        title,
        style: Theme.of(
          context,
        ).textTheme.titleLarge?.copyWith(fontWeight: FontWeight.w800),
      ),
      subtitle: subtitle == null
          ? null
          : Text(
              subtitle!,
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                color: colorScheme.onSurfaceVariant,
              ),
            ),
      trailing: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (badgeLabel != null) ...[
            DecoratedBox(
              decoration: BoxDecoration(
                color: colorScheme.primary,
                borderRadius: BorderRadius.circular(999),
              ),
              child: Padding(
                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                child: Text(
                  badgeLabel!,
                  style: Theme.of(context).textTheme.labelSmall?.copyWith(
                    color: colorScheme.onPrimary,
                    fontWeight: FontWeight.w900,
                  ),
                ),
              ),
            ),
            const Gap(6),
          ],
          Icon(Icons.chevron_right_rounded, color: colorScheme.outline),
        ],
      ),
    );
  }
}
