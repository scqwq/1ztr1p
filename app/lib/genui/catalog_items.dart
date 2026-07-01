import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:json_schema_builder/json_schema_builder.dart';
import 'package:genui/genui.dart';
import 'package:latlong2/latlong.dart';

final _ticketCardSchema = ObjectSchema(
  properties: {
    'trainNumber': Schema.string(description: 'Train number, e.g. G1234'),
    'departure': Schema.string(description: 'Departure station name'),
    'arrival': Schema.string(description: 'Arrival station name'),
    'departureTime': Schema.string(description: 'Departure time'),
    'arrivalTime': Schema.string(description: 'Arrival time'),
    'duration': Schema.string(description: 'Trip duration'),
    'price': Schema.string(description: 'Ticket price'),
    'seatsAvailable': Schema.string(
      description: 'Available seat types and count',
    ),
  },
  required: ['trainNumber', 'departure', 'arrival'],
);

final ticketCard = CatalogItem(
  name: 'TicketCard',
  dataSchema: _ticketCardSchema,
  widgetBuilder: (context) {
    final data = context.data as Map<String, Object?>;
    final trainNumber = data['trainNumber'] as String? ?? '';
    final departure = data['departure'] as String? ?? '';
    final arrival = data['arrival'] as String? ?? '';
    final departureTime = data['departureTime'] as String? ?? '';
    final arrivalTime = data['arrivalTime'] as String? ?? '';
    final duration = data['duration'] as String? ?? '';
    final price = data['price'] as String? ?? '';
    final seats = data['seatsAvailable'] as String? ?? '';

    return TicketCardView(
      trainNumber: trainNumber,
      departure: departure,
      arrival: arrival,
      departureTime: departureTime,
      arrivalTime: arrivalTime,
      duration: duration,
      price: price,
      seatsAvailable: seats,
    );
  },
);

class TicketCardView extends StatelessWidget {
  final String trainNumber;
  final String departure;
  final String arrival;
  final String departureTime;
  final String arrivalTime;
  final String duration;
  final String price;
  final String seatsAvailable;

  const TicketCardView({
    super.key,
    required this.trainNumber,
    required this.departure,
    required this.arrival,
    this.departureTime = '',
    this.arrivalTime = '',
    this.duration = '',
    this.price = '',
    this.seatsAvailable = '',
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Card(
      margin: const EdgeInsets.symmetric(vertical: 6),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                DecoratedBox(
                  decoration: BoxDecoration(
                    color: colorScheme.primaryContainer,
                    borderRadius: BorderRadius.circular(6),
                  ),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 8,
                      vertical: 4,
                    ),
                    child: Text(
                      trainNumber,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        color: colorScheme.onPrimaryContainer,
                        fontWeight: FontWeight.w800,
                      ),
                    ),
                  ),
                ),
                if (duration.isNotEmpty) ...[
                  const SizedBox(width: 8),
                  Flexible(
                    child: Text(
                      duration,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.bodySmall?.copyWith(
                        color: colorScheme.onSurfaceVariant,
                      ),
                    ),
                  ),
                ],
              ],
            ),
            const SizedBox(height: 14),
            Row(
              children: [
                Expanded(
                  child: _StationColumn(
                    time: departureTime,
                    station: departure,
                    alignEnd: false,
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 12),
                  child: Column(
                    children: [
                      Icon(
                        Icons.train_rounded,
                        size: 18,
                        color: colorScheme.primary,
                      ),
                      const SizedBox(height: 2),
                      Icon(
                        Icons.arrow_forward_rounded,
                        size: 18,
                        color: colorScheme.outline,
                      ),
                    ],
                  ),
                ),
                Expanded(
                  child: _StationColumn(
                    time: arrivalTime,
                    station: arrival,
                    alignEnd: true,
                  ),
                ),
              ],
            ),
            if (price.isNotEmpty || seatsAvailable.isNotEmpty) ...[
              const SizedBox(height: 14),
              const Divider(height: 1),
              const SizedBox(height: 12),
              Row(
                children: [
                  Expanded(
                    child: Text(
                      seatsAvailable.isEmpty ? '余票以实时查询为准' : seatsAvailable,
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.bodySmall?.copyWith(
                        color: colorScheme.onSurfaceVariant,
                      ),
                    ),
                  ),
                  if (price.isNotEmpty) ...[
                    const SizedBox(width: 12),
                    Text(
                      price,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.titleMedium?.copyWith(
                        color: colorScheme.error,
                        fontWeight: FontWeight.w800,
                      ),
                    ),
                  ],
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _StationColumn extends StatelessWidget {
  final String time;
  final String station;
  final bool alignEnd;

  const _StationColumn({
    required this.time,
    required this.station,
    required this.alignEnd,
  });

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: alignEnd
          ? CrossAxisAlignment.end
          : CrossAxisAlignment.start,
      children: [
        Text(
          time.isEmpty ? '--:--' : time,
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
          style: Theme.of(
            context,
          ).textTheme.titleLarge?.copyWith(fontWeight: FontWeight.w800),
        ),
        const SizedBox(height: 4),
        Text(
          station,
          maxLines: 2,
          overflow: TextOverflow.ellipsis,
          textAlign: alignEnd ? TextAlign.end : TextAlign.start,
          style: Theme.of(context).textTheme.bodyMedium,
        ),
      ],
    );
  }
}

final _weatherCardSchema = ObjectSchema(
  properties: {
    'city': Schema.string(description: 'City name'),
    'temperature': Schema.string(description: 'Current temperature'),
    'condition': Schema.string(description: 'Weather condition description'),
    'humidity': Schema.string(description: 'Humidity percentage'),
    'wind': Schema.string(description: 'Wind speed and direction'),
    'icon': Schema.string(description: 'Weather icon URL or emoji'),
  },
  required: ['city', 'temperature', 'condition'],
);

final weatherCard = CatalogItem(
  name: 'WeatherCard',
  dataSchema: _weatherCardSchema,
  widgetBuilder: (context) {
    final data = context.data as Map<String, Object?>;
    final city = data['city'] as String? ?? '';
    final temperature = data['temperature'] as String? ?? '';
    final condition = data['condition'] as String? ?? '';
    final humidity = data['humidity'] as String? ?? '';
    final wind = data['wind'] as String? ?? '';
    final icon = data['icon'] as String? ?? '';

    return WeatherCardView(
      city: city,
      temperature: temperature,
      condition: condition,
      humidity: humidity,
      wind: wind,
      icon: icon,
    );
  },
);

class WeatherCardView extends StatelessWidget {
  final String city;
  final String temperature;
  final String condition;
  final String humidity;
  final String wind;
  final String icon;

  const WeatherCardView({
    super.key,
    required this.city,
    required this.temperature,
    required this.condition,
    this.humidity = '',
    this.wind = '',
    this.icon = '',
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Card(
      margin: const EdgeInsets.symmetric(vertical: 6),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                CircleAvatar(
                  radius: 24,
                  backgroundColor: colorScheme.secondaryContainer,
                  foregroundColor: colorScheme.onSecondaryContainer,
                  child: Icon(_weatherIcon(condition, icon)),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        city,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: Theme.of(context).textTheme.titleLarge?.copyWith(
                          fontWeight: FontWeight.w800,
                        ),
                      ),
                      Text(
                        condition,
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                        style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                          color: colorScheme.onSurfaceVariant,
                        ),
                      ),
                    ],
                  ),
                ),
                const SizedBox(width: 12),
                Text(
                  temperature,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                    color: colorScheme.primary,
                    fontWeight: FontWeight.w800,
                  ),
                ),
              ],
            ),
            if (humidity.isNotEmpty || wind.isNotEmpty) ...[
              const SizedBox(height: 14),
              const Divider(height: 1),
              const SizedBox(height: 12),
              Wrap(
                spacing: 14,
                runSpacing: 8,
                children: [
                  if (humidity.isNotEmpty)
                    _WeatherMetric(
                      icon: Icons.water_drop_rounded,
                      label: humidity,
                    ),
                  if (wind.isNotEmpty)
                    _WeatherMetric(icon: Icons.air_rounded, label: wind),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }

  IconData _weatherIcon(String condition, String iconHint) {
    final value = ('$condition $iconHint').toLowerCase();
    if (value.contains('rain') || value.contains('雨')) {
      return Icons.water_drop_rounded;
    }
    if (value.contains('cloud') || value.contains('阴') || value.contains('云')) {
      return Icons.cloud_rounded;
    }
    if (value.contains('snow') || value.contains('雪')) {
      return Icons.ac_unit_rounded;
    }
    if (value.contains('wind') || value.contains('风')) {
      return Icons.air_rounded;
    }
    return Icons.wb_sunny_rounded;
  }
}

class _WeatherMetric extends StatelessWidget {
  final IconData icon;
  final String label;

  const _WeatherMetric({required this.icon, required this.label});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(icon, size: 16, color: colorScheme.primary),
        const SizedBox(width: 4),
        Text(
          label,
          style: Theme.of(
            context,
          ).textTheme.bodySmall?.copyWith(color: colorScheme.onSurfaceVariant),
        ),
      ],
    );
  }
}

final _tripSearchFormSchema = ObjectSchema(
  properties: {
    'fromCity': Schema.string(description: 'Departure city'),
    'toCity': Schema.string(description: 'Destination city'),
    'date': Schema.string(description: 'Travel date'),
    'passengers': Schema.string(description: 'Number of passengers'),
  },
  required: ['fromCity', 'toCity'],
);

final tripSearchForm = CatalogItem(
  name: 'TripSearchForm',
  dataSchema: _tripSearchFormSchema,
  widgetBuilder: (context) {
    final data = context.data as Map<String, Object?>;
    final fromCity = data['fromCity'] as String? ?? '';
    final toCity = data['toCity'] as String? ?? '';
    final date = data['date'] as String? ?? '';
    final passengers = data['passengers'] as String? ?? '1';

    return TripSearchFormView(
      fromCity: fromCity,
      toCity: toCity,
      date: date,
      passengers: passengers,
      onFromCityChanged: (value) {
        context.dataContext.update(DataPath('fromCity'), value);
      },
      onToCityChanged: (value) {
        context.dataContext.update(DataPath('toCity'), value);
      },
      onDateChanged: (value) {
        context.dataContext.update(DataPath('date'), value);
      },
      onPassengersChanged: (value) {
        context.dataContext.update(DataPath('passengers'), value);
      },
      onSubmit: (value) {
        context.dispatchEvent(
          UserActionEvent(
            name: 'submit_trip_search',
            sourceComponentId: context.id,
            context: value,
          ),
        );
      },
    );
  },
);

final _routePointSchema = Schema.object(
  properties: {
    'id': Schema.string(description: 'Stable point ID'),
    'name': Schema.string(description: 'Place or station name'),
    'subtitle': Schema.string(description: 'Short note, time, or day label'),
    'lat': Schema.number(description: 'Latitude from trusted tool data'),
    'lng': Schema.number(description: 'Longitude from trusted tool data'),
    'status': Schema.string(description: 'pending, running, or succeeded'),
    'sequence': Schema.integer(description: 'Display sequence'),
  },
  required: ['id', 'name'],
);

final _routeMapCardSchema = ObjectSchema(
  properties: {
    'title': Schema.string(description: 'Route map title'),
    'summary': Schema.string(description: 'Short route summary'),
    'activeIndex': Schema.integer(description: 'Currently active route point'),
    'points': Schema.list(
      description: 'Ordered route points. Include lat/lng only when known.',
      items: _routePointSchema,
    ),
  },
  required: ['title', 'points'],
);

final routeMapCard = CatalogItem(
  name: 'RouteMapCard',
  dataSchema: _routeMapCardSchema,
  widgetBuilder: (context) {
    final data = context.data as Map<String, Object?>;
    final points = (data['points'] as List? ?? const [])
        .whereType<Map>()
        .map((item) => RouteMapPoint.fromJson(Map<String, Object?>.from(item)))
        .toList();

    return TravelRouteMap(
      title: data['title'] as String? ?? '路线地图',
      summary: data['summary'] as String? ?? '',
      activeIndex: _intValue(data['activeIndex']),
      points: points,
    );
  },
);

class RouteMapPoint {
  final String id;
  final String name;
  final String subtitle;
  final double? lat;
  final double? lng;
  final String status;
  final int? sequence;

  const RouteMapPoint({
    required this.id,
    required this.name,
    this.subtitle = '',
    this.lat,
    this.lng,
    this.status = 'pending',
    this.sequence,
  });

  factory RouteMapPoint.fromJson(Map<String, Object?> json) {
    return RouteMapPoint(
      id: json['id'] as String? ?? '',
      name: json['name'] as String? ?? '',
      subtitle: json['subtitle'] as String? ?? '',
      lat: _doubleValue(json['lat']),
      lng: _doubleValue(json['lng']),
      status: json['status'] as String? ?? 'pending',
      sequence: _intValue(json['sequence']),
    );
  }

  bool get hasCoordinate => lat != null && lng != null;
  LatLng get coordinate => LatLng(lat!, lng!);
}

class TravelRouteMap extends StatelessWidget {
  final String title;
  final String summary;
  final int? activeIndex;
  final List<RouteMapPoint> points;

  const TravelRouteMap({
    super.key,
    required this.title,
    required this.points,
    this.summary = '',
    this.activeIndex,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final coordinatePoints = points
        .where((point) => point.hasCoordinate)
        .toList();
    return Card(
      margin: const EdgeInsets.symmetric(vertical: 6),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(Icons.route_rounded, color: colorScheme.primary),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    title,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                      fontWeight: FontWeight.w800,
                    ),
                  ),
                ),
              ],
            ),
            if (summary.trim().isNotEmpty) ...[
              const SizedBox(height: 6),
              Text(
                summary,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.bodySmall?.copyWith(
                  color: colorScheme.onSurfaceVariant,
                ),
              ),
            ],
            const SizedBox(height: 12),
            if (coordinatePoints.isEmpty)
              _RouteTimeline(points: points, activeIndex: activeIndex)
            else ...[
              ClipRRect(
                borderRadius: BorderRadius.circular(8),
                child: SizedBox(
                  height: 220,
                  child: _RouteFlutterMap(
                    points: coordinatePoints,
                    activeIndex: activeIndex,
                  ),
                ),
              ),
              const SizedBox(height: 12),
              _RouteTimeline(points: points, activeIndex: activeIndex),
            ],
          ],
        ),
      ),
    );
  }
}

class _RouteFlutterMap extends StatelessWidget {
  final List<RouteMapPoint> points;
  final int? activeIndex;

  const _RouteFlutterMap({required this.points, required this.activeIndex});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final visibleCount = activeIndex == null
        ? points.length
        : (activeIndex! + 1).clamp(1, points.length);
    final visiblePoints = points.take(visibleCount).toList();
    final center = _routeCenter(visiblePoints);
    return FlutterMap(
      options: MapOptions(initialCenter: center, initialZoom: 12.4),
      children: [
        TileLayer(
          urlTemplate:
              'https://basemaps.cartocdn.com/light_all/{z}/{x}/{y}{r}.png',
          retinaMode: MediaQuery.devicePixelRatioOf(context) > 1,
          maxZoom: 20,
          maxNativeZoom: 20,
          userAgentPackageName: 'com.aimmetal.f_1ztrip',
          tileDisplay: const TileDisplay.instantaneous(),
        ),
        if (visiblePoints.length >= 2)
          PolylineLayer(
            polylines: [
              Polyline(
                points: visiblePoints.map((point) => point.coordinate).toList(),
                color: colorScheme.primary,
                strokeWidth: 4,
              ),
            ],
          ),
        MarkerLayer(
          markers: [
            for (var i = 0; i < visiblePoints.length; i++)
              Marker(
                point: visiblePoints[i].coordinate,
                width: 44,
                height: 44,
                child: _RouteMarker(
                  label: '${visiblePoints[i].sequence ?? i + 1}',
                  active: i == visiblePoints.length - 1,
                ),
              ),
          ],
        ),
      ],
    );
  }
}

class _RouteMarker extends StatelessWidget {
  final String label;
  final bool active;

  const _RouteMarker({required this.label, required this.active});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return TweenAnimationBuilder<double>(
      tween: Tween(begin: 0.86, end: active ? 1.0 : 0.92),
      duration: const Duration(milliseconds: 360),
      curve: Curves.easeOutBack,
      builder: (context, scale, child) {
        return Transform.scale(scale: scale, child: child);
      },
      child: DecoratedBox(
        decoration: BoxDecoration(
          color: active ? colorScheme.primary : colorScheme.surface,
          shape: BoxShape.circle,
          border: Border.all(color: colorScheme.primary, width: 2),
          boxShadow: [
            BoxShadow(
              color: colorScheme.primary.withValues(alpha: 0.18),
              blurRadius: 12,
              offset: const Offset(0, 4),
            ),
          ],
        ),
        child: Center(
          child: Text(
            label,
            style: Theme.of(context).textTheme.labelMedium?.copyWith(
              color: active ? colorScheme.onPrimary : colorScheme.primary,
              fontWeight: FontWeight.w900,
            ),
          ),
        ),
      ),
    );
  }
}

class _RouteTimeline extends StatelessWidget {
  final List<RouteMapPoint> points;
  final int? activeIndex;

  const _RouteTimeline({required this.points, required this.activeIndex});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    if (points.isEmpty) {
      return Text(
        '路线节点待生成',
        style: Theme.of(
          context,
        ).textTheme.bodyMedium?.copyWith(color: colorScheme.onSurfaceVariant),
      );
    }
    return Column(
      children: [
        for (var i = 0; i < points.length; i++)
          _RouteTimelineRow(
            point: points[i],
            index: i,
            active: activeIndex == null
                ? i == points.length - 1
                : i == activeIndex,
            completed: activeIndex == null ? true : i < activeIndex!,
          ),
      ],
    );
  }
}

class _RouteTimelineRow extends StatelessWidget {
  final RouteMapPoint point;
  final int index;
  final bool active;
  final bool completed;

  const _RouteTimelineRow({
    required this.point,
    required this.index,
    required this.active,
    required this.completed,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final dotColor = active || completed
        ? colorScheme.primary
        : colorScheme.outline;
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          CircleAvatar(
            radius: 13,
            backgroundColor: active
                ? colorScheme.primary
                : colorScheme.primaryContainer.withValues(alpha: 0.7),
            foregroundColor: active ? colorScheme.onPrimary : dotColor,
            child: Text(
              '${point.sequence ?? index + 1}',
              style: const TextStyle(fontSize: 11, fontWeight: FontWeight.w900),
            ),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  point.name,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                    fontWeight: active ? FontWeight.w800 : FontWeight.w600,
                  ),
                ),
                if (point.subtitle.trim().isNotEmpty)
                  Text(
                    point.subtitle,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.bodySmall?.copyWith(
                      color: colorScheme.onSurfaceVariant,
                    ),
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

LatLng _routeCenter(List<RouteMapPoint> points) {
  if (points.isEmpty) {
    return const LatLng(30.2460, 120.1406);
  }
  final lat =
      points.map((point) => point.lat!).reduce((a, b) => a + b) / points.length;
  final lng =
      points.map((point) => point.lng!).reduce((a, b) => a + b) / points.length;
  return LatLng(lat, lng);
}

double? _doubleValue(Object? value) {
  if (value is num) return value.toDouble();
  if (value is String) return double.tryParse(value);
  return null;
}

int? _intValue(Object? value) {
  if (value is int) return value;
  if (value is num) return value.toInt();
  if (value is String) return int.tryParse(value);
  return null;
}

class TripSearchFormView extends StatefulWidget {
  final String fromCity;
  final String toCity;
  final String date;
  final String passengers;
  final ValueChanged<String>? onFromCityChanged;
  final ValueChanged<String>? onToCityChanged;
  final ValueChanged<String>? onDateChanged;
  final ValueChanged<String>? onPassengersChanged;
  final ValueChanged<Map<String, Object?>>? onSubmit;

  const TripSearchFormView({
    super.key,
    required this.fromCity,
    required this.toCity,
    this.date = '',
    this.passengers = '1',
    this.onFromCityChanged,
    this.onToCityChanged,
    this.onDateChanged,
    this.onPassengersChanged,
    this.onSubmit,
  });

  @override
  State<TripSearchFormView> createState() => _TripSearchFormViewState();
}

class _TripSearchFormViewState extends State<TripSearchFormView> {
  late String _fromCity;
  late String _toCity;
  late String _date;
  late String _passengers;

  @override
  void initState() {
    super.initState();
    _fromCity = widget.fromCity;
    _toCity = widget.toCity;
    _date = widget.date;
    _passengers = widget.passengers;
  }

  @override
  void didUpdateWidget(covariant TripSearchFormView oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.fromCity != widget.fromCity) _fromCity = widget.fromCity;
    if (oldWidget.toCity != widget.toCity) _toCity = widget.toCity;
    if (oldWidget.date != widget.date) _date = widget.date;
    if (oldWidget.passengers != widget.passengers) {
      _passengers = widget.passengers;
    }
  }

  void _submit() {
    widget.onSubmit?.call({
      'fromCity': _fromCity.trim(),
      'toCity': _toCity.trim(),
      'date': _date.trim(),
      'passengers': _passengers.trim(),
    });
  }

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Card(
      margin: const EdgeInsets.symmetric(vertical: 6),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(Icons.search_rounded, color: colorScheme.primary),
                const SizedBox(width: 8),
                Text(
                  '旅行搜索',
                  style: Theme.of(context).textTheme.titleMedium?.copyWith(
                    fontWeight: FontWeight.w800,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 14),
            LayoutBuilder(
              builder: (context, constraints) {
                final useTwoColumns = constraints.maxWidth >= 420;
                if (!useTwoColumns) {
                  return Column(
                    children: [
                      _TripTextField(
                        initialValue: _fromCity,
                        label: '出发地',
                        icon: Icons.trip_origin_rounded,
                        onChanged: (value) {
                          _fromCity = value;
                          widget.onFromCityChanged?.call(value);
                        },
                      ),
                      const SizedBox(height: 10),
                      _TripTextField(
                        initialValue: _toCity,
                        label: '目的地',
                        icon: Icons.place_rounded,
                        onChanged: (value) {
                          _toCity = value;
                          widget.onToCityChanged?.call(value);
                        },
                      ),
                      const SizedBox(height: 10),
                      _TripTextField(
                        initialValue: _date,
                        label: '日期',
                        icon: Icons.calendar_today_rounded,
                        onChanged: (value) {
                          _date = value;
                          widget.onDateChanged?.call(value);
                        },
                      ),
                      const SizedBox(height: 10),
                      _TripTextField(
                        initialValue: _passengers,
                        label: '人数',
                        icon: Icons.people_alt_rounded,
                        keyboardType: TextInputType.number,
                        onChanged: (value) {
                          _passengers = value;
                          widget.onPassengersChanged?.call(value);
                        },
                      ),
                    ],
                  );
                }

                return Column(
                  children: [
                    Row(
                      children: [
                        Expanded(
                          child: _TripTextField(
                            initialValue: _fromCity,
                            label: '出发地',
                            icon: Icons.trip_origin_rounded,
                            onChanged: (value) {
                              _fromCity = value;
                              widget.onFromCityChanged?.call(value);
                            },
                          ),
                        ),
                        const Padding(
                          padding: EdgeInsets.symmetric(horizontal: 8),
                          child: Icon(Icons.swap_horiz_rounded),
                        ),
                        Expanded(
                          child: _TripTextField(
                            initialValue: _toCity,
                            label: '目的地',
                            icon: Icons.place_rounded,
                            onChanged: (value) {
                              _toCity = value;
                              widget.onToCityChanged?.call(value);
                            },
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 10),
                    Row(
                      children: [
                        Expanded(
                          child: _TripTextField(
                            initialValue: _date,
                            label: '日期',
                            icon: Icons.calendar_today_rounded,
                            onChanged: (value) {
                              _date = value;
                              widget.onDateChanged?.call(value);
                            },
                          ),
                        ),
                        const SizedBox(width: 10),
                        Expanded(
                          child: _TripTextField(
                            initialValue: _passengers,
                            label: '人数',
                            icon: Icons.people_alt_rounded,
                            keyboardType: TextInputType.number,
                            onChanged: (value) {
                              _passengers = value;
                              widget.onPassengersChanged?.call(value);
                            },
                          ),
                        ),
                      ],
                    ),
                  ],
                );
              },
            ),
            const SizedBox(height: 14),
            SizedBox(
              width: double.infinity,
              child: FilledButton.icon(
                key: const Key('trip_search_submit_button'),
                onPressed: widget.onSubmit == null ? null : _submit,
                icon: const Icon(Icons.send_rounded),
                label: const Text('提交给简旅'),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _TripTextField extends StatelessWidget {
  final String initialValue;
  final String label;
  final IconData icon;
  final TextInputType? keyboardType;
  final ValueChanged<String>? onChanged;

  const _TripTextField({
    required this.initialValue,
    required this.label,
    required this.icon,
    this.keyboardType,
    this.onChanged,
  });

  @override
  Widget build(BuildContext context) {
    return TextFormField(
      initialValue: initialValue,
      decoration: InputDecoration(
        labelText: label,
        prefixIcon: Icon(icon),
        isDense: true,
      ),
      keyboardType: keyboardType,
      onChanged: onChanged,
    );
  }
}

Catalog travelCatalog() {
  return BasicCatalogItems.asCatalog().copyWith(
    catalogId: 'com.1ztrip.travel_catalog',
    newItems: [ticketCard, weatherCard, tripSearchForm, routeMapCard],
    systemPromptFragments: [
      'You are a travel assistant for 1zTrip. Help users with train tickets, weather inquiries, and trip planning.',
      'When users ask about trains or tickets, generate a TicketCard with the relevant information.',
      'When users ask about weather, generate a WeatherCard with the weather details.',
      'When users want to plan a trip, generate a TripSearchForm for them to fill in.',
      'When showing an itinerary route with trusted coordinates, generate a RouteMapCard. If coordinates are unavailable, omit lat/lng and let the card render a timeline.',
    ],
  );
}
