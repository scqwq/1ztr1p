import 'package:f_1ztrip/models/local_message.dart';
import 'package:f_1ztrip/services/local_message_store.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  setUp(() {
    SharedPreferences.setMockInitialValues({});
  });

  test('LocalMessage serializes and deserializes JSON', () {
    final message = LocalMessage(
      id: 'async_task:task-1:succeeded',
      type: 'async_task_result',
      title: '规划完成',
      body: '杭州两日游 已经完成，可以查看规划结果。',
      createdAt: DateTime.parse('2026-06-30T10:20:00+08:00'),
      readAt: DateTime.parse('2026-06-30T10:30:00+08:00'),
      sourceId: 'task-1',
      sourceStatus: 'succeeded',
      payload: const {'route': 'async_plan', 'async_id': 'task-1'},
    );

    final decoded = LocalMessage.fromJson(message.toJson());

    expect(decoded.id, message.id);
    expect(decoded.type, message.type);
    expect(decoded.title, message.title);
    expect(decoded.body, message.body);
    expect(
      decoded.createdAt.toIso8601String(),
      message.createdAt.toIso8601String(),
    );
    expect(
      decoded.readAt?.toIso8601String(),
      message.readAt?.toIso8601String(),
    );
    expect(decoded.payload['async_id'], 'task-1');
  });

  test(
    'LocalMessageStore loads empty list and persists sorted messages',
    () async {
      final store = LocalMessageStore();

      expect(await store.loadMessages(), isEmpty);

      final older = _message(id: 'older', createdAt: DateTime(2026, 6, 29));
      final newer = _message(id: 'newer', createdAt: DateTime(2026, 6, 30));
      await store.saveMessages([older, newer]);

      final messages = await store.loadMessages();
      expect(messages.map((message) => message.id), ['newer', 'older']);
    },
  );

  test('LocalMessageStore persists notification enabled preference', () async {
    final store = LocalMessageStore();

    expect(await store.loadNotificationsEnabled(), isFalse);

    await store.saveNotificationsEnabled(true);

    expect(await store.loadNotificationsEnabled(), isTrue);
  });
}

LocalMessage _message({required String id, required DateTime createdAt}) {
  return LocalMessage(
    id: id,
    type: 'async_task_result',
    title: '规划完成',
    body: '任务完成',
    createdAt: createdAt,
    sourceId: id,
    sourceStatus: 'succeeded',
    payload: {'async_id': id},
  );
}
