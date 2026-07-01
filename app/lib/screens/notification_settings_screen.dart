import 'package:f_1ztrip/providers/message_center_provider.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:gap/gap.dart';

class NotificationSettingsScreen extends ConsumerWidget {
  const NotificationSettingsScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(messageCenterProvider);
    final colorScheme = Theme.of(context).colorScheme;
    return Scaffold(
      backgroundColor: colorScheme.surfaceContainerLowest,
      appBar: AppBar(title: const Text('通知')),
      body: state.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (error, stackTrace) => Center(
          child: FilledButton.icon(
            onPressed: () => ref.invalidate(messageCenterProvider),
            icon: const Icon(Icons.refresh_rounded),
            label: const Text('重新加载设置'),
          ),
        ),
        data: (data) {
          return ListView(
            padding: const EdgeInsets.fromLTRB(20, 18, 20, 28),
            children: [
              _PermissionPanel(
                granted: data.systemPermissionGranted,
                onRequest: () => ref
                    .read(messageCenterProvider.notifier)
                    .requestSystemPermission(),
              ),
              const Gap(14),
              Material(
                color: colorScheme.surfaceContainerLowest,
                shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(8),
                  side: BorderSide(color: colorScheme.outlineVariant),
                ),
                child: SwitchListTile(
                  key: const Key('task_result_notification_switch'),
                  contentPadding: const EdgeInsets.fromLTRB(16, 8, 12, 8),
                  secondary: Icon(
                    Icons.task_alt_rounded,
                    color: colorScheme.primary,
                  ),
                  title: Text(
                    '任务结果通知',
                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                      fontWeight: FontWeight.w900,
                    ),
                  ),
                  subtitle: const Text('异步规划完成或失败时提醒我'),
                  value: data.notificationsEnabled,
                  onChanged: (value) => ref
                      .read(messageCenterProvider.notifier)
                      .setNotificationsEnabled(value),
                ),
              ),
            ],
          );
        },
      ),
    );
  }
}

class _PermissionPanel extends StatelessWidget {
  final bool granted;
  final Future<bool> Function() onRequest;

  const _PermissionPanel({required this.granted, required this.onRequest});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: granted
            ? colorScheme.primaryContainer.withValues(alpha: 0.38)
            : colorScheme.secondaryContainer,
        borderRadius: BorderRadius.circular(8),
      ),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Icon(
              granted
                  ? Icons.notifications_active_rounded
                  : Icons.notifications_off_outlined,
              color: granted
                  ? colorScheme.primary
                  : colorScheme.onSecondaryContainer,
            ),
            const Gap(12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    granted ? '系统通知已允许' : '需要系统通知权限',
                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                      fontWeight: FontWeight.w900,
                    ),
                  ),
                  const Gap(4),
                  Text(
                    granted ? '简旅可以在任务完成时发送本地通知。' : '开启后才能收到系统通知，本地消息中心不受影响。',
                    style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                      color: colorScheme.onSurfaceVariant,
                    ),
                  ),
                  if (!granted) ...[
                    const Gap(12),
                    FilledButton.icon(
                      key: const Key('request_notification_permission_button'),
                      onPressed: onRequest,
                      icon: const Icon(Icons.check_circle_outline_rounded),
                      label: const Text('允许通知'),
                    ),
                  ],
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}
