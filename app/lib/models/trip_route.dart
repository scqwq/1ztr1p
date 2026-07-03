import 'package:latlong2/latlong.dart';

class TripRoutePayload {
  final String destination;
  final String title;
  final String summary;
  final List<TripRouteDay> days;
  final TripRouteSourceStatus? sourceStatus;

  const TripRoutePayload({
    required this.destination,
    required this.title,
    required this.summary,
    required this.days,
    this.sourceStatus,
  });

  factory TripRoutePayload.fromJson(Map<String, dynamic> json) {
    final rawDays = json['days'] as List? ?? const [];
    return TripRoutePayload(
      destination: json['destination'] as String? ?? '',
      title: json['title'] as String? ?? '',
      summary: json['summary'] as String? ?? '',
      days: rawDays
          .whereType<Map>()
          .map((item) => TripRouteDay.fromJson(Map<String, dynamic>.from(item)))
          .where((day) => day.stops.isNotEmpty)
          .toList(),
      sourceStatus: json['source_status'] is Map
          ? TripRouteSourceStatus.fromJson(
              Map<String, dynamic>.from(json['source_status'] as Map),
            )
          : null,
    );
  }

  bool get isEmpty => days.isEmpty || days.every((day) => day.stops.isEmpty);

  Map<String, dynamic> toJson() => {
    'destination': destination,
    'title': title,
    'summary': summary,
    'days': days.map((day) => day.toJson()).toList(),
    if (sourceStatus != null) 'source_status': sourceStatus!.toJson(),
  };
}

class TripRouteDay {
  final String date;
  final String label;
  final String theme;
  final List<TripRouteStop> stops;
  final List<TripRouteSegment> segments;

  const TripRouteDay({
    required this.date,
    required this.label,
    required this.theme,
    required this.stops,
    required this.segments,
  });

  factory TripRouteDay.fromJson(Map<String, dynamic> json) {
    final rawStops = json['stops'] as List? ?? const [];
    final rawSegments = json['segments'] as List? ?? const [];
    return TripRouteDay(
      date: json['date'] as String? ?? '',
      label: json['label'] as String? ?? '',
      theme: json['theme'] as String? ?? '',
      stops: rawStops
          .whereType<Map>()
          .map(
            (item) => TripRouteStop.fromJson(Map<String, dynamic>.from(item)),
          )
          .where((stop) => stop.name.trim().isNotEmpty)
          .toList(),
      segments: rawSegments
          .whereType<Map>()
          .map(
            (item) =>
                TripRouteSegment.fromJson(Map<String, dynamic>.from(item)),
          )
          .toList(),
    );
  }

  String get displayLabel {
    final parts = <String>[
      if (date.trim().isNotEmpty) date,
      if (theme.trim().isNotEmpty) theme,
    ];
    return parts.isEmpty ? label : parts.join(' ');
  }

  Map<String, dynamic> toJson() => {
    'date': date,
    'label': label,
    'theme': theme,
    'stops': stops.map((stop) => stop.toJson()).toList(),
    if (segments.isNotEmpty)
      'segments': segments.map((segment) => segment.toJson()).toList(),
  };
}

class TripRouteStop {
  final String id;
  final int index;
  final String name;
  final String category;
  final String startTime;
  final String endTime;
  final String duration;
  final String description;
  final double lat;
  final double lng;
  final String poiId;

  const TripRouteStop({
    required this.id,
    required this.index,
    required this.name,
    required this.category,
    required this.startTime,
    required this.endTime,
    required this.duration,
    required this.description,
    required this.lat,
    required this.lng,
    this.poiId = '',
  });

  factory TripRouteStop.fromJson(Map<String, dynamic> json) {
    return TripRouteStop(
      id: json['id'] as String? ?? '',
      index: json['index'] as int? ?? 0,
      name: json['name'] as String? ?? '',
      category: json['category'] as String? ?? '',
      startTime: json['start_time'] as String? ?? '',
      endTime: json['end_time'] as String? ?? '',
      duration: json['duration'] as String? ?? '',
      description: json['description'] as String? ?? '',
      lat: (json['lat'] as num?)?.toDouble() ?? 0,
      lng: (json['lng'] as num?)?.toDouble() ?? 0,
      poiId: json['poi_id'] as String? ?? '',
    );
  }

  LatLng get coordinate => LatLng(lat, lng);

  String get timeRange {
    if (startTime.trim().isEmpty && endTime.trim().isEmpty) {
      return duration;
    }
    if (endTime.trim().isEmpty) return startTime;
    if (startTime.trim().isEmpty) return endTime;
    return '$startTime - $endTime';
  }

  Map<String, dynamic> toJson() => {
    'id': id,
    'index': index,
    'name': name,
    'category': category,
    'start_time': startTime,
    'end_time': endTime,
    'duration': duration,
    'description': description,
    'lat': lat,
    'lng': lng,
    if (poiId.isNotEmpty) 'poi_id': poiId,
  };
}

class TripRouteSegment {
  final String fromId;
  final String toId;
  final String mode;
  final String duration;
  final int? distanceMeters;

  const TripRouteSegment({
    required this.fromId,
    required this.toId,
    required this.mode,
    required this.duration,
    this.distanceMeters,
  });

  factory TripRouteSegment.fromJson(Map<String, dynamic> json) {
    return TripRouteSegment(
      fromId: json['from_id'] as String? ?? '',
      toId: json['to_id'] as String? ?? '',
      mode: json['mode'] as String? ?? '',
      duration: json['duration'] as String? ?? '',
      distanceMeters: json['distance_meters'] as int?,
    );
  }

  Map<String, dynamic> toJson() => {
    'from_id': fromId,
    'to_id': toId,
    'mode': mode,
    'duration': duration,
    if (distanceMeters != null) 'distance_meters': distanceMeters,
  };
}

class TripRouteSourceStatus {
  final bool liveDataAvailable;
  final String description;

  const TripRouteSourceStatus({
    required this.liveDataAvailable,
    required this.description,
  });

  factory TripRouteSourceStatus.fromJson(Map<String, dynamic> json) {
    return TripRouteSourceStatus(
      liveDataAvailable: json['live_data_available'] as bool? ?? false,
      description: json['description'] as String? ?? '',
    );
  }

  Map<String, dynamic> toJson() => {
    'live_data_available': liveDataAvailable,
    'description': description,
  };
}
