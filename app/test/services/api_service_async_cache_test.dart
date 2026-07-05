import 'dart:io';

import 'package:dio/dio.dart';
import 'package:f_1ztrip/services/api_service.dart';
import 'package:f_1ztrip/services/async_task_cache_service.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:hive/hive.dart';

void main() {
  late Directory tempDir;
  var boxIndex = 0;

  setUpAll(() async {
    tempDir = await Directory.systemTemp.createTemp('ztrip_api_cache_test_');
    Hive.init(tempDir.path);
  });

  tearDownAll(() async {
    await Hive.close();
    await tempDir.delete(recursive: true);
  });

  AsyncTaskCacheService cache() {
    boxIndex += 1;
    return AsyncTaskCacheService(cacheBoxName: 'api_cache_test_$boxIndex');
  }

  test('listAsyncTasks reuses cached list payload', () async {
    var requests = 0;
    final api = ApiService(asyncTaskCache: cache());
    api.dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) {
          requests += 1;
          handler.resolve(_ok(options, _listPayload()));
        },
      ),
    );

    final first = await api.listAsyncTasks();
    final second = await api.listAsyncTasks();

    expect(first.tasks.single.title, '杭州周末计划');
    expect(second.tasks.single.title, '杭州周末计划');
    expect(requests, 1);
  });

  test('requests include 1zTrip user agent header', () async {
    late RequestOptions capturedOptions;
    final api = ApiService(asyncTaskCache: cache());
    api.dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) {
          capturedOptions = options;
          handler.resolve(_ok(options, _listPayload()));
        },
      ),
    );

    await api.listAsyncTasks();

    expect(capturedOptions.headers['User-Agent'], ApiService.clientUserAgent);
    expect(capturedOptions.headers['User-Agent'], contains('1zTrip'));
  });

  test('listAsyncTasks forceRefresh bypasses cached list payload', () async {
    var requests = 0;
    final api = ApiService(asyncTaskCache: cache());
    api.dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) {
          requests += 1;
          final title = requests == 1 ? '杭州周末计划' : '刷新后的杭州计划';
          handler.resolve(_ok(options, _listPayload(title: title)));
        },
      ),
    );

    final first = await api.listAsyncTasks();
    final cached = await api.listAsyncTasks();
    final refreshed = await api.listAsyncTasks(forceRefresh: true);

    expect(first.tasks.single.title, '杭州周末计划');
    expect(cached.tasks.single.title, '杭州周末计划');
    expect(refreshed.tasks.single.title, '刷新后的杭州计划');
    expect(requests, 2);
  });

  test('getAsyncTask reuses completed task cache', () async {
    var requests = 0;
    final api = ApiService(asyncTaskCache: cache());
    api.dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) {
          requests += 1;
          handler.resolve(_ok(options, _taskPayload('done-task')));
        },
      ),
    );

    final first = await api.getAsyncTask('done-task');
    final second = await api.getAsyncTask('done-task');

    expect(first.status, 'succeeded');
    expect(second.status, 'succeeded');
    expect(requests, 1);
  });

  test('getAsyncTask refreshes running task cache', () async {
    var requests = 0;
    final api = ApiService(asyncTaskCache: cache());
    api.dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) {
          requests += 1;
          final status = requests == 1 ? 'running' : 'succeeded';
          handler.resolve(_ok(options, _taskPayload('running-task', status)));
        },
      ),
    );

    final first = await api.getAsyncTask('running-task');
    final second = await api.getAsyncTask('running-task');

    expect(first.status, 'running');
    expect(second.status, 'succeeded');
    expect(requests, 2);
  });
}

Response<Map<String, Object?>> _ok(
  RequestOptions options,
  Map<String, dynamic> data,
) {
  return Response<Map<String, Object?>>(
    requestOptions: options,
    data: {'errcode': 0, 'errmsg': 'success', 'data': data},
    statusCode: 200,
  );
}

Map<String, dynamic> _listPayload({String title = '杭州周末计划'}) {
  return {
    'tasks': [_taskPayload('task-1', 'succeeded', title)],
    'pagination': {'page': 1, 'page_size': 20, 'total': 1, 'total_pages': 1},
  };
}

Map<String, dynamic> _taskPayload(
  String asyncId, [
  String status = 'succeeded',
  String title = '杭州周末计划',
]) {
  return {
    'async_id': asyncId,
    'plan_type': 'trip_async_plan',
    'status': status,
    'title': title,
    'chunks': [],
    'result': status == 'succeeded' ? '西湖和灵隐寺。' : '',
  };
}
