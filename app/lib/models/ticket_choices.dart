class TicketChoicesPayload {
  final List<TicketChoice> choices;

  const TicketChoicesPayload({required this.choices});

  factory TicketChoicesPayload.fromJson(Map<String, dynamic> json) {
    final raw = json['choices'] as List? ?? const [];
    return TicketChoicesPayload(
      choices: raw
          .whereType<Map>()
          .map((item) => TicketChoice.fromJson(Map<String, dynamic>.from(item)))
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
          (item) => [
            '${item.dest} -> ${item.arrival}',
            item.time,
            item.trainNumber,
            item.seat,
            item.price,
            item.duration,
            item.risk,
            item.source,
            ...item.segments.map(
              (segment) => [
                '${segment.from} -> ${segment.to}',
                segment.time,
                segment.trainNumber,
                segment.seat,
                segment.price,
                segment.duration,
              ].where((value) => value.trim().isNotEmpty).join(' '),
            ),
          ].where((value) => value.trim().isNotEmpty).join(' '),
        )
        .join('\n');
  }
}

class TicketChoice {
  final String dest;
  final String arrival;
  final String time;
  final String trainNumber;
  final String seat;
  final String price;
  final String duration;
  final String risk;
  final String source;
  final List<TicketSegment> segments;

  const TicketChoice({
    required this.dest,
    required this.arrival,
    required this.time,
    this.trainNumber = '',
    this.seat = '',
    this.price = '',
    this.duration = '',
    this.risk = '',
    this.source = '',
    this.segments = const [],
  });

  factory TicketChoice.fromJson(Map<String, dynamic> json) {
    final rawSegments = json['segments'] as List? ?? const [];
    return TicketChoice(
      dest: json['dest'] as String? ?? '',
      arrival: json['arrival'] as String? ?? '',
      time: json['time'] as String? ?? '',
      trainNumber: json['train_number'] as String? ?? '',
      seat: json['seat'] as String? ?? '',
      price: json['price'] as String? ?? '',
      duration: json['duration'] as String? ?? '',
      risk: json['risk'] as String? ?? '',
      source: json['source'] as String? ?? '',
      segments: rawSegments
          .whereType<Map>()
          .map(
            (item) => TicketSegment.fromJson(Map<String, dynamic>.from(item)),
          )
          .where((item) => item.isValid)
          .toList(),
    );
  }

  bool get isValid =>
      dest.trim().isNotEmpty &&
      arrival.trim().isNotEmpty &&
      time.trim().isNotEmpty;

  Map<String, Object?> toJson() => {
    'dest': dest,
    'arrival': arrival,
    'time': time,
    if (trainNumber.isNotEmpty) 'train_number': trainNumber,
    if (seat.isNotEmpty) 'seat': seat,
    if (price.isNotEmpty) 'price': price,
    if (duration.isNotEmpty) 'duration': duration,
    if (risk.isNotEmpty) 'risk': risk,
    if (source.isNotEmpty) 'source': source,
    if (segments.isNotEmpty)
      'segments': segments.map((item) => item.toJson()).toList(),
  };
}

class TicketSegment {
  final String from;
  final String to;
  final String trainNumber;
  final String time;
  final String seat;
  final String price;
  final String duration;

  const TicketSegment({
    required this.from,
    required this.to,
    this.trainNumber = '',
    this.time = '',
    this.seat = '',
    this.price = '',
    this.duration = '',
  });

  factory TicketSegment.fromJson(Map<String, dynamic> json) {
    return TicketSegment(
      from: json['from'] as String? ?? '',
      to: json['to'] as String? ?? '',
      trainNumber: json['train_number'] as String? ?? '',
      time: json['time'] as String? ?? '',
      seat: json['seat'] as String? ?? '',
      price: json['price'] as String? ?? '',
      duration: json['duration'] as String? ?? '',
    );
  }

  bool get isValid => from.trim().isNotEmpty && to.trim().isNotEmpty;

  Map<String, Object?> toJson() => {
    'from': from,
    'to': to,
    if (trainNumber.isNotEmpty) 'train_number': trainNumber,
    if (time.isNotEmpty) 'time': time,
    if (seat.isNotEmpty) 'seat': seat,
    if (price.isNotEmpty) 'price': price,
    if (duration.isNotEmpty) 'duration': duration,
  };
}
