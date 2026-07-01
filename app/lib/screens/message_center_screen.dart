import 'package:f_1ztrip/models/local_message.dart';
import 'package:f_1ztrip/providers/message_center_provider.dart';
import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/router/navigation.dart';
import 'package:f_1ztrip/screens/async_plan_screen.dart';
import 'package:f_1ztrip/utils/date_format.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:gap/gap.dart';

class MessageCenterScreen extends ConsumerWidget {
  const MessageCenterScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(messageCenterProvider);
    final colorScheme = Theme.of(context).colorScheme;
    return Scaffold(
      backgroundColor: colorScheme.surfaceContainerLowest,
      appBar: AppBar(
        title: const Text('消息中心'),
        actions: [
          state.maybeWhen(
            data: (data) => data.messages.isEmpty
                ? const SizedBox.shrink()
                : PopupMenuButton<_MessageAction>(
                    tooltip: '消息操作',
                    onSelected: (action) async {
                      final notifier = ref.read(messageCenterProvider.notifier);
                      switch (action) {
                        case _MessageAction.markAllRead:
                          await notifier.markAllRead();
                        case _MessageAction.clearAll:
                          await notifier.clearMessages();
                      }
                    },
                    itemBuilder: (context) => const [
                      PopupMenuItem(
                        value: _MessageAction.markAllRead,
                        child: Text('全部标为已读'),
                      ),
                      PopupMenuItem(
                        value: _MessageAction.clearAll,
                        child: Text('清空消息'),
                      ),
                    ],
                  ),
            orElse: () => const SizedBox.shrink(),
          ),
        ],
      ),
      body: state.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (error, stackTrace) => _MessageCenterError(
          onRetry: () => ref.invalidate(messageCenterProvider),
        ),
        data: (data) => data.messages.isEmpty
            ? const _EmptyMessageCenter()
            : ListView.separated(
                padding: const EdgeInsets.fromLTRB(16, 16, 16, 28),
                itemCount: data.messages.length,
                separatorBuilder: (_, _) => const Gap(10),
                itemBuilder: (context, index) {
                  final message = data.messages[index];
                  return _MessageTile(
                    message: message,
                    onTap: () async {
                      await ref
                          .read(messageCenterProvider.notifier)
                          .markRead(message.id);
                      if (context.mounted) {
                        _openMessage(context, message);
                      }
                    },
                    onDelete: () => ref
                        .read(messageCenterProvider.notifier)
                        .deleteMessage(message.id),
                  );
                },
              ),
      ),
    );
  }

  void _openMessage(BuildContext context, LocalMessage message) {
    final asyncId = message.payload['async_id'] as String?;
    if (asyncId == null || asyncId.isEmpty) return;
    pushAppRoute<void>(
      context,
      AppRoutes.asyncPlan,
      extra: AsyncPlanRouteExtra(
        initialAsyncId: asyncId,
        initialTitle: message.payload['title'] as String?,
      ),
      fallbackBuilder: (_) => AsyncPlanScreen(
        initialAsyncId: asyncId,
        initialTitle: message.payload['title'] as String?,
      ),
    );
  }
}

enum _MessageAction { markAllRead, clearAll }

class _MessageTile extends StatelessWidget {
  final LocalMessage message;
  final VoidCallback onTap;
  final VoidCallback onDelete;

  const _MessageTile({
    required this.message,
    required this.onTap,
    required this.onDelete,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Dismissible(
      key: Key('message_${message.id}'),
      direction: DismissDirection.endToStart,
      background: DecoratedBox(
        decoration: BoxDecoration(
          color: colorScheme.errorContainer,
          borderRadius: BorderRadius.circular(8),
        ),
        child: Align(
          alignment: Alignment.centerRight,
          child: Padding(
            padding: const EdgeInsets.only(right: 18),
            child: Icon(Icons.delete_outline_rounded, color: colorScheme.error),
          ),
        ),
      ),
      onDismissed: (_) => onDelete(),
      child: Material(
        color: colorScheme.surfaceContainerLowest,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(8),
          side: BorderSide(color: colorScheme.outlineVariant),
        ),
        child: ListTile(
          key: Key('message_tile_${message.id}'),
          onTap: onTap,
          contentPadding: const EdgeInsets.fromLTRB(14, 10, 10, 10),
          leading: _UnreadDot(isRead: message.isRead),
          title: Text(
            message.title,
            style: Theme.of(
              context,
            ).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.w900),
          ),
          subtitle: Padding(
            padding: const EdgeInsets.only(top: 5),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(message.body),
                const Gap(4),
                Text(
                  formatDisplayDateTime(message.createdAt) ?? '',
                  style: Theme.of(context).textTheme.bodySmall?.copyWith(
                    color: colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
          ),
          trailing: Icon(
            Icons.chevron_right_rounded,
            color: colorScheme.outline,
          ),
        ),
      ),
    );
  }
}

class _UnreadDot extends StatelessWidget {
  final bool isRead;

  const _UnreadDot({required this.isRead});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return SizedBox(
      width: 44,
      height: 44,
      child: Center(
        child: Icon(
          isRead
              ? Icons.notifications_none_rounded
              : Icons.notifications_active_rounded,
          color: isRead ? colorScheme.outline : colorScheme.primary,
        ),
      ),
    );
  }
}

class _EmptyMessageCenter extends StatelessWidget {
  const _EmptyMessageCenter();

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(28),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(
              Icons.notifications_none_rounded,
              size: 56,
              color: colorScheme.primary,
            ),
            const Gap(14),
            Text(
              '还没有消息',
              style: Theme.of(
                context,
              ).textTheme.titleLarge?.copyWith(fontWeight: FontWeight.w900),
            ),
            const Gap(6),
            Text(
              '异步规划完成或失败后会出现在这里。',
              textAlign: TextAlign.center,
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                color: colorScheme.onSurfaceVariant,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _MessageCenterError extends StatelessWidget {
  final VoidCallback onRetry;

  const _MessageCenterError({required this.onRetry});

  @override
  Widget build(BuildContext context) {
    return Center(
      child: FilledButton.icon(
        onPressed: onRetry,
        icon: const Icon(Icons.refresh_rounded),
        label: const Text('重新加载消息'),
      ),
    );
  }
}
