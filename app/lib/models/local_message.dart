import 'dart:convert';

class LocalMessage {
  final String id;
  final String type;
  final String title;
  final String body;
  final DateTime createdAt;
  final DateTime? readAt;
  final String sourceId;
  final String sourceStatus;
  final Map<String, dynamic> payload;

  const LocalMessage({
    required this.id,
    required this.type,
    required this.title,
    required this.body,
    required this.createdAt,
    required this.sourceId,
    required this.sourceStatus,
    required this.payload,
    this.readAt,
  });

  bool get isRead => readAt != null;

  LocalMessage copyWith({DateTime? readAt, bool clearReadAt = false}) {
    return LocalMessage(
      id: id,
      type: type,
      title: title,
      body: body,
      createdAt: createdAt,
      readAt: clearReadAt ? null : readAt ?? this.readAt,
      sourceId: sourceId,
      sourceStatus: sourceStatus,
      payload: payload,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'type': type,
      'title': title,
      'body': body,
      'created_at': createdAt.toIso8601String(),
      'read_at': readAt?.toIso8601String(),
      'source_id': sourceId,
      'source_status': sourceStatus,
      'payload': payload,
    };
  }

  String encodePayload() => jsonEncode(payload);

  factory LocalMessage.fromJson(Map<String, dynamic> json) {
    return LocalMessage(
      id: json['id'] as String? ?? '',
      type: json['type'] as String? ?? 'general',
      title: json['title'] as String? ?? '',
      body: json['body'] as String? ?? '',
      createdAt:
          DateTime.tryParse(json['created_at']?.toString() ?? '') ??
          DateTime.fromMillisecondsSinceEpoch(0),
      readAt: DateTime.tryParse(json['read_at']?.toString() ?? ''),
      sourceId: json['source_id'] as String? ?? '',
      sourceStatus: json['source_status'] as String? ?? '',
      payload: json['payload'] is Map
          ? Map<String, dynamic>.from(json['payload'] as Map)
          : const {},
    );
  }
}
