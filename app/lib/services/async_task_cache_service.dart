import 'dart:convert';

import 'package:hive/hive.dart';

class AsyncTaskCacheService {
  static const boxName = 'ztrip_async_task_cache_v1';
  static const defaultTtl = Duration(minutes: 5);

  final String cacheBoxName;
  final Duration ttl;
  final DateTime Function() _now;

  bool _unavailable = false;

  AsyncTaskCacheService({
    this.cacheBoxName = boxName,
    this.ttl = defaultTtl,
    DateTime Function()? now,
  }) : _now = now ?? DateTime.now;

  static String listKey({required int page, required int pageSize}) {
    return 'list:$page:$pageSize';
  }

  static String taskKey(String asyncId) => 'task:$asyncId';

  Future<Map<String, dynamic>?> readListData({
    required int page,
    required int pageSize,
  }) {
    return _readPayload(listKey(page: page, pageSize: pageSize));
  }

  Future<Map<String, dynamic>?> readTaskData(String asyncId) {
    return _readPayload(taskKey(asyncId));
  }

  Future<void> writeListData({
    required int page,
    required int pageSize,
    required Map<String, dynamic> data,
  }) async {
    await _writePayload(listKey(page: page, pageSize: pageSize), data);
    final rawTasks = data['tasks'] as List? ?? const [];
    for (final item in rawTasks.whereType<Map>()) {
      await writeTaskData(Map<String, dynamic>.from(item));
    }
  }

  Future<void> writeTaskData(Map<String, dynamic> data) async {
    final asyncId = (data['async_id'] as String? ?? '').trim();
    if (asyncId.isEmpty) return;
    await _writePayload(taskKey(asyncId), data);
  }

  Future<void> upsertTaskInCachedLists(Map<String, dynamic> data) async {
    final asyncId = (data['async_id'] as String? ?? '').trim();
    if (asyncId.isEmpty) return;
    final box = await _box();
    if (box == null) return;

    for (final key in box.keys.whereType<String>().where(
      (key) => key.startsWith('list:'),
    )) {
      final payload = await _readPayload(key);
      if (payload == null) continue;
      final rawTasks = payload['tasks'] as List? ?? const [];
      final tasks = rawTasks
          .whereType<Map>()
          .map((item) => Map<String, dynamic>.from(item))
          .toList();
      final index = tasks.indexWhere((item) => item['async_id'] == asyncId);
      if (index == -1) {
        if (!_isFirstPageListKey(key)) continue;
        tasks.insert(0, Map<String, dynamic>.from(data));
      } else {
        tasks[index] = Map<String, dynamic>.from(data);
      }
      payload['tasks'] = tasks;
      await _writePayload(key, payload);
    }
  }

  Future<void> deleteTask(String asyncId) async {
    final id = asyncId.trim();
    if (id.isEmpty) return;
    final box = await _box();
    if (box == null) return;

    await box.delete(taskKey(id));
    for (final key in box.keys.whereType<String>().where(
      (key) => key.startsWith('list:'),
    )) {
      final payload = await _readPayload(key);
      if (payload == null) continue;
      final rawTasks = payload['tasks'] as List? ?? const [];
      final tasks = rawTasks
          .whereType<Map>()
          .map((item) => Map<String, dynamic>.from(item))
          .where((item) => item['async_id'] != id)
          .toList();
      payload['tasks'] = tasks;
      await _writePayload(key, payload);
    }
  }

  Future<Map<String, dynamic>?> _readPayload(String key) async {
    final box = await _box();
    if (box == null) return null;
    try {
      final entry = box.get(key);
      if (entry is! Map) {
        if (entry != null) await box.delete(key);
        return null;
      }
      final cachedAt = DateTime.tryParse(entry['cached_at']?.toString() ?? '');
      if (cachedAt == null || _now().difference(cachedAt) > ttl) {
        await box.delete(key);
        return null;
      }
      final payload = entry['payload'];
      if (payload is! Map) {
        await box.delete(key);
        return null;
      }
      return _jsonMap(Map<String, dynamic>.from(payload));
    } catch (_) {
      await box.delete(key);
      return null;
    }
  }

  Future<void> _writePayload(String key, Map<String, dynamic> payload) async {
    final box = await _box();
    if (box == null) return;
    try {
      await box.put(key, {
        'cached_at': _now().toIso8601String(),
        'payload': _jsonMap(payload),
      });
    } catch (_) {}
  }

  Future<Box<dynamic>?> _box() async {
    if (_unavailable) return null;
    try {
      if (Hive.isBoxOpen(cacheBoxName)) {
        return Hive.box<dynamic>(cacheBoxName);
      }
      return await Hive.openBox<dynamic>(cacheBoxName);
    } catch (_) {
      _unavailable = true;
      return null;
    }
  }

  Map<String, dynamic> _jsonMap(Map<String, dynamic> value) {
    return Map<String, dynamic>.from(jsonDecode(jsonEncode(value)) as Map);
  }

  bool _isFirstPageListKey(String key) {
    final parts = key.split(':');
    return parts.length >= 2 && parts[1] == '1';
  }
}
