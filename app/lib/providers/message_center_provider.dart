import 'dart:convert';

import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/logging/app_logger.dart';
import 'package:f_1ztrip/models/local_message.dart';
import 'package:f_1ztrip/services/api_error.dart';
import 'package:f_1ztrip/services/api_service.dart';
import 'package:f_1ztrip/services/local_message_store.dart';
import 'package:f_1ztrip/services/local_notification_service.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

final localMessageStoreProvider = Provider<LocalMessageStore>((ref) {
  return const LocalMessageStore();
});

final localNotificationServiceProvider = Provider<LocalNotificationService>((
  ref,
) {
  final service = LocalNotificationService();
  ref.onDispose(service.dispose);
  return service;
});

final messageCenterProvider =
    AsyncNotifierProvider<MessageCenterNotifier, MessageCenterState>(() {
      return MessageCenterNotifier();
    });

class MessageCenterState {
  final List<LocalMessage> messages;
  final bool notificationsEnabled;
  final bool systemPermissionGranted;

  const MessageCenterState({
    required this.messages,
    required this.notificationsEnabled,
    required this.systemPermissionGranted,
  });

  int get unreadCount => messages.where((message) => !message.isRead).length;

  MessageCenterState copyWith({
    List<LocalMessage>? messages,
    bool? notificationsEnabled,
    bool? systemPermissionGranted,
  }) {
    return MessageCenterState(
      messages: messages ?? this.messages,
      notificationsEnabled: notificationsEnabled ?? this.notificationsEnabled,
      systemPermissionGranted:
          systemPermissionGranted ?? this.systemPermissionGranted,
    );
  }
}

class MessageCenterNotifier extends AsyncNotifier<MessageCenterState> {
  @override
  Future<MessageCenterState> build() async {
    final store = ref.read(localMessageStoreProvider);
    final notifications = ref.read(localNotificationServiceProvider);
    final messages = await store.loadMessages();
    final enabled = await store.loadNotificationsEnabled();
    final granted = await notifications.areNotificationsEnabled();
    return MessageCenterState(
      messages: messages,
      notificationsEnabled: enabled,
      systemPermissionGranted: granted,
    );
  }

  Future<void> refreshPermissionStatus() async {
    final current = await _readyState();
    final granted = await ref
        .read(localNotificationServiceProvider)
        .areNotificationsEnabled();
    state = AsyncData(current.copyWith(systemPermissionGranted: granted));
  }

  Future<bool> requestSystemPermission() async {
    final current = await _readyState();
    final granted = await ref
        .read(localNotificationServiceProvider)
        .requestPermission();
    state = AsyncData(current.copyWith(systemPermissionGranted: granted));
    return granted;
  }

  Future<void> setNotificationsEnabled(bool enabled) async {
    var current = await _readyState();
    var granted = current.systemPermissionGranted;
    if (enabled && !granted) {
      granted = await ref
          .read(localNotificationServiceProvider)
          .requestPermission();
    }
    await ref.read(localMessageStoreProvider).saveNotificationsEnabled(enabled);
    current = await _readyState();
    state = AsyncData(
      current.copyWith(
        notificationsEnabled: enabled,
        systemPermissionGranted: granted,
      ),
    );
  }

  Future<LocalMessage?> recordAsyncTaskResult({
    required AsyncTask task,
    required String title,
  }) async {
    if (task.status != 'succeeded' && task.status != 'failed') return null;
    try {
      final current = await _readyState();
      final messageId = 'async_task:${task.asyncId}:${task.status}';
      if (current.messages.any((message) => message.id == messageId)) {
        return null;
      }

      final message = _messageFromTask(task: task, title: title);
      final messages = [message, ...current.messages];
      await ref.read(localMessageStoreProvider).saveMessages(messages);
      state = AsyncData(current.copyWith(messages: messages));

      if (current.notificationsEnabled && current.systemPermissionGranted) {
        await ref
            .read(localNotificationServiceProvider)
            .showTaskResult(
              id: message.id.hashCode & 0x7fffffff,
              title: message.title,
              body: message.body,
              payload: message.encodePayload(),
            );
      }
      return message;
    } catch (error, stackTrace) {
      AppLogger.forModule('MessageCenter').severe('Record local message failed', error, stackTrace);
      return null;
    }
  }

  Future<void> markRead(String id) async {
    final current = await _readyState();
    final now = DateTime.now();
    final messages = current.messages
        .map(
          (message) =>
              message.id == id ? message.copyWith(readAt: now) : message,
        )
        .toList();
    await _saveAndEmit(current, messages);
  }

  Future<void> markAllRead() async {
    final current = await _readyState();
    final now = DateTime.now();
    final messages = current.messages
        .map(
          (message) => message.isRead ? message : message.copyWith(readAt: now),
        )
        .toList();
    await _saveAndEmit(current, messages);
  }

  Future<void> deleteMessage(String id) async {
    final current = await _readyState();
    final messages = current.messages
        .where((message) => message.id != id)
        .toList();
    await _saveAndEmit(current, messages);
  }

  Future<void> clearMessages() async {
    final current = await _readyState();
    await _saveAndEmit(current, []);
  }

  Future<MessageCenterState> _readyState() async {
    final value = state.valueOrNull;
    if (value != null) return value;
    final next = await build();
    state = AsyncData(next);
    return next;
  }

  Future<void> _saveAndEmit(
    MessageCenterState current,
    List<LocalMessage> messages,
  ) async {
    await ref.read(localMessageStoreProvider).saveMessages(messages);
    state = AsyncData(current.copyWith(messages: messages));
  }

  LocalMessage _messageFromTask({
    required AsyncTask task,
    required String title,
  }) {
    final isSuccess = task.status == 'succeeded';
    final userTitle = title.trim().isEmpty ? '异步规划任务' : title.trim();
    final body = isSuccess
        ? '$userTitle 已经完成，可以查看规划结果。'
        : _failedTaskBody(task, userTitle);
    return LocalMessage(
      id: 'async_task:${task.asyncId}:${task.status}',
      type: 'async_task_result',
      title: isSuccess ? '规划完成' : '规划失败',
      body: body,
      createdAt: task.completedAt ?? task.updatedAt ?? DateTime.now(),
      sourceId: task.asyncId,
      sourceStatus: task.status,
      payload: {
        'route': 'async_plan',
        'async_id': task.asyncId,
        'title': userTitle,
        'status': task.status,
      },
    );
  }

  String _failedTaskBody(AsyncTask task, String title) {
    final taskError = task.error;
    if (taskError == null) {
      return '$title 执行失败，请稍后重试。';
    }
    final message = AppError.from(
      ApiEnvelopeException(
        errcode: taskError.errcode,
        errmsg: taskError.errmsg,
        data: null,
      ),
      area: 'ASYNC-TASK',
      fallbackTitle: '任务失败',
      fallbackMessage: '任务执行失败，请稍后重试。',
    ).userMessage;
    return '$title $message';
  }
}

Map<String, dynamic> decodeNotificationPayload(String payload) {
  try {
    final decoded = jsonDecode(payload);
    if (decoded is Map) return Map<String, dynamic>.from(decoded);
  } catch (_) {}
  return const {};
}
