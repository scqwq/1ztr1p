import 'dart:convert';

import 'package:f_1ztrip/models/local_message.dart';
import 'package:shared_preferences/shared_preferences.dart';

class LocalMessageStore {
  static const messagesKey = 'ztrip_local_messages_v1';
  static const notificationsEnabledKey = 'ztrip_notifications_enabled_v1';

  final Future<SharedPreferences> Function() _prefsFactory;

  const LocalMessageStore({Future<SharedPreferences> Function()? prefsFactory})
    : _prefsFactory = prefsFactory ?? SharedPreferences.getInstance;

  Future<List<LocalMessage>> loadMessages() async {
    final prefs = await _prefsFactory();
    final raw = prefs.getString(messagesKey);
    if (raw == null || raw.trim().isEmpty) return [];
    try {
      final decoded = jsonDecode(raw);
      if (decoded is! List) return [];
      final messages = decoded
          .whereType<Map>()
          .map((item) => LocalMessage.fromJson(Map<String, dynamic>.from(item)))
          .where((message) => message.id.isNotEmpty)
          .toList();
      messages.sort((a, b) => b.createdAt.compareTo(a.createdAt));
      return messages;
    } catch (_) {
      return [];
    }
  }

  Future<void> saveMessages(List<LocalMessage> messages) async {
    final prefs = await _prefsFactory();
    final sorted = [...messages]
      ..sort((a, b) => b.createdAt.compareTo(a.createdAt));
    await prefs.setString(
      messagesKey,
      jsonEncode(sorted.map((message) => message.toJson()).toList()),
    );
  }

  Future<bool> loadNotificationsEnabled() async {
    final prefs = await _prefsFactory();
    return prefs.getBool(notificationsEnabledKey) ?? false;
  }

  Future<void> saveNotificationsEnabled(bool enabled) async {
    final prefs = await _prefsFactory();
    await prefs.setBool(notificationsEnabledKey, enabled);
  }
}
