class TripChoicesPayload {
  final List<TripChoice> choices;

  const TripChoicesPayload({required this.choices});

  factory TripChoicesPayload.fromJson(Map<String, dynamic> json) {
    final raw = json['choices'] as List? ?? const [];
    return TripChoicesPayload(
      choices: raw
          .whereType<Map>()
          .map((item) => TripChoice.fromJson(Map<String, dynamic>.from(item)))
          .where((item) => item.isValid)
          .toList(),
    );
  }

  Map<String, Object?> toJson() => {
    'choices': choices.map((item) => item.toJson()).toList(),
  };

  String get testText {
    return choices
        .map(
          (item) =>
              '${item.index}. ${item.place} ${item.category} ${item.time} ${item.duration}',
        )
        .join('\n');
  }
}

class TripChoice {
  final String place;
  final int index;
  final String category;
  final String time;
  final String duration;

  const TripChoice({
    required this.place,
    required this.index,
    required this.category,
    required this.time,
    required this.duration,
  });

  factory TripChoice.fromJson(Map<String, dynamic> json) {
    return TripChoice(
      place: json['place'] as String? ?? '',
      index: _intValue(json['index']),
      category: json['category'] as String? ?? '',
      time: json['time'] as String? ?? '',
      duration: json['duration'] as String? ?? '',
    );
  }

  bool get isValid =>
      place.trim().isNotEmpty &&
      index > 0 &&
      category.trim().isNotEmpty &&
      time.trim().isNotEmpty &&
      duration.trim().isNotEmpty;

  Map<String, Object?> toJson() => {
    'place': place,
    'index': index,
    'category': category,
    'time': time,
    'duration': duration,
  };
}

int _intValue(Object? value) {
  if (value is int) return value;
  if (value is num) return value.toInt();
  if (value is String) return int.tryParse(value) ?? 0;
  return 0;
}
