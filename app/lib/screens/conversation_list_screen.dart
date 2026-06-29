import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/screens/chat_screen.dart';
import 'package:f_1ztrip/widgets/app_error_view.dart';
import 'package:f_1ztrip/widgets/travel_ui.dart';
import 'package:flutter_advanced_drawer/flutter_advanced_drawer.dart';
import 'package:gap/gap.dart';

class ConversationListScreen extends ConsumerStatefulWidget {
  const ConversationListScreen({super.key});

  @override
  ConsumerState<ConversationListScreen> createState() =>
      _ConversationListScreenState();
}

class _ConversationListScreenState
    extends ConsumerState<ConversationListScreen> {
  final _drawerController = AdvancedDrawerController();

  @override
  void dispose() {
    _drawerController.dispose();
    super.dispose();
  }

  void _openChat(
    BuildContext context,
    WidgetRef ref, {
    String? conversationId,
    String? title,
    String? initialPrompt,
  }) {
    Navigator.push(
      context,
      MaterialPageRoute(
        builder: (_) => ChatScreen(
          conversationId: conversationId,
          title: title,
          initialPrompt: initialPrompt,
        ),
      ),
    ).then((_) {
      ref.read(conversationsProvider.notifier).refresh();
    });
  }

  void _openChatFromDrawer({
    String? conversationId,
    String? title,
    String? initialPrompt,
  }) {
    _drawerController.hideDrawer();
    _openChat(
      context,
      ref,
      conversationId: conversationId,
      title: title,
      initialPrompt: initialPrompt,
    );
  }

  @override
  Widget build(BuildContext context) {
    final conversations = ref.watch(conversationsProvider);
    final colorScheme = Theme.of(context).colorScheme;

    return AdvancedDrawer(
      controller: _drawerController,
      animationCurve: Curves.easeOutCubic,
      animationDuration: const Duration(milliseconds: 260),
      openRatio: 0.82,
      openScale: 0.88,
      initialDrawerScale: 0.92,
      drawerSlideRatio: 0.12,
      drawerCloseSemanticLabel: '关闭会话抽屉',
      backdrop: DecoratedBox(
        decoration: BoxDecoration(
          gradient: LinearGradient(
            begin: Alignment.topLeft,
            end: Alignment.bottomRight,
            colors: [
              colorScheme.primaryContainer,
              colorScheme.surfaceContainerLowest,
            ],
          ),
        ),
      ),
      childDecoration: BoxDecoration(borderRadius: BorderRadius.circular(18)),
      drawer: ZTripConversationDrawer(
        conversations: conversations,
        onNewConversation: () => _openChatFromDrawer(),
        onOpen: (id, title) =>
            _openChatFromDrawer(conversationId: id, title: title),
        onDelete: (id) => ref.read(conversationsProvider.notifier).delete(id),
        onRefresh: () => ref.read(conversationsProvider.notifier).refresh(),
      ),
      child: Scaffold(
        appBar: AppBar(
          leading: IconButton(
            tooltip: '打开会话抽屉',
            onPressed: _drawerController.showDrawer,
            icon: ValueListenableBuilder<AdvancedDrawerValue>(
              valueListenable: _drawerController,
              builder: (context, value, child) {
                return AnimatedSwitcher(
                  duration: const Duration(milliseconds: 180),
                  child: Icon(
                    value.visible
                        ? Icons.close_rounded
                        : Icons.menu_open_rounded,
                    key: ValueKey(value.visible),
                  ),
                );
              },
            ),
          ),
          title: const Text('简旅'),
          actions: [
            IconButton(
              icon: const Icon(Icons.logout_rounded),
              tooltip: '退出登录',
              onPressed: () async {
                await ref.read(authStateProvider.notifier).logout();
              },
            ),
          ],
        ),
        body: RefreshIndicator(
          onRefresh: () => ref.read(conversationsProvider.notifier).refresh(),
          child: ListView(
            key: const Key('home_feed_scroll'),
            physics: const AlwaysScrollableScrollPhysics(),
            padding: const EdgeInsets.fromLTRB(16, 8, 16, 28),
            children: [
              _HomeHero(
                onStart: (prompt) =>
                    _openChat(context, ref, initialPrompt: prompt),
              ),
              const Gap(18),
              ZTripAgentPanel(
                onStart: (prompt) =>
                    _openChat(context, ref, initialPrompt: prompt),
              ),
              const Gap(22),
              const SectionHeader(title: '旅迹灵感'),
              const Gap(8),
              const TravelStoryDeck(),
              const Gap(22),
              const SectionHeader(title: '旅行能力'),
              const Gap(8),
              TravelServiceGrid(
                onSelected: (action) =>
                    _openChat(context, ref, initialPrompt: action.prompt),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class ZTripConversationDrawer extends StatelessWidget {
  final AsyncValue<List<dynamic>> conversations;
  final VoidCallback onNewConversation;
  final void Function(String id, String title) onOpen;
  final ValueChanged<String> onDelete;
  final Future<void> Function() onRefresh;

  const ZTripConversationDrawer({
    super.key,
    required this.conversations,
    required this.onNewConversation,
    required this.onOpen,
    required this.onDelete,
    required this.onRefresh,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return SafeArea(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 18, 22, 18),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                const ZTripBrandMark(size: 42),
                const Gap(10),
                Expanded(
                  child: Text(
                    '简旅',
                    style: Theme.of(context).textTheme.titleLarge?.copyWith(
                      color: colorScheme.onPrimaryContainer,
                      fontWeight: FontWeight.w900,
                    ),
                  ),
                ),
              ],
            ),
            const Gap(8),
            Text(
              '历史会话和新旅程都在这里。',
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                color: colorScheme.onSurfaceVariant,
              ),
            ),
            const Gap(18),
            SizedBox(
              width: double.infinity,
              child: FilledButton.icon(
                key: const Key('drawer_new_conversation'),
                onPressed: onNewConversation,
                icon: const Icon(Icons.add_rounded),
                label: const Text('新建对话'),
              ),
            ),
            const Gap(20),
            Row(
              children: [
                Expanded(
                  child: Text(
                    '最近会话',
                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                      color: colorScheme.onSurface,
                      fontWeight: FontWeight.w800,
                    ),
                  ),
                ),
                IconButton(
                  tooltip: '刷新会话',
                  onPressed: () => onRefresh(),
                  icon: const Icon(Icons.refresh_rounded),
                ),
              ],
            ),
            const Gap(8),
            Expanded(
              child: RefreshIndicator(
                onRefresh: onRefresh,
                child: conversations.when(
                  loading: () => ListView(
                    physics: const AlwaysScrollableScrollPhysics(),
                    children: const [_ConversationLoading()],
                  ),
                  error: (e, stackTrace) {
                    final error = AppError.from(
                      e,
                      area: 'CONV-DRAWER',
                      stackTrace: stackTrace,
                      fallbackTitle: '会话加载失败',
                      fallbackMessage: '暂时无法加载会话列表，请稍后重试。',
                    );
                    return ListView(
                      physics: const AlwaysScrollableScrollPhysics(),
                      children: [
                        AppErrorView(error: error, onRetry: onRefresh),
                      ],
                    );
                  },
                  data: (list) => ListView(
                    physics: const AlwaysScrollableScrollPhysics(),
                    children: [
                      _ConversationSection(
                        conversations: list,
                        onOpen: onOpen,
                        onDelete: onDelete,
                      ),
                    ],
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

class _HomeHero extends StatelessWidget {
  final ValueChanged<String> onStart;

  const _HomeHero({required this.onStart});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return SizedBox(
      height: 328,
      child: ClipRRect(
        borderRadius: BorderRadius.circular(8),
        child: Stack(
          fit: StackFit.expand,
          children: [
            const TravelPhotoImage(
              photo: TravelPhotos.westLake,
              borderRadius: 0,
            ),
            DecoratedBox(
              decoration: BoxDecoration(
                gradient: LinearGradient(
                  begin: Alignment.topCenter,
                  end: Alignment.bottomCenter,
                  colors: [
                    colorScheme.scrim.withValues(alpha: 0.05),
                    colorScheme.scrim.withValues(alpha: 0.78),
                  ],
                ),
              ),
            ),
            Padding(
              padding: const EdgeInsets.all(18),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      const ZTripBrandMark(size: 42),
                      const Gap(10),
                      DecoratedBox(
                        decoration: BoxDecoration(
                          color: Colors.white.withValues(alpha: 0.9),
                          borderRadius: BorderRadius.circular(999),
                        ),
                        child: Padding(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 12,
                            vertical: 6,
                          ),
                          child: Text(
                            'AI 旅行助理',
                            style: Theme.of(context).textTheme.labelMedium
                                ?.copyWith(
                                  color: colorScheme.primary,
                                  fontWeight: FontWeight.w800,
                                ),
                          ),
                        ),
                      ),
                    ],
                  ),
                  const Spacer(),
                  Text(
                    '记录一路，也规划下一站',
                    style: Theme.of(context).textTheme.headlineMedium?.copyWith(
                      color: Colors.white,
                      fontWeight: FontWeight.w900,
                      height: 1.08,
                    ),
                  ),
                  const Gap(10),
                  Text(
                    '简旅把灵感、攻略、票务、天气和住宿整理成一条清楚的出行路线。',
                    style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                      color: Colors.white.withValues(alpha: 0.92),
                      height: 1.5,
                    ),
                  ),
                  const Gap(14),
                  FilledButton.icon(
                    onPressed: () => onStart(travelStarterPrompts.first),
                    icon: const Icon(Icons.route_rounded),
                    label: const Text('开始规划'),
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

class _ConversationSection extends StatelessWidget {
  final List<dynamic> conversations;
  final void Function(String id, String title) onOpen;
  final ValueChanged<String> onDelete;

  const _ConversationSection({
    required this.conversations,
    required this.onOpen,
    required this.onDelete,
  });

  @override
  Widget build(BuildContext context) {
    if (conversations.isEmpty) {
      return const _EmptyConversations();
    }

    return Column(
      children: [
        for (final conv in conversations)
          _ConversationTile(
            conversation: conv as Map<String, dynamic>,
            onOpen: onOpen,
            onDelete: onDelete,
          ),
      ],
    );
  }
}

class _ConversationTile extends StatelessWidget {
  final Map<String, dynamic> conversation;
  final void Function(String id, String title) onOpen;
  final ValueChanged<String> onDelete;

  const _ConversationTile({
    required this.conversation,
    required this.onOpen,
    required this.onDelete,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final id = conversation['conversation_id'] as String;
    final title = (conversation['title'] as String?) ?? '新的旅行会话';
    final updatedAt = _formatUpdatedAt(conversation['updated_at']);

    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Dismissible(
        key: Key(id),
        direction: DismissDirection.endToStart,
        background: DecoratedBox(
          decoration: BoxDecoration(
            color: colorScheme.error,
            borderRadius: BorderRadius.circular(8),
          ),
          child: const Align(
            alignment: Alignment.centerRight,
            child: Padding(
              padding: EdgeInsets.only(right: 16),
              child: Icon(Icons.delete_rounded, color: Colors.white),
            ),
          ),
        ),
        confirmDismiss: (_) async {
          return await showDialog<bool>(
            context: context,
            builder: (ctx) => AlertDialog(
              title: const Text('删除会话？'),
              content: const Text('删除后无法恢复。'),
              actions: [
                TextButton(
                  onPressed: () => Navigator.pop(ctx, false),
                  child: const Text('取消'),
                ),
                TextButton(
                  onPressed: () => Navigator.pop(ctx, true),
                  child: const Text('删除'),
                ),
              ],
            ),
          );
        },
        onDismissed: (_) => onDelete(id),
        child: Card(
          child: ListTile(
            leading: CircleAvatar(
              backgroundColor: colorScheme.secondaryContainer,
              foregroundColor: colorScheme.onSecondaryContainer,
              child: const Icon(Icons.forum_rounded),
            ),
            title: Text(
              title,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: const TextStyle(fontWeight: FontWeight.w700),
            ),
            subtitle: updatedAt == null ? null : Text(updatedAt),
            trailing: const Icon(Icons.chevron_right_rounded),
            onTap: () => onOpen(id, title),
          ),
        ),
      ),
    );
  }

  String? _formatUpdatedAt(Object? value) {
    final text = value?.toString();
    if (text == null || text.isEmpty) return null;
    return text.length >= 19 ? text.substring(0, 19) : text;
  }
}

class _EmptyConversations extends StatelessWidget {
  const _EmptyConversations();

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(18),
        child: Column(
          children: [
            Icon(
              Icons.travel_explore_rounded,
              size: 44,
              color: colorScheme.primary,
            ),
            const Gap(10),
            Text(
              '还没有会话',
              style: Theme.of(
                context,
              ).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.w800),
            ),
            const Gap(6),
            Text(
              '从上面的旅行问题开始，简旅会帮你把想法变成路线。',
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

class _ConversationLoading extends StatelessWidget {
  const _ConversationLoading();

  @override
  Widget build(BuildContext context) {
    return const Card(
      child: Padding(
        padding: EdgeInsets.all(18),
        child: Row(
          children: [
            SizedBox(
              width: 20,
              height: 20,
              child: CircularProgressIndicator(strokeWidth: 2),
            ),
            Gap(12),
            Text('正在同步最近会话...'),
          ],
        ),
      ),
    );
  }
}
