import 'package:f_1ztrip/providers/message_center_provider.dart';
import 'package:f_1ztrip/services/api_service.dart';
import 'package:f_1ztrip/services/local_notification_service.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  setUp(() {
    SharedPreferences.setMockInitialValues({});
  });

  test('records async task result once', () async {
    final notifications = _FakeNotificationService(permissionGranted: true);
    final container = ProviderContainer(
      overrides: [
        localNotificationServiceProvider.overrideWithValue(notifications),
      ],
    );
    addTearDown(container.dispose);

    final notifier = container.read(messageCenterProvider.notifier);
    final task = AsyncTask(
      asyncId: 'async-1',
      status: 'succeeded',
      chunks: const [],
      result: '完成',
      updatedAt: DateTime.parse('2026-06-30T10:20:00+08:00'),
    );

    await notifier.recordAsyncTaskResult(task: task, title: '杭州两日游');
    await notifier.recordAsyncTaskResult(task: task, title: '杭州两日游');

    final state = await container.read(messageCenterProvider.future);
    expect(state.messages, hasLength(1));
    expect(state.messages.single.title, '规划完成');
    expect(state.messages.single.body, contains('杭州两日游'));
    expect(notifications.shownPayloads, isEmpty);
  });

  test('shows notification when enabled and permission granted', () async {
    SharedPreferences.setMockInitialValues({
      'ztrip_notifications_enabled_v1': true,
    });
    final notifications = _FakeNotificationService(permissionGranted: true);
    final container = ProviderContainer(
      overrides: [
        localNotificationServiceProvider.overrideWithValue(notifications),
      ],
    );
    addTearDown(container.dispose);

    final notifier = container.read(messageCenterProvider.notifier);
    final task = AsyncTask(
      asyncId: 'async-2',
      status: 'failed',
      chunks: const [],
      result: '',
      error: const AsyncTaskError(errcode: 60001, errmsg: 'llm service error'),
    );

    await notifier.recordAsyncTaskResult(task: task, title: '失败任务');

    final state = await container.read(messageCenterProvider.future);
    expect(state.messages.single.title, '规划失败');
    expect(state.messages.single.body, contains('大模型服务返回错误'));
    expect(notifications.shownPayloads, hasLength(1));
  });

  test('mark read, delete, and clear messages update local state', () async {
    final container = ProviderContainer(
      overrides: [
        localNotificationServiceProvider.overrideWithValue(
          _FakeNotificationService(permissionGranted: false),
        ),
      ],
    );
    addTearDown(container.dispose);

    final notifier = container.read(messageCenterProvider.notifier);
    final task = AsyncTask(
      asyncId: 'async-3',
      status: 'succeeded',
      chunks: const [],
      result: '完成',
    );

    await notifier.recordAsyncTaskResult(task: task, title: '待读消息');
    var state = await container.read(messageCenterProvider.future);
    expect(state.unreadCount, 1);

    await notifier.markAllRead();
    state = container.read(messageCenterProvider).value!;
    expect(state.unreadCount, 0);

    await notifier.deleteMessage('async_task:async-3:succeeded');
    state = container.read(messageCenterProvider).value!;
    expect(state.messages, isEmpty);

    await notifier.recordAsyncTaskResult(
      task: AsyncTask(
        asyncId: 'async-4',
        status: 'succeeded',
        chunks: const [],
        result: '完成',
      ),
      title: '清空消息',
    );
    await notifier.clearMessages();
    state = container.read(messageCenterProvider).value!;
    expect(state.messages, isEmpty);
  });
}

class _FakeNotificationService extends LocalNotificationService {
  final bool permissionGranted;
  final List<String> shownPayloads = [];

  _FakeNotificationService({required this.permissionGranted}) : super.test();

  @override
  Future<bool> areNotificationsEnabled() async => permissionGranted;

  @override
  Future<bool> requestPermission() async => permissionGranted;

  @override
  Future<void> showTaskResult({
    required int id,
    required String title,
    required String body,
    required String payload,
  }) async {
    shownPayloads.add(payload);
  }
}
