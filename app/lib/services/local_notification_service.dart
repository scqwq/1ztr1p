import 'dart:async';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:f_1ztrip/logging/app_logger.dart';
import 'package:flutter_local_notifications/flutter_local_notifications.dart';

class LocalNotificationService {
  static final _log = AppLogger.forModule('Notification');
  static const channelId = 'ztrip_task_results';
  static const channelName = '规划任务结果';
  static const channelDescription = '异步规划任务完成或失败时的本地通知';

  final FlutterLocalNotificationsPlugin? _plugin;
  final _tapController = StreamController<String>.broadcast();
  bool _initialized = false;

  LocalNotificationService({FlutterLocalNotificationsPlugin? plugin})
    : _plugin = plugin ?? FlutterLocalNotificationsPlugin();

  @protected
  LocalNotificationService.test() : _plugin = null;

  Stream<String> get notificationTaps => _tapController.stream;

  Future<void> initialize() async {
    if (_initialized) return;
    final plugin = _plugin;
    if (plugin == null) {
      _initialized = true;
      return;
    }
    const android = AndroidInitializationSettings('ic_stat_ztrip');
    const darwin = DarwinInitializationSettings(
      requestAlertPermission: false,
      requestBadgePermission: false,
      requestSoundPermission: false,
    );
    const settings = InitializationSettings(android: android, iOS: darwin);
    try {
      await plugin.initialize(
        settings: settings,
        onDidReceiveNotificationResponse: (response) {
          final payload = response.payload;
          if (payload != null && payload.isNotEmpty) {
            _tapController.add(payload);
          }
        },
      );
      _initialized = true;
    } catch (error, stackTrace) {
      _log.severe('Local notification init failed', error, stackTrace);
    }
  }

  Future<bool> areNotificationsEnabled() async {
    await initialize();
    final plugin = _plugin;
    if (plugin == null) return false;
    if (kIsWeb) return false;
    try {
      if (Platform.isAndroid) {
        return await plugin
                .resolvePlatformSpecificImplementation<
                  AndroidFlutterLocalNotificationsPlugin
                >()
                ?.areNotificationsEnabled() ??
            false;
      }
      if (Platform.isIOS) {
        final enabled = await plugin
            .resolvePlatformSpecificImplementation<
              IOSFlutterLocalNotificationsPlugin
            >()
            ?.checkPermissions();
        return enabled?.isEnabled ?? false;
      }
    } catch (error, stackTrace) {
_log.warning('Local notification permission check failed', error, stackTrace);
    }
    return true;
  }

  Future<bool> requestPermission() async {
    await initialize();
    final plugin = _plugin;
    if (plugin == null) return false;
    if (kIsWeb) return false;
    try {
      if (Platform.isAndroid) {
        return await plugin
                .resolvePlatformSpecificImplementation<
                  AndroidFlutterLocalNotificationsPlugin
                >()
                ?.requestNotificationsPermission() ??
            false;
      }
      if (Platform.isIOS) {
        return await plugin
                .resolvePlatformSpecificImplementation<
                  IOSFlutterLocalNotificationsPlugin
                >()
                ?.requestPermissions(alert: true, badge: true, sound: true) ??
            false;
      }
    } catch (error, stackTrace) {
_log.warning('Local notification permission request failed', error, stackTrace);
    }
    return true;
  }

  Future<void> showTaskResult({
    required int id,
    required String title,
    required String body,
    required String payload,
  }) async {
    await initialize();
    final plugin = _plugin;
    if (plugin == null) return;
    const android = AndroidNotificationDetails(
      channelId,
      channelName,
      channelDescription: channelDescription,
      importance: Importance.max,
      priority: Priority.high,
      ticker: '简旅任务结果',
    );
    const darwin = DarwinNotificationDetails(
      threadIdentifier: 'ztrip_task_results',
    );
    const details = NotificationDetails(android: android, iOS: darwin);
    try {
      await plugin.show(
        id: id,
        title: title,
        body: body,
        notificationDetails: details,
        payload: payload,
      );
    } catch (error, stackTrace) {
      _log.severe('Local notification show failed', error, stackTrace);
    }
  }

  void dispose() {
    _tapController.close();
  }
}
