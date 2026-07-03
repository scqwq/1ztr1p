import 'dart:math' as math;

import 'package:f_1ztrip/models/trip_route.dart';
import 'package:f_1ztrip/widgets/mock_map_canvas.dart';
import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:gap/gap.dart';
import 'package:latlong2/latlong.dart';

const _routeTileUrl =
    'https://basemaps.cartocdn.com/light_all/{z}/{x}/{y}{r}.png';

class TripRouteMapView extends StatefulWidget {
  final TripRoutePayload route;

  const TripRouteMapView({super.key, required this.route});

  @override
  State<TripRouteMapView> createState() => _TripRouteMapViewState();
}

class _TripRouteMapViewState extends State<TripRouteMapView> {
  final _mapController = MapController();
  int _dayIndex = 0;
  String? _selectedStopId;

  TripRouteDay get _day => widget.route.days[_dayIndex];

  TripRouteStop get _selectedStop {
    final fallback = _day.stops.first;
    final selectedId = _selectedStopId;
    if (selectedId == null) return fallback;
    return _day.stops.firstWhere(
      (stop) => stop.id == selectedId,
      orElse: () => fallback,
    );
  }

  @override
  void initState() {
    super.initState();
    if (widget.route.days.isNotEmpty &&
        widget.route.days.first.stops.isNotEmpty) {
      _selectedStopId = widget.route.days.first.stops.first.id;
    }
  }

  @override
  void didUpdateWidget(covariant TripRouteMapView oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.route.toJson().toString() ==
        widget.route.toJson().toString()) {
      return;
    }
    _dayIndex = 0;
    _selectedStopId = widget.route.days.isEmpty
        ? null
        : widget.route.days.first.stops.first.id;
  }

  void _selectDay(int index) {
    if (index == _dayIndex) return;
    setState(() {
      _dayIndex = index;
      _selectedStopId = widget.route.days[index].stops.first.id;
    });
    _moveToDay(widget.route.days[index]);
  }

  void _selectStop(TripRouteStop stop) {
    setState(() => _selectedStopId = stop.id);
    _mapController.move(stop.coordinate, 13.4);
  }

  void _moveToDay(TripRouteDay day) {
    if (day.stops.isEmpty) return;
    final center = _centerForStops(day.stops);
    _mapController.move(center, day.stops.length <= 1 ? 13.4 : 12.4);
  }

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final route = widget.route;
    final day = _day;
    final selectedStop = _selectedStop;
    final initialCenter = _centerForStops(day.stops);
    final routePoints = day.stops.map((stop) => stop.coordinate).toList();

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            Icon(Icons.alt_route_rounded, color: colorScheme.primary),
            const Gap(8),
            Expanded(
              child: Text(
                route.title.trim().isEmpty ? '路线规划' : route.title.trim(),
                style: Theme.of(
                  context,
                ).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.w900),
              ),
            ),
          ],
        ),
        if (route.summary.trim().isNotEmpty) ...[
          const Gap(6),
          Text(
            route.summary.trim(),
            style: Theme.of(context).textTheme.bodyMedium?.copyWith(
              color: colorScheme.onSurfaceVariant,
              height: 1.45,
            ),
          ),
        ],
        const Gap(12),
        ClipRRect(
          borderRadius: BorderRadius.circular(8),
          child: SizedBox(
            height: 360,
            child: ColoredBox(
              color: const Color(0xffd6eef7),
              child: FlutterMap(
                mapController: _mapController,
                options: MapOptions(
                  initialCenter: initialCenter,
                  initialZoom: routePoints.length <= 1 ? 13.2 : 12.2,
                ),
                children: [
                  TileLayer(
                    urlTemplate: _routeTileUrl,
                    retinaMode: MediaQuery.devicePixelRatioOf(context) > 1,
                    maxZoom: 20,
                    maxNativeZoom: 20,
                    userAgentPackageName: 'com.aimmetal.f_1ztrip',
                    tileDisplay: const TileDisplay.instantaneous(),
                  ),
                  if (routePoints.length >= 2)
                    PolylineLayer(
                      polylines: [
                        Polyline(
                          points: routePoints,
                          color: colorScheme.primary,
                          strokeWidth: 5,
                        ),
                      ],
                    ),
                  MarkerLayer(
                    markers: [
                      for (final stop in day.stops)
                        Marker(
                          point: stop.coordinate,
                          width: 48,
                          height: 48,
                          child: _RouteStopMarker(
                            stop: stop,
                            selected: stop.id == selectedStop.id,
                            onTap: () => _selectStop(stop),
                          ),
                        ),
                    ],
                  ),
                  RichAttributionWidget(
                    alignment: AttributionAlignment.bottomLeft,
                    attributions: const [
                      TextSourceAttribution('OpenStreetMap contributors'),
                      TextSourceAttribution('CARTO'),
                    ],
                  ),
                ],
              ),
            ),
          ),
        ),
        const Gap(12),
        SizedBox(
          height: 42,
          child: ListView.separated(
            scrollDirection: Axis.horizontal,
            itemBuilder: (context, index) {
              final item = route.days[index];
              final selected = index == _dayIndex;
              return ChoiceChip(
                key: Key('trip_route_day_$index'),
                selected: selected,
                onSelected: (_) => _selectDay(index),
                label: Text(_dayChipLabel(item, index)),
                showCheckmark: false,
              );
            },
            separatorBuilder: (context, index) => const Gap(8),
            itemCount: route.days.length,
          ),
        ),
        const Gap(10),
        Text(
          day.displayLabel,
          style: Theme.of(
            context,
          ).textTheme.titleSmall?.copyWith(fontWeight: FontWeight.w800),
        ),
        const Gap(8),
        for (final stop in day.stops) ...[
          _RouteStopCard(
            stop: stop,
            selected: stop.id == selectedStop.id,
            onTap: () => _selectStop(stop),
          ),
          const Gap(8),
        ],
        if (route.sourceStatus?.description.trim().isNotEmpty == true) ...[
          const Gap(2),
          _RouteSourceNotice(status: route.sourceStatus!),
        ],
      ],
    );
  }
}

class TripRoutePlanningView extends StatelessWidget {
  final String destination;
  final String status;

  const TripRoutePlanningView({
    super.key,
    required this.destination,
    required this.status,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final label = switch (status) {
      'pending' => '正在排队生成路线',
      'running' => '正在整理路线',
      'failed' => '路线生成失败',
      _ => '等待路线结果',
    };
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            Icon(Icons.map_rounded, color: colorScheme.primary),
            const Gap(8),
            Expanded(
              child: Text(
                destination.trim().isEmpty ? '路线地图' : '$destination路线地图',
                style: Theme.of(
                  context,
                ).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.w900),
              ),
            ),
          ],
        ),
        const Gap(12),
        ClipRRect(
          borderRadius: BorderRadius.circular(8),
          child: SizedBox(
            height: 320,
            child: TripMapCanvas(
              pois: const [],
              initialCenter: dalianMapCenter,
              initialZoom: 10.6,
            ),
          ),
        ),
        const Gap(12),
        DecoratedBox(
          decoration: BoxDecoration(
            color: colorScheme.primaryContainer.withValues(alpha: 0.42),
            borderRadius: BorderRadius.circular(8),
            border: Border.all(color: colorScheme.outlineVariant),
          ),
          child: Padding(
            padding: const EdgeInsets.all(14),
            child: Row(
              children: [
                if (status == 'pending' || status == 'running')
                  SizedBox(
                    width: 18,
                    height: 18,
                    child: CircularProgressIndicator(
                      strokeWidth: 2,
                      color: colorScheme.primary,
                    ),
                  )
                else
                  Icon(Icons.error_outline_rounded, color: colorScheme.error),
                const Gap(10),
                Expanded(
                  child: Text(
                    label,
                    style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                      fontWeight: FontWeight.w800,
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }
}

class _RouteStopMarker extends StatelessWidget {
  final TripRouteStop stop;
  final bool selected;
  final VoidCallback onTap;

  const _RouteStopMarker({
    required this.stop,
    required this.selected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Tooltip(
      message: stop.name,
      child: GestureDetector(
        onTap: onTap,
        child: AnimatedContainer(
          duration: const Duration(milliseconds: 180),
          decoration: BoxDecoration(
            color: selected ? Colors.black : colorScheme.primary,
            shape: BoxShape.circle,
            border: Border.all(color: Colors.white, width: 3),
            boxShadow: [
              BoxShadow(
                color: colorScheme.shadow.withValues(alpha: 0.18),
                blurRadius: selected ? 16 : 10,
                offset: const Offset(0, 4),
              ),
            ],
          ),
          alignment: Alignment.center,
          child: Text(
            stop.index <= 0 ? '?' : stop.index.toString(),
            style: const TextStyle(
              color: Colors.white,
              fontWeight: FontWeight.w900,
            ),
          ),
        ),
      ),
    );
  }
}

class _RouteStopCard extends StatelessWidget {
  final TripRouteStop stop;
  final bool selected;
  final VoidCallback onTap;

  const _RouteStopCard({
    required this.stop,
    required this.selected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Material(
      color: selected
          ? colorScheme.primaryContainer.withValues(alpha: 0.44)
          : colorScheme.surfaceContainerLow,
      borderRadius: BorderRadius.circular(8),
      child: InkWell(
        key: Key('trip_route_stop_${stop.id}'),
        borderRadius: BorderRadius.circular(8),
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              CircleAvatar(
                radius: 17,
                backgroundColor: selected ? Colors.black : colorScheme.primary,
                foregroundColor: Colors.white,
                child: Text(
                  stop.index <= 0 ? '?' : stop.index.toString(),
                  style: const TextStyle(fontWeight: FontWeight.w900),
                ),
              ),
              const Gap(10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Expanded(
                          child: Text(
                            stop.name,
                            maxLines: 2,
                            overflow: TextOverflow.ellipsis,
                            style: Theme.of(context).textTheme.titleSmall
                                ?.copyWith(fontWeight: FontWeight.w900),
                          ),
                        ),
                        if (stop.category.trim().isNotEmpty)
                          _RouteCategoryPill(label: stop.category),
                      ],
                    ),
                    const Gap(6),
                    Wrap(
                      spacing: 10,
                      runSpacing: 4,
                      children: [
                        if (stop.timeRange.trim().isNotEmpty)
                          _RouteMetaChip(
                            icon: Icons.schedule_rounded,
                            label: stop.timeRange,
                          ),
                        if (stop.duration.trim().isNotEmpty)
                          _RouteMetaChip(
                            icon: Icons.timer_outlined,
                            label: stop.duration,
                          ),
                      ],
                    ),
                    if (stop.description.trim().isNotEmpty) ...[
                      const Gap(8),
                      Text(
                        stop.description.trim(),
                        style: Theme.of(context).textTheme.bodySmall?.copyWith(
                          color: colorScheme.onSurfaceVariant,
                          height: 1.4,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _RouteCategoryPill extends StatelessWidget {
  final String label;

  const _RouteCategoryPill({required this.label});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: colorScheme.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: colorScheme.outlineVariant),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
        child: Text(
          label,
          style: Theme.of(context).textTheme.labelSmall?.copyWith(
            color: colorScheme.onSurfaceVariant,
            fontWeight: FontWeight.w800,
          ),
        ),
      ),
    );
  }
}

class _RouteMetaChip extends StatelessWidget {
  final IconData icon;
  final String label;

  const _RouteMetaChip({required this.icon, required this.label});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(icon, size: 15, color: colorScheme.primary),
        const Gap(4),
        Text(
          label,
          style: Theme.of(context).textTheme.labelMedium?.copyWith(
            color: colorScheme.onSurfaceVariant,
            fontWeight: FontWeight.w700,
          ),
        ),
      ],
    );
  }
}

class _RouteSourceNotice extends StatelessWidget {
  final TripRouteSourceStatus status;

  const _RouteSourceNotice({required this.status});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Icon(
          status.liveDataAvailable
              ? Icons.verified_outlined
              : Icons.info_outline_rounded,
          size: 17,
          color: colorScheme.onSurfaceVariant,
        ),
        const Gap(6),
        Expanded(
          child: Text(
            status.description,
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
              color: colorScheme.onSurfaceVariant,
              height: 1.35,
            ),
          ),
        ),
      ],
    );
  }
}

LatLng _centerForStops(List<TripRouteStop> stops) {
  if (stops.isEmpty) return dalianMapCenter;
  var minLat = stops.first.lat;
  var maxLat = stops.first.lat;
  var minLng = stops.first.lng;
  var maxLng = stops.first.lng;
  for (final stop in stops.skip(1)) {
    minLat = math.min(minLat, stop.lat);
    maxLat = math.max(maxLat, stop.lat);
    minLng = math.min(minLng, stop.lng);
    maxLng = math.max(maxLng, stop.lng);
  }
  return LatLng((minLat + maxLat) / 2, (minLng + maxLng) / 2);
}

String _dayChipLabel(TripRouteDay day, int index) {
  final date = day.date.trim();
  if (date.length >= 10) {
    final month = date.substring(5, 7);
    final dayPart = date.substring(8, 10);
    return '$month.$dayPart';
  }
  if (day.label.trim().isNotEmpty) return day.label.trim();
  return 'Day ${index + 1}';
}
