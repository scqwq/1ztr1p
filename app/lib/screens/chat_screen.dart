import 'dart:async';
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/genui/catalog_items.dart';
import 'package:f_1ztrip/genui/genui_transport.dart';
import 'package:f_1ztrip/widgets/travel_ui.dart';
import 'package:gap/gap.dart';
import 'package:genui/genui.dart' as genui;
import 'package:gpt_markdown/gpt_markdown.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';

class ChatScreen extends ConsumerStatefulWidget {
  final String? conversationId;
  final String? title;
  final String? initialPrompt;

  const ChatScreen({
    super.key,
    this.conversationId,
    this.title,
    this.initialPrompt,
  });

  @override
  ConsumerState<ChatScreen> createState() => _ChatScreenState();
}

class _ChatScreenState extends ConsumerState<ChatScreen> {
  final _textController = TextEditingController();
  final _scrollController = ScrollController();
  final List<_ChatEntry> _entries = [];
  late final genui.SurfaceController _surfaceController;
  late final GenuiTransport _transport;
  late final genui.Conversation _conversation;
  StreamSubscription<genui.ConversationEvent>? _conversationSubscription;
  String? _conversationId;
  int? _activeAssistantEntryIndex;
  bool _isLoading = false;

  @override
  void initState() {
    super.initState();
    _conversationId = widget.conversationId;
    final initialPrompt = widget.initialPrompt?.trim();
    if (initialPrompt != null && initialPrompt.isNotEmpty) {
      _textController.text = initialPrompt;
      _textController.selection = TextSelection.collapsed(
        offset: initialPrompt.length,
      );
    }
    _surfaceController = genui.SurfaceController(catalogs: [travelCatalog()]);
    _transport = GenuiTransport(
      apiService: ref.read(apiServiceProvider),
      conversationId: _conversationId,
      onConversationId: (id) {
        _conversationId = id;
      },
    );
    _conversation = genui.Conversation(
      controller: _surfaceController,
      transport: _transport.adapter,
    );
    _conversationSubscription = _conversation.events.listen(
      _handleConversationEvent,
      onError: _handleConversationStreamError,
    );
    if (_conversationId != null) {
      _loadHistory();
    }
  }

  @override
  void dispose() {
    _conversationSubscription?.cancel();
    _textController.dispose();
    _scrollController.dispose();
    _conversation.dispose();
    _surfaceController.dispose();
    _transport.dispose();
    super.dispose();
  }

  void _handleConversationEvent(genui.ConversationEvent event) {
    if (!mounted) return;

    if (event is genui.ConversationSurfaceAdded) {
      setState(() => _entries.add(_ChatEntry.surface(event.surfaceId)));
      _scrollToBottom();
    } else if (event is genui.ConversationSurfaceRemoved) {
      setState(() {
        _entries.removeWhere((entry) => entry.surfaceId == event.surfaceId);
      });
    } else if (event is genui.ConversationContentReceived) {
      setState(() => _appendAssistantText(event.text));
      _scrollToBottom();
    } else if (event is genui.ConversationWaiting) {
      setState(() {
        _activeAssistantEntryIndex = null;
        _isLoading = true;
      });
    } else if (event is genui.ConversationError) {
      final error = AppError.from(
        event.error,
        area: 'CHAT-GENUI-EVENT',
        fallbackTitle: '消息处理失败',
        fallbackMessage: '助手返回的内容暂时无法处理，请稍后重试。',
      );
      logAppError(error);
      setState(() {
        _activeAssistantEntryIndex = null;
        _isLoading = false;
        _entries.add(
          _ChatEntry.message(
            _ChatMessage(role: 'assistant', content: error.displayMessage),
          ),
        );
      });
      _scrollToBottom();
    }
  }

  void _handleConversationStreamError(Object error, StackTrace stackTrace) {
    if (!mounted) return;
    final appError = AppError.from(
      error,
      area: 'CHAT-GENUI-STREAM',
      stackTrace: stackTrace,
      fallbackTitle: '消息处理失败',
      fallbackMessage: '助手返回的内容暂时无法处理，请稍后重试。',
    );
    logAppError(appError);
    setState(() {
      _activeAssistantEntryIndex = null;
      _isLoading = false;
      _entries.add(
        _ChatEntry.message(
          _ChatMessage(role: 'assistant', content: appError.displayMessage),
        ),
      );
    });
    _scrollToBottom();
  }

  Future<void> _loadHistory() async {
    if (_conversationId == null) return;
    try {
      final api = ref.read(apiServiceProvider);
      final data = await api.getConversation(_conversationId!);
      final msgs = data['messages'] as List? ?? [];
      if (!mounted) return;
      setState(() {
        _entries.clear();
        _activeAssistantEntryIndex = null;
        for (final msg in msgs) {
          final role = msg['role'] as String;
          final content = _stripA2uiJsonBlocks(msg['content'] as String);
          if (content.trim().isEmpty) continue;
          _entries.add(
            _ChatEntry.message(_ChatMessage(role: role, content: content)),
          );
        }
      });
      _scrollToBottom();
    } catch (e, stackTrace) {
      final error = AppError.from(
        e,
        area: 'CHAT-HISTORY',
        stackTrace: stackTrace,
        fallbackTitle: '历史记录加载失败',
        fallbackMessage: '暂时无法加载这段会话的历史记录。',
      );
      logAppError(error);
    }
  }

  String _stripA2uiJsonBlocks(String content) {
    var sanitized = content;
    final fencedJsonPattern = RegExp(
      r'```(?:json)?\s*([\s\S]*?)\s*```',
      caseSensitive: false,
    );

    sanitized = sanitized.replaceAllMapped(fencedJsonPattern, (match) {
      final jsonText = match.group(1)?.trim() ?? '';
      return _isA2uiJson(jsonText) ? '' : match.group(0)!;
    });

    return sanitized.replaceAll(RegExp(r'\n{3,}'), '\n\n').trim();
  }

  bool _isA2uiJson(String value) {
    try {
      final decoded = jsonDecode(value);
      if (decoded is Map<String, dynamic>) {
        return _isA2uiJsonMap(decoded);
      }
      if (decoded is List) {
        return decoded.any((item) {
          return item is Map<String, dynamic> && _isA2uiJsonMap(item);
        });
      }
    } catch (_) {
      return false;
    }
    return false;
  }

  bool _isA2uiJsonMap(Map<String, dynamic> json) {
    return json['version'] == 'v0.9' &&
        (json.containsKey('createSurface') ||
            json.containsKey('updateComponents') ||
            json.containsKey('updateDataModel') ||
            json.containsKey('deleteSurface'));
  }

  void _scrollToBottom() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (_scrollController.hasClients) {
        _scrollController.animateTo(
          _scrollController.position.maxScrollExtent,
          duration: const Duration(milliseconds: 200),
          curve: Curves.easeOut,
        );
      }
    });
  }

  void _appendAssistantText(String text) {
    if (text.isEmpty) return;

    final activeIndex = _activeAssistantEntryIndex;
    if (activeIndex != null && activeIndex < _entries.length) {
      final activeMessage = _entries[activeIndex].message;
      if (activeMessage != null && activeMessage.role == 'assistant') {
        _entries[activeIndex] = _ChatEntry.message(
          _ChatMessage(
            role: 'assistant',
            content: activeMessage.content + text,
          ),
        );
        return;
      }
    }

    _activeAssistantEntryIndex = _entries.length;
    _entries.add(
      _ChatEntry.message(_ChatMessage(role: 'assistant', content: text)),
    );
  }

  Future<void> _sendMessage() async {
    final text = _textController.text.trim();
    if (text.isEmpty || _isLoading) return;

    setState(() {
      _activeAssistantEntryIndex = null;
      _entries.add(
        _ChatEntry.message(_ChatMessage(role: 'user', content: text)),
      );
      _isLoading = true;
    });
    _textController.clear();
    _scrollToBottom();

    try {
      await _conversation.sendRequest(genui.ChatMessage.user(text));
      if (mounted) {
        setState(() {
          _activeAssistantEntryIndex = null;
          _isLoading = false;
        });
      }
    } catch (e, stackTrace) {
      final error = AppError.from(
        e,
        area: 'CHAT-SEND',
        stackTrace: stackTrace,
        fallbackTitle: '消息发送失败',
        fallbackMessage: '消息没有发送成功，请稍后重试。',
      );
      logAppError(error);
      if (mounted) {
        setState(() {
          _activeAssistantEntryIndex = null;
          _entries.add(
            _ChatEntry.message(
              _ChatMessage(role: 'assistant', content: error.displayMessage),
            ),
          );
          _isLoading = false;
        });
        _scrollToBottom();
      }
    }
  }

  void _usePrompt(String prompt) {
    _textController.text = prompt;
    _textController.selection = TextSelection.collapsed(offset: prompt.length);
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Text(widget.title ?? '新的旅行'),
        actions: [
          IconButton(
            tooltip: '旅行能力',
            onPressed: () => _usePrompt('帮我安排一次三天两晚的旅行，先问我必要信息。'),
            icon: const Icon(Icons.auto_awesome_rounded),
          ),
        ],
      ),
      body: Column(
        children: [
          Expanded(
            child: _entries.isEmpty
                ? _TravelEmptyState(onPromptSelected: _usePrompt)
                : ListView.builder(
                    controller: _scrollController,
                    padding: const EdgeInsets.symmetric(
                      horizontal: 16,
                      vertical: 12,
                    ),
                    itemCount: _entries.length,
                    itemBuilder: (context, index) {
                      final entry = _entries[index];
                      final message = entry.message;
                      if (message != null) {
                        return _MessageBubble(message: message);
                      }
                      final surfaceId = entry.surfaceId;
                      if (surfaceId == null) return const SizedBox.shrink();
                      return Padding(
                        padding: const EdgeInsets.symmetric(vertical: 4),
                        child: genui.Surface(
                          surfaceContext: _surfaceController.contextFor(
                            surfaceId,
                          ),
                        ),
                      );
                    },
                  ),
          ),
          if (_isLoading) const _PlanningIndicator(),
          ZTripComposer(
            controller: _textController,
            isLoading: _isLoading,
            hintText: '问路线、车票、天气或酒店...',
            onSend: _sendMessage,
          ),
        ],
      ),
    );
  }
}

class _ChatEntry {
  final _ChatMessage? message;
  final String? surfaceId;

  _ChatEntry.message(this.message) : surfaceId = null;

  _ChatEntry.surface(this.surfaceId) : message = null;
}

class _ChatMessage {
  final String role;
  final String content;

  _ChatMessage({required this.role, required this.content});
}

class _MessageBubble extends StatelessWidget {
  final _ChatMessage message;

  const _MessageBubble({required this.message});

  @override
  Widget build(BuildContext context) {
    final isUser = message.role == 'user';
    final colorScheme = Theme.of(context).colorScheme;

    return Align(
      alignment: isUser ? Alignment.centerRight : Alignment.centerLeft,
      child: Container(
        margin: const EdgeInsets.symmetric(vertical: 5),
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 12),
        constraints: BoxConstraints(
          maxWidth: MediaQuery.of(context).size.width * 0.8,
        ),
        decoration: BoxDecoration(
          color: isUser ? colorScheme.primary : colorScheme.surfaceContainerLow,
          borderRadius: BorderRadius.only(
            topLeft: const Radius.circular(18),
            topRight: const Radius.circular(18),
            bottomLeft: Radius.circular(isUser ? 18 : 6),
            bottomRight: Radius.circular(isUser ? 6 : 18),
          ),
        ),
        child: DefaultTextStyle(
          style: Theme.of(context).textTheme.bodyMedium!.copyWith(
            color: isUser ? colorScheme.onPrimary : colorScheme.onSurface,
            height: 1.45,
          ),
          child: GptMarkdown(message.content),
        ),
      ),
    );
  }
}

class _TravelEmptyState extends StatelessWidget {
  final ValueChanged<String> onPromptSelected;

  const _TravelEmptyState({required this.onPromptSelected});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return ListView(
      padding: const EdgeInsets.fromLTRB(20, 24, 20, 16),
      children: [
        const SizedBox(
          height: 164,
          child: TravelPhotoCard(
            photo: TravelPhotos.highSpeedTrain,
            title: '简旅 Agent 已就绪',
            subtitle: '先说目的地，票务、天气、酒店和路线会在同一段会话里展开。',
            tag: '开始规划',
          ),
        ),
        const Gap(22),
        const Center(child: ZTripBrandMark(size: 56)),
        const Gap(18),
        Text(
          '把想法交给简旅 Agent',
          textAlign: TextAlign.center,
          style: Theme.of(
            context,
          ).textTheme.headlineSmall?.copyWith(fontWeight: FontWeight.w800),
        ),
        const Gap(8),
        Text(
          '像聊天一样描述出行需求，简旅会生成路线、票务、天气和可交互卡片。',
          textAlign: TextAlign.center,
          style: Theme.of(context).textTheme.bodyMedium?.copyWith(
            color: colorScheme.onSurfaceVariant,
            height: 1.5,
          ),
        ),
        const Gap(22),
        Wrap(
          alignment: WrapAlignment.center,
          spacing: 8,
          runSpacing: 8,
          children: [
            for (final prompt in travelStarterPrompts)
              ZTripPromptChip(label: prompt, onSelected: onPromptSelected),
          ],
        ),
      ],
    );
  }
}

class _PlanningIndicator extends StatelessWidget {
  const _PlanningIndicator();

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 6, 16, 4),
      child: Row(
        children: [
          SizedBox(
            height: 16,
            width: 16,
            child: CircularProgressIndicator(
              strokeWidth: 2,
              color: colorScheme.primary,
            ),
          ),
          const Gap(8),
          Text(
            '简旅正在规划...',
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
              color: colorScheme.onSurfaceVariant,
            ),
          ),
        ],
      ),
    );
  }
}
