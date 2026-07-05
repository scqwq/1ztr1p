import 'dart:math' as math;

import 'package:f_1ztrip/models/map_search.dart';
import 'package:f_1ztrip/models/trip_route.dart';
import 'package:f_1ztrip/widgets/map_vector_config.dart';
import 'package:f_1ztrip/widgets/mock_map_canvas.dart';
import 'package:flutter/material.dart';
import 'package:gap/gap.dart';
import 'package:latlong2/latlong.dart' show LatLng;
import 'package:maplibre_gl/maplibre_gl.dart' as ml;

class TripRouteMapController extends ChangeNotifier {
  final mapController = TripMapController();
  String? _routeSignature;
  int _dayIndex = 0;
  String? _selectedStopId;

  int get dayIndex => _dayIndex;

  bool ensureRoute(TripRoutePayload route) {
    final signature = route.toJson().toString();
    if (_routeSignature == signature) return false;
    _routeSignature = signature;
    _dayIndex = 0;
    _selectedStopId = route.isEmpty ? null : route.days.first.stops.first.id;
    if (!route.isEmpty) {
      mapController.initialize(
        center: _centerForStops(route.days.first.stops),
        zoom: route.days.first.stops.length <= 1 ? 13.4 : 12.4,
      );
    }
    return true;
  }

  TripRouteDay dayFor(TripRoutePayload route) {
    ensureRoute(route);
    return route.days[_dayIndex.clamp(0, route.days.length - 1)];
  }

  TripRouteStop selectedStopFor(TripRoutePayload route) {
    final day = dayFor(route);
    final fallback = day.stops.first;
    final selectedId = _selectedStopId;
    if (selectedId == null) return fallback;
    return day.stops.firstWhere(
      (stop) => stop.id == selectedId,
      orElse: () => fallback,
    );
  }

  void selectDay(TripRoutePayload route, int index) {
    ensureRoute(route);
    if (index == _dayIndex) return;
    final safeIndex = index.clamp(0, route.days.length - 1);
    final day = route.days[safeIndex];
    _dayIndex = safeIndex;
    _selectedStopId = day.stops.first.id;
    notifyListeners();
    _moveToDay(day);
  }

  void selectStop(TripRouteStop stop) {
    if (_selectedStopId == stop.id) return;
    _selectedStopId = stop.id;
    notifyListeners();
    mapController.move(stop.coordinate, 13.4);
  }

  void _moveToDay(TripRouteDay day) {
    if (day.stops.isEmpty) return;
    mapController.fitCoordinates(
      day.stops.map((stop) => stop.coordinate),
      singlePointZoom: 13.4,
      bottom: 56,
    );
  }

  void focusCurrentDay(TripRoutePayload route) {
    if (route.isEmpty) return;
    _moveToDay(dayFor(route));
  }

  @override
  void dispose() {
    mapController.dispose();
    super.dispose();
  }
}

class TripRouteMapView extends StatefulWidget {
  final TripRoutePayload route;

  const TripRouteMapView({super.key, required this.route});

  @override
  State<TripRouteMapView> createState() => _TripRouteMapViewState();
}

class _TripRouteMapViewState extends State<TripRouteMapView> {
  late final TripRouteMapController _routeMapController;

  @override
  void initState() {
    super.initState();
    _routeMapController = TripRouteMapController()..ensureRoute(widget.route);
  }

  @override
  void didUpdateWidget(covariant TripRouteMapView oldWidget) {
    super.didUpdateWidget(oldWidget);
    _routeMapController.ensureRoute(widget.route);
  }

  @override
  void dispose() {
    _routeMapController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final route = widget.route;
    if (route.isEmpty) {
      return const SizedBox.shrink();
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _TripRouteOverview(route: route),
        const Gap(12),
        ClipRRect(
          borderRadius: BorderRadius.circular(8),
          child: SizedBox(
            height: 360,
            child: TripRouteMapLayer(
              route: route,
              controller: _routeMapController,
            ),
          ),
        ),
        const Gap(12),
        _TripRouteDayDetails(route: route, controller: _routeMapController),
      ],
    );
  }
}

class TripPlanningMapCanvas extends StatefulWidget {
  final TripRoutePayload? route;
  final TripRouteMapController controller;
  final List<MapPoiMarkerData> pois;
  final LatLng initialCenter;
  final double initialZoom;
  final LatLng? currentLocation;
  final String? selectedPoiId;
  final ValueChanged<String>? onPoiTap;
  final EdgeInsets padding;
  final bool forceFallback;

  const TripPlanningMapCanvas({
    super.key,
    required this.controller,
    this.route,
    this.pois = const [],
    this.initialCenter = dalianMapCenter,
    this.initialZoom = 10.8,
    this.currentLocation,
    this.selectedPoiId,
    this.onPoiTap,
    this.padding = EdgeInsets.zero,
    this.forceFallback = false,
  });

  @override
  State<TripPlanningMapCanvas> createState() => _TripPlanningMapCanvasState();
}

class _TripPlanningMapCanvasState extends State<TripPlanningMapCanvas> {
  ml.MapLibreMapController? _nativeController;
  bool _styleReady = false;
  int _annotationRevision = 0;

  bool get _hasRoute => widget.route != null && !widget.route!.isEmpty;

  @override
  void initState() {
    super.initState();
    widget.controller.addListener(_handleRouteControllerChanged);
    _applyRouteCamera(moveNativeCamera: false);
  }

  @override
  void didUpdateWidget(covariant TripPlanningMapCanvas oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.controller != widget.controller) {
      oldWidget.controller.removeListener(_handleRouteControllerChanged);
      widget.controller.addListener(_handleRouteControllerChanged);
    }
    final oldHadRoute = oldWidget.route != null && !oldWidget.route!.isEmpty;
    final fallbackCameraChanged =
        oldHadRoute ||
        oldWidget.initialCenter != widget.initialCenter ||
        oldWidget.initialZoom != widget.initialZoom;
    final routeChanged = _applyRouteCamera(
      moveNativeCamera: _styleReady,
      updateFallbackCamera: fallbackCameraChanged,
    );
    if (routeChanged ||
        oldHadRoute != _hasRoute ||
        oldWidget.pois != widget.pois ||
        oldWidget.currentLocation != widget.currentLocation ||
        oldWidget.selectedPoiId != widget.selectedPoiId) {
      _syncNativeAnnotations();
    }
  }

  @override
  void dispose() {
    final controller = _nativeController;
    if (controller != null) {
      controller.onCircleTapped.remove(_handleCircleTap);
      controller.onSymbolTapped.remove(_handleSymbolTap);
      widget.controller.mapController.detachNativeMap(controller);
    }
    widget.controller.removeListener(_handleRouteControllerChanged);
    super.dispose();
  }

  void _handleRouteControllerChanged() {
    if (mounted) setState(() {});
    _syncNativeAnnotations();
  }

  @override
  Widget build(BuildContext context) {
    final route = widget.route;
    if (widget.forceFallback || !useNativeVectorMap) {
      if (route != null && !route.isEmpty) {
        widget.controller.ensureRoute(route);
        return _TripRouteFallbackMap(
          day: widget.controller.dayFor(route),
          selectedStop: widget.controller.selectedStopFor(route),
          controller: widget.controller,
        );
      }
      return _TripPlanningFallbackMap(
        pois: widget.pois,
        initialCenter: widget.initialCenter,
        currentLocation: widget.currentLocation,
        selectedPoiId: widget.selectedPoiId,
        onPoiTap: widget.onPoiTap,
        controller: widget.controller.mapController,
      );
    }

    final camera = widget.controller.mapController.camera;
    return ColoredBox(
      color: jianTripMapBackground,
      child: Stack(
        children: [
          ml.MapLibreMap(
            styleString: jianTripVectorStyleAsset,
            initialCameraPosition: ml.CameraPosition(
              target: toMapLibreLatLng(camera.center),
              zoom: camera.zoom,
            ),
            annotationOrder: const [
              ml.AnnotationType.line,
              ml.AnnotationType.circle,
              ml.AnnotationType.symbol,
            ],
            annotationConsumeTapEvents: const [
              ml.AnnotationType.circle,
              ml.AnnotationType.symbol,
            ],
            compassEnabled: false,
            rotateGesturesEnabled: false,
            tiltGesturesEnabled: false,
            logoEnabled: false,
            attributionButtonPosition: ml.AttributionButtonPosition.bottomLeft,
            attributionButtonMargins: const math.Point(8, 8),
            minMaxZoomPreference: const ml.MinMaxZoomPreference(4, 18),
            onMapCreated: _handleMapCreated,
            onStyleLoadedCallback: _handleStyleLoaded,
          ),
          if (widget.padding != EdgeInsets.zero)
            IgnorePointer(
              child: Padding(
                padding: widget.padding,
                child: const SizedBox.expand(),
              ),
            ),
        ],
      ),
    );
  }

  bool _applyRouteCamera({
    required bool moveNativeCamera,
    bool updateFallbackCamera = true,
  }) {
    final route = widget.route;
    if (route != null && !route.isEmpty) {
      final changed = widget.controller.ensureRoute(route);
      if (moveNativeCamera && changed) {
        widget.controller.focusCurrentDay(route);
      }
      return changed;
    }
    if (!updateFallbackCamera) return false;
    widget.controller.mapController.initialize(
      center: widget.initialCenter,
      zoom: widget.initialZoom,
    );
    if (moveNativeCamera) {
      widget.controller.mapController.move(
        widget.initialCenter,
        widget.initialZoom,
      );
    }
    return false;
  }

  void _handleMapCreated(ml.MapLibreMapController controller) {
    _nativeController = controller;
    widget.controller.mapController.attachNativeMap(controller);
    controller.onCircleTapped.add(_handleCircleTap);
    controller.onSymbolTapped.add(_handleSymbolTap);
  }

  void _handleStyleLoaded() {
    _styleReady = true;
    widget.controller.mapController.markNativeStyleReady();
    final route = widget.route;
    if (route != null && !route.isEmpty) {
      widget.controller.focusCurrentDay(route);
    }
    _syncNativeAnnotations();
  }

  void _handleCircleTap(ml.Circle circle) {
    _selectAnnotation(circle.data);
  }

  void _handleSymbolTap(ml.Symbol symbol) {
    _selectAnnotation(symbol.data);
  }

  void _selectAnnotation(Map<dynamic, dynamic>? data) {
    final kind = data?['kind'] as String?;
    if (kind == 'poi') {
      final poiId = data?['poiId'] as String?;
      if (poiId != null && poiId.isNotEmpty) widget.onPoiTap?.call(poiId);
      return;
    }
    if (kind != 'route_stop') return;
    final stopId = data?['stopId'] as String?;
    final route = widget.route;
    if (stopId == null || stopId.isEmpty || route == null || route.isEmpty) {
      return;
    }
    final day = widget.controller.dayFor(route);
    for (final stop in day.stops) {
      if (stop.id == stopId) {
        widget.controller.selectStop(stop);
        return;
      }
    }
  }

  Future<void> _syncNativeAnnotations() async {
    final controller = _nativeController;
    if (!_styleReady || controller == null) return;
    final revision = ++_annotationRevision;
    final colorScheme = Theme.of(context).colorScheme;
    final route = widget.route;
    final activeRoute = route == null || route.isEmpty ? null : route;
    final day = activeRoute == null
        ? null
        : widget.controller.dayFor(activeRoute);
    final selectedStop = activeRoute == null
        ? null
        : widget.controller.selectedStopFor(activeRoute);
    await controller.clearLines();
    await controller.clearCircles();
    await controller.clearSymbols();
    if (revision != _annotationRevision) return;

    if (day != null && day.stops.length >= 2) {
      await controller.addLine(
        ml.LineOptions(
          geometry: day.stops
              .map((stop) => toMapLibreLatLng(stop.coordinate))
              .toList(),
          lineColor: mapColorHex(colorScheme.primary),
          lineWidth: 5,
          lineOpacity: 0.9,
          lineJoin: 'round',
        ),
      );
    }
    if (revision != _annotationRevision) return;

    final circles = <ml.CircleOptions>[
      if (widget.currentLocation != null)
        ml.CircleOptions(
          geometry: toMapLibreLatLng(widget.currentLocation!),
          circleRadius: 7,
          circleColor: mapColorHex(jianTripMapPrimary),
          circleStrokeColor: '#ffffff',
          circleStrokeWidth: 2.2,
        ),
      for (final poi in widget.pois)
        ml.CircleOptions(
          geometry: toMapLibreLatLng(poi.coordinate),
          circleRadius: poi.id == widget.selectedPoiId ? 11 : 8,
          circleColor: poi.id == widget.selectedPoiId
              ? mapColorHex(jianTripMapPrimary)
              : '#ffffff',
          circleStrokeColor: poi.id == widget.selectedPoiId
              ? '#ffffff'
              : '#8a9499',
          circleStrokeWidth: poi.id == widget.selectedPoiId ? 2.6 : 1.4,
        ),
      if (day != null && selectedStop != null)
        for (final stop in day.stops)
          ml.CircleOptions(
            geometry: toMapLibreLatLng(stop.coordinate),
            circleRadius: stop.id == selectedStop.id ? 14 : 12,
            circleColor: stop.id == selectedStop.id
                ? '#111111'
                : mapColorHex(colorScheme.primary),
            circleStrokeColor: '#ffffff',
            circleStrokeWidth: 3,
          ),
    ];
    final circleData = <Map<String, dynamic>>[
      if (widget.currentLocation != null) {'kind': 'current_location'},
      for (final poi in widget.pois) {'kind': 'poi', 'poiId': poi.id},
      if (day != null)
        for (final stop in day.stops) {'kind': 'route_stop', 'stopId': stop.id},
    ];
    if (circles.isNotEmpty) {
      await controller.addCircles(circles, circleData);
    }
    if (revision != _annotationRevision) return;

    await controller.setSymbolTextAllowOverlap(activeRoute != null);
    final symbols = <ml.SymbolOptions>[
      for (final poi in widget.pois)
        ml.SymbolOptions(
          geometry: toMapLibreLatLng(poi.coordinate),
          textField: poi.name,
          textSize: poi.id == widget.selectedPoiId ? 14 : 12,
          textColor: mapColorHex(
            poi.id == widget.selectedPoiId
                ? jianTripMapPrimary
                : jianTripMapNeutralText,
          ),
          textHaloColor: '#ffffff',
          textHaloWidth: 1.8,
          textAnchor: 'top',
          textOffset: const Offset(0, 1.1),
          zIndex: poi.id == widget.selectedPoiId ? 20 : 10,
        ),
      if (day != null && selectedStop != null)
        for (final stop in day.stops)
          ml.SymbolOptions(
            geometry: toMapLibreLatLng(stop.coordinate),
            textField: stop.index <= 0 ? '?' : stop.index.toString(),
            textSize: 13,
            textColor: '#ffffff',
            textHaloColor: '#ffffff',
            textHaloWidth: 0,
            textAnchor: 'center',
            zIndex: stop.id == selectedStop.id ? 30 : 20,
          ),
    ];
    if (symbols.isEmpty) return;
    await controller.addSymbols(symbols, [
      for (final poi in widget.pois) {'kind': 'poi', 'poiId': poi.id},
      if (day != null)
        for (final stop in day.stops) {'kind': 'route_stop', 'stopId': stop.id},
    ]);
  }
}

class TripRouteMapLayer extends StatefulWidget {
  final TripRoutePayload route;
  final TripRouteMapController controller;
  final bool forceFallback;

  const TripRouteMapLayer({
    super.key,
    required this.route,
    required this.controller,
    this.forceFallback = false,
  });

  @override
  State<TripRouteMapLayer> createState() => _TripRouteMapLayerState();
}

class _TripRouteMapLayerState extends State<TripRouteMapLayer> {
  ml.MapLibreMapController? _nativeController;
  bool _styleReady = false;
  int _annotationRevision = 0;

  @override
  void initState() {
    super.initState();
    widget.controller.addListener(_handleControllerChanged);
  }

  @override
  void didUpdateWidget(covariant TripRouteMapLayer oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.controller != widget.controller) {
      oldWidget.controller.removeListener(_handleControllerChanged);
      widget.controller.addListener(_handleControllerChanged);
    }
    widget.controller.ensureRoute(widget.route);
    _syncNativeAnnotations();
  }

  @override
  void dispose() {
    final controller = _nativeController;
    if (controller != null) {
      controller.onCircleTapped.remove(_handleCircleTap);
      controller.onSymbolTapped.remove(_handleSymbolTap);
      widget.controller.mapController.detachNativeMap(controller);
    }
    widget.controller.removeListener(_handleControllerChanged);
    super.dispose();
  }

  void _handleControllerChanged() {
    if (mounted) setState(() {});
    _syncNativeAnnotations();
  }

  @override
  Widget build(BuildContext context) {
    if (widget.route.isEmpty) {
      return TripMapCanvas(
        pois: const [],
        initialCenter: dalianMapCenter,
        initialZoom: 10.6,
      );
    }
    widget.controller.ensureRoute(widget.route);
    final day = widget.controller.dayFor(widget.route);
    final selectedStop = widget.controller.selectedStopFor(widget.route);
    if (widget.forceFallback || !useNativeVectorMap) {
      return _TripRouteFallbackMap(
        day: day,
        selectedStop: selectedStop,
        controller: widget.controller,
      );
    }
    return ColoredBox(
      color: jianTripMapBackground,
      child: ml.MapLibreMap(
        styleString: jianTripVectorStyleAsset,
        initialCameraPosition: ml.CameraPosition(
          target: toMapLibreLatLng(_centerForStops(day.stops)),
          zoom: day.stops.length <= 1 ? 13.2 : 12.2,
        ),
        annotationOrder: const [
          ml.AnnotationType.line,
          ml.AnnotationType.circle,
          ml.AnnotationType.symbol,
        ],
        annotationConsumeTapEvents: const [
          ml.AnnotationType.circle,
          ml.AnnotationType.symbol,
        ],
        compassEnabled: false,
        rotateGesturesEnabled: false,
        tiltGesturesEnabled: false,
        logoEnabled: false,
        attributionButtonPosition: ml.AttributionButtonPosition.bottomLeft,
        attributionButtonMargins: const math.Point(8, 8),
        minMaxZoomPreference: const ml.MinMaxZoomPreference(4, 18),
        onMapCreated: _handleMapCreated,
        onStyleLoadedCallback: _handleStyleLoaded,
      ),
    );
  }

  void _handleMapCreated(ml.MapLibreMapController controller) {
    _nativeController = controller;
    widget.controller.mapController.attachNativeMap(controller);
    controller.onCircleTapped.add(_handleCircleTap);
    controller.onSymbolTapped.add(_handleSymbolTap);
  }

  void _handleStyleLoaded() {
    _styleReady = true;
    widget.controller.mapController.markNativeStyleReady();
    widget.controller.focusCurrentDay(widget.route);
    _syncNativeAnnotations();
  }

  void _handleCircleTap(ml.Circle circle) {
    _selectAnnotationStop(circle.data?['stopId'] as String?);
  }

  void _handleSymbolTap(ml.Symbol symbol) {
    _selectAnnotationStop(symbol.data?['stopId'] as String?);
  }

  void _selectAnnotationStop(String? stopId) {
    if (stopId == null || stopId.isEmpty || widget.route.isEmpty) return;
    final day = widget.controller.dayFor(widget.route);
    for (final stop in day.stops) {
      if (stop.id == stopId) {
        widget.controller.selectStop(stop);
        return;
      }
    }
  }

  Future<void> _syncNativeAnnotations() async {
    final controller = _nativeController;
    if (!_styleReady || controller == null || widget.route.isEmpty) return;
    final revision = ++_annotationRevision;
    final colorScheme = Theme.of(context).colorScheme;
    final day = widget.controller.dayFor(widget.route);
    final selectedStop = widget.controller.selectedStopFor(widget.route);
    final routePoints = day.stops.map((stop) => stop.coordinate).toList();
    await controller.clearLines();
    await controller.clearCircles();
    await controller.clearSymbols();
    if (revision != _annotationRevision) return;

    if (routePoints.length >= 2) {
      await controller.addLine(
        ml.LineOptions(
          geometry: routePoints.map(toMapLibreLatLng).toList(),
          lineColor: mapColorHex(colorScheme.primary),
          lineWidth: 5,
          lineOpacity: 0.9,
          lineJoin: 'round',
        ),
      );
    }
    if (revision != _annotationRevision) return;

    await controller.addCircles(
      [
        for (final stop in day.stops)
          ml.CircleOptions(
            geometry: toMapLibreLatLng(stop.coordinate),
            circleRadius: stop.id == selectedStop.id ? 14 : 12,
            circleColor: stop.id == selectedStop.id
                ? '#111111'
                : mapColorHex(colorScheme.primary),
            circleStrokeColor: '#ffffff',
            circleStrokeWidth: 3,
          ),
      ],
      [
        for (final stop in day.stops) {'kind': 'route_stop', 'stopId': stop.id},
      ],
    );
    if (revision != _annotationRevision) return;
    await controller.setSymbolTextAllowOverlap(true);
    await controller.addSymbols(
      [
        for (final stop in day.stops)
          ml.SymbolOptions(
            geometry: toMapLibreLatLng(stop.coordinate),
            textField: stop.index <= 0 ? '?' : stop.index.toString(),
            textSize: 13,
            textColor: '#ffffff',
            textHaloColor: '#ffffff',
            textHaloWidth: 0,
            textAnchor: 'center',
            zIndex: stop.id == selectedStop.id ? 30 : 20,
          ),
      ],
      [
        for (final stop in day.stops) {'kind': 'route_stop', 'stopId': stop.id},
      ],
    );
  }
}

class _TripRouteFallbackMap extends StatelessWidget {
  final TripRouteDay day;
  final TripRouteStop selectedStop;
  final TripRouteMapController controller;

  const _TripRouteFallbackMap({
    required this.day,
    required this.selectedStop,
    required this.controller,
  });

  @override
  Widget build(BuildContext context) {
    final routePoints = day.stops.map((stop) => stop.coordinate).toList();
    final projection = MapCoordinateProjection(
      coordinates: routePoints,
      fallbackCenter: _centerForStops(day.stops),
    );
    return ColoredBox(
      color: jianTripMapBackground,
      child: JianTripMapFallbackBackground(
        child: LayoutBuilder(
          builder: (context, constraints) {
            final size = Size(constraints.maxWidth, constraints.maxHeight);
            return Stack(
              children: [
                if (routePoints.length >= 2)
                  CustomPaint(
                    size: size,
                    painter: _FallbackRoutePainter(
                      points: routePoints
                          .map((point) => projection.project(point, size))
                          .toList(),
                      color: Theme.of(context).colorScheme.primary,
                    ),
                  ),
                for (final stop in day.stops)
                  _PositionedRouteStop(
                    point: projection.project(stop.coordinate, size),
                    child: _RouteStopMarker(
                      key: Key('trip_route_map_stop_${stop.id}'),
                      stop: stop,
                      selected: stop.id == selectedStop.id,
                      onTap: () => controller.selectStop(stop),
                    ),
                  ),
                const JianTripMapAttribution(),
              ],
            );
          },
        ),
      ),
    );
  }
}

class _TripPlanningFallbackMap extends StatelessWidget {
  final List<MapPoiMarkerData> pois;
  final LatLng initialCenter;
  final LatLng? currentLocation;
  final String? selectedPoiId;
  final ValueChanged<String>? onPoiTap;
  final TripMapController controller;

  const _TripPlanningFallbackMap({
    required this.pois,
    required this.initialCenter,
    required this.currentLocation,
    required this.selectedPoiId,
    required this.onPoiTap,
    required this.controller,
  });

  @override
  Widget build(BuildContext context) {
    return AnimatedBuilder(
      animation: controller,
      builder: (context, child) {
        final coordinates = [
          initialCenter,
          controller.camera.center,
          ?currentLocation,
          for (final poi in pois) poi.coordinate,
        ];
        final projection = MapCoordinateProjection(
          coordinates: coordinates,
          fallbackCenter: initialCenter,
        );
        return ColoredBox(
          color: jianTripMapBackground,
          child: JianTripMapFallbackBackground(
            child: LayoutBuilder(
              builder: (context, constraints) {
                final size = Size(constraints.maxWidth, constraints.maxHeight);
                return Stack(
                  children: [
                    if (currentLocation != null)
                      _PositionedPlanningMarker(
                        point: projection.project(currentLocation!, size),
                        size: currentLocationMarkerSize,
                        child: const _PlanningCurrentLocationMarker(),
                      ),
                    for (final poi in pois)
                      _PositionedPlanningMarker(
                        point: projection.project(poi.coordinate, size),
                        size: poi.id == selectedPoiId
                            ? selectedMapPoiMarkerSize
                            : mapPoiMarkerSize,
                        child: _PlanningPoiMarker(
                          key: Key('planning_map_poi_${poi.id}'),
                          poi: poi,
                          selected: poi.id == selectedPoiId,
                          onTap: () => onPoiTap?.call(poi.id),
                        ),
                      ),
                    const JianTripMapAttribution(),
                  ],
                );
              },
            ),
          ),
        );
      },
    );
  }
}

class _FallbackRoutePainter extends CustomPainter {
  final List<Offset> points;
  final Color color;

  const _FallbackRoutePainter({required this.points, required this.color});

  @override
  void paint(Canvas canvas, Size size) {
    if (points.length < 2) return;
    final shadowPaint = Paint()
      ..color = Colors.white.withValues(alpha: 0.92)
      ..strokeWidth = 9
      ..strokeCap = StrokeCap.round
      ..strokeJoin = StrokeJoin.round
      ..style = PaintingStyle.stroke;
    final routePaint = Paint()
      ..color = color
      ..strokeWidth = 5
      ..strokeCap = StrokeCap.round
      ..strokeJoin = StrokeJoin.round
      ..style = PaintingStyle.stroke;
    final path = Path()..moveTo(points.first.dx, points.first.dy);
    for (final point in points.skip(1)) {
      path.lineTo(point.dx, point.dy);
    }
    canvas.drawPath(path, shadowPaint);
    canvas.drawPath(path, routePaint);
  }

  @override
  bool shouldRepaint(covariant _FallbackRoutePainter oldDelegate) {
    return oldDelegate.points != points || oldDelegate.color != color;
  }
}

class _PositionedPlanningMarker extends StatelessWidget {
  final Offset point;
  final double size;
  final Widget child;

  const _PositionedPlanningMarker({
    required this.point,
    required this.size,
    required this.child,
  });

  @override
  Widget build(BuildContext context) {
    return Positioned(
      left: point.dx - size / 2,
      top: point.dy - size / 2,
      width: size,
      height: size,
      child: child,
    );
  }
}

class _PositionedRouteStop extends StatelessWidget {
  final Offset point;
  final Widget child;

  const _PositionedRouteStop({required this.point, required this.child});

  @override
  Widget build(BuildContext context) {
    return Positioned(
      left: point.dx - 24,
      top: point.dy - 24,
      width: 48,
      height: 48,
      child: child,
    );
  }
}

class _PlanningPoiMarker extends StatelessWidget {
  final MapPoiMarkerData poi;
  final bool selected;
  final VoidCallback onTap;

  const _PlanningPoiMarker({
    super.key,
    required this.poi,
    required this.selected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Tooltip(
      message: poi.name,
      child: GestureDetector(
        onTap: onTap,
        child: DecoratedBox(
          decoration: BoxDecoration(
            color: selected ? colorScheme.primary : Colors.white,
            shape: BoxShape.circle,
            border: Border.all(color: Colors.white, width: 2),
            boxShadow: [
              BoxShadow(
                color: colorScheme.shadow.withValues(alpha: 0.16),
                blurRadius: selected ? 16 : 10,
                offset: const Offset(0, 5),
              ),
            ],
          ),
          child: Icon(
            poi.icon,
            size: selected ? 22 : 18,
            color: selected ? Colors.white : colorScheme.primary,
          ),
        ),
      ),
    );
  }
}

class _PlanningCurrentLocationMarker extends StatelessWidget {
  const _PlanningCurrentLocationMarker();

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: jianTripMapPrimary,
        shape: BoxShape.circle,
        border: Border.all(color: Colors.white, width: 3),
        boxShadow: [
          BoxShadow(
            color: jianTripMapPrimary.withValues(alpha: 0.28),
            blurRadius: 14,
          ),
        ],
      ),
    );
  }
}

class TripRouteDetailsView extends StatelessWidget {
  final TripRoutePayload route;
  final TripRouteMapController controller;

  const TripRouteDetailsView({
    super.key,
    required this.route,
    required this.controller,
  });

  @override
  Widget build(BuildContext context) {
    if (route.isEmpty) return const SizedBox.shrink();
    controller.ensureRoute(route);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _TripRouteOverview(route: route),
        const Gap(12),
        _TripRouteDayDetails(route: route, controller: controller),
      ],
    );
  }
}

class _TripRouteOverview extends StatelessWidget {
  final TripRoutePayload route;

  const _TripRouteOverview({required this.route});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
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
      ],
    );
  }
}

class _TripRouteDayDetails extends StatelessWidget {
  final TripRoutePayload route;
  final TripRouteMapController controller;

  const _TripRouteDayDetails({required this.route, required this.controller});

  @override
  Widget build(BuildContext context) {
    controller.ensureRoute(route);
    return AnimatedBuilder(
      animation: controller,
      builder: (context, child) {
        final day = controller.dayFor(route);
        final selectedStop = controller.selectedStopFor(route);
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            SizedBox(
              height: 42,
              child: ListView.separated(
                scrollDirection: Axis.horizontal,
                itemBuilder: (context, index) {
                  final item = route.days[index];
                  final selected = index == controller.dayIndex;
                  return ChoiceChip(
                    key: Key('trip_route_day_$index'),
                    selected: selected,
                    onSelected: (_) => controller.selectDay(route, index),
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
                onTap: () => controller.selectStop(stop),
              ),
              const Gap(8),
            ],
            if (route.sourceStatus?.description.trim().isNotEmpty == true) ...[
              const Gap(2),
              _RouteSourceNotice(status: route.sourceStatus!),
            ],
          ],
        );
      },
    );
  }
}

class TripRoutePlanningView extends StatelessWidget {
  final String destination;
  final String status;
  final bool showMap;

  const TripRoutePlanningView({
    super.key,
    required this.destination,
    required this.status,
    this.showMap = true,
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
        if (showMap) ...[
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
        ],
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
    super.key,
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
