import 'dart:io';

import 'package:f_1ztrip/services/async_task_cache_service.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:hive/hive.dart';

void main() {
  late Directory tempDir;
  var boxIndex = 0;

  setUpAll(() async {
    tempDir = await Directory.systemTemp.createTemp('ztrip_hive_cache_test_');
    Hive.init(tempDir.path);
  });

  tearDownAll(() async {
    await Hive.close();
    await tempDir.delete(recursive: true);
  });

  AsyncTaskCacheService service({DateTime Function()? now}) {
    boxIndex += 1;
    return AsyncTaskCacheService(
      cacheBoxName: 'async_task_cache_test_$boxIndex',
      now: now,
    );
  }

  test('stores and reads list and task payloads', () async {
    final cache = service();

    await cache.writeListData(page: 1, pageSize: 20, data: _listPayload());

    final list = await cache.readListData(page: 1, pageSize: 20);
    final task = await cache.readTaskData('task-1');

    expect(list?['tasks'], isA<List>());
    expect((list?['tasks'] as List).length, 1);
    expect(task?['title'], '杭州周末计划');
  });

  test('expires stale entries', () async {
    final start = DateTime(2026, 7, 3, 10);
    final cache = service(now: () => start);

    await cache.writeTaskData(_taskPayload('stale-task'));

    final fresh = await cache.readTaskData('stale-task');
    expect(fresh, isNotNull);

    final expiredCache = AsyncTaskCacheService(
      cacheBoxName: cache.cacheBoxName,
      now: () => start.add(const Duration(minutes: 6)),
    );
    final expired = await expiredCache.readTaskData('stale-task');

    expect(expired, isNull);
  });

  test('deletes task detail and removes it from cached lists', () async {
    final cache = service();

    await cache.writeListData(page: 1, pageSize: 20, data: _listPayload());
    await cache.deleteTask('task-1');

    final task = await cache.readTaskData('task-1');
    final list = await cache.readListData(page: 1, pageSize: 20);
    final tasks = list?['tasks'] as List? ?? const [];

    expect(task, isNull);
    expect(tasks, isEmpty);
  });

  test('ignores and removes corrupted cache entries', () async {
    final cache = service();
    final box = await Hive.openBox<dynamic>(cache.cacheBoxName);
    await box.put(AsyncTaskCacheService.taskKey('broken'), {
      'cached_at': DateTime.now().toIso8601String(),
      'payload': 'not a map',
    });

    final task = await cache.readTaskData('broken');

    expect(task, isNull);
    expect(box.get(AsyncTaskCacheService.taskKey('broken')), isNull);
  });
}

Map<String, dynamic> _listPayload() {
  return {
    'tasks': [_taskPayload('task-1')],
    'pagination': {'page': 1, 'page_size': 20, 'total': 1, 'total_pages': 1},
  };
}

Map<String, dynamic> _taskPayload(String asyncId) {
  return {
    'async_id': asyncId,
    'plan_type': 'trip_async_plan',
    'status': 'succeeded',
    'title': '杭州周末计划',
    'chunks': [],
    'result': '西湖和灵隐寺。',
  };
}
