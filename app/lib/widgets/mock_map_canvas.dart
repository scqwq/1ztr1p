import 'dart:math';

import 'package:f_1ztrip/models/map_search.dart';
import 'package:f_1ztrip/mock/trip_mock_data.dart';
import 'package:f_1ztrip/widgets/map_vector_config.dart';
import 'package:flutter/material.dart';
import 'package:latlong2/latlong.dart';
import 'package:maplibre_gl/maplibre_gl.dart' as ml;

const _jianBlue = jianTripMapPrimary;
const _jianTeal = jianTripMapTeal;

const dalianMapCenter = LatLng(39.0872, 121.7441);
const hangzhouMapCenter = LatLng(30.2460, 120.1406);
const nanjingMapCenter = LatLng(32.0457, 118.7904);

const mapPoiMarkerSize = 34.0;
const selectedMapPoiMarkerSize = 42.0;
const currentLocationMarkerSize = 28.0;

class TripMapCanvas extends StatefulWidget {
  final List<MapPoiMarkerData> pois;
  final LatLng initialCenter;
  final double initialZoom;
  final LatLng? currentLocation;
  final TripMapController? controller;
  final EdgeInsets padding;
  final String? selectedPoiId;
  final ValueChanged<String>? onPoiTap;
  final bool forceFallback;

  const TripMapCanvas({
    super.key,
    required this.pois,
    this.initialCenter = dalianMapCenter,
    this.initialZoom = 12.2,
    this.currentLocation,
    this.controller,
    this.padding = EdgeInsets.zero,
    this.selectedPoiId,
    this.onPoiTap,
    this.forceFallback = false,
  });

  @override
  State<TripMapCanvas> createState() => _TripMapCanvasState();
}

class _TripMapCanvasState extends State<TripMapCanvas> {
  late final TripMapController _ownedController;
  ml.MapLibreMapController? _nativeController;
  bool _styleReady = false;
  int _annotationRevision = 0;

  TripMapController get _controller => widget.controller ?? _ownedController;

  @override
  void initState() {
    super.initState();
    _ownedController = TripMapController();
    _controller.initialize(
      center: widget.initialCenter,
      zoom: widget.initialZoom,
    );
  }

  @override
  void didUpdateWidget(covariant TripMapCanvas oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (!useNativeVectorMap) return;
    if (oldWidget.controller != widget.controller) {
      _controller.initialize(
        center: widget.initialCenter,
        zoom: widget.initialZoom,
      );
    }
    if (oldWidget.pois != widget.pois ||
        oldWidget.currentLocation != widget.currentLocation ||
        oldWidget.selectedPoiId != widget.selectedPoiId) {
      _syncAnnotations();
    }
  }

  @override
  void dispose() {
    final controller = _nativeController;
    if (controller != null) {
      controller.onCircleTapped.remove(_handleCircleTap);
      controller.onSymbolTapped.remove(_handleSymbolTap);
      _controller.detachNativeMap(controller);
    }
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    if (widget.forceFallback || !useNativeVectorMap) {
      return _TripMapFallbackCanvas(
        pois: widget.pois,
        initialCenter: widget.initialCenter,
        currentLocation: widget.currentLocation,
        selectedPoiId: widget.selectedPoiId,
        onPoiTap: widget.onPoiTap,
        padding: widget.padding,
        controller: _controller,
      );
    }

    return ColoredBox(
      color: jianTripMapBackground,
      child: Stack(
        children: [
          ml.MapLibreMap(
            styleString: jianTripVectorStyleAsset,
            initialCameraPosition: ml.CameraPosition(
              target: toMapLibreLatLng(widget.initialCenter),
              zoom: widget.initialZoom,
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
            attributionButtonMargins: const Point(8, 8),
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

  void _handleMapCreated(ml.MapLibreMapController controller) {
    _nativeController = controller;
    _controller.attachNativeMap(controller);
    controller.onCircleTapped.add(_handleCircleTap);
    controller.onSymbolTapped.add(_handleSymbolTap);
  }

  void _handleStyleLoaded() {
    _styleReady = true;
    _controller.markNativeStyleReady();
    _syncAnnotations();
  }

  void _handleCircleTap(ml.Circle circle) {
    final poiId = circle.data?['poiId'] as String?;
    if (poiId == null || poiId.isEmpty) return;
    widget.onPoiTap?.call(poiId);
  }

  void _handleSymbolTap(ml.Symbol symbol) {
    final poiId = symbol.data?['poiId'] as String?;
    if (poiId == null || poiId.isEmpty) return;
    widget.onPoiTap?.call(poiId);
  }

  Future<void> _syncAnnotations() async {
    final controller = _nativeController;
    if (!_styleReady || controller == null) return;
    final revision = ++_annotationRevision;
    await controller.clearCircles();
    await controller.clearSymbols();
    if (revision != _annotationRevision) return;

    final circles = <ml.CircleOptions>[
      if (widget.currentLocation != null)
        ml.CircleOptions(
          geometry: toMapLibreLatLng(widget.currentLocation!),
          circleRadius: 7,
          circleColor: mapColorHex(_jianBlue),
          circleStrokeColor: '#ffffff',
          circleStrokeWidth: 2.2,
        ),
      for (final poi in widget.pois)
        ml.CircleOptions(
          geometry: toMapLibreLatLng(poi.coordinate),
          circleRadius: poi.id == widget.selectedPoiId ? 11 : 8,
          circleColor: poi.id == widget.selectedPoiId
              ? mapColorHex(_jianBlue)
              : '#ffffff',
          circleStrokeColor: poi.id == widget.selectedPoiId
              ? '#ffffff'
              : '#8a9499',
          circleStrokeWidth: poi.id == widget.selectedPoiId ? 2.6 : 1.4,
        ),
    ];
    final circleData = <Map<String, dynamic>>[
      if (widget.currentLocation != null) {'kind': 'current_location'},
      for (final poi in widget.pois) {'kind': 'poi', 'poiId': poi.id},
    ];
    if (circles.isNotEmpty) {
      await controller.addCircles(circles, circleData);
    }
    if (revision != _annotationRevision) return;
    await controller.setSymbolTextAllowOverlap(false);
    await controller.addSymbols(
      [
        for (final poi in widget.pois)
          ml.SymbolOptions(
            geometry: toMapLibreLatLng(poi.coordinate),
            textField: poi.name,
            textSize: poi.id == widget.selectedPoiId ? 14 : 12,
            textColor: mapColorHex(
              poi.id == widget.selectedPoiId
                  ? _jianBlue
                  : jianTripMapNeutralText,
            ),
            textHaloColor: '#ffffff',
            textHaloWidth: 1.8,
            textAnchor: 'top',
            textOffset: const Offset(0, 1.1),
            zIndex: poi.id == widget.selectedPoiId ? 20 : 10,
          ),
      ],
      [
        for (final poi in widget.pois) {'kind': 'poi', 'poiId': poi.id},
      ],
    );
  }
}

class _TripMapFallbackCanvas extends StatelessWidget {
  final List<MapPoiMarkerData> pois;
  final LatLng initialCenter;
  final LatLng? currentLocation;
  final String? selectedPoiId;
  final ValueChanged<String>? onPoiTap;
  final EdgeInsets padding;
  final TripMapController controller;

  const _TripMapFallbackCanvas({
    required this.pois,
    required this.initialCenter,
    required this.currentLocation,
    required this.selectedPoiId,
    required this.onPoiTap,
    required this.padding,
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
                    for (final poi in pois)
                      _PositionedCoordinate(
                        point: projection.project(poi.coordinate, size),
                        size: poi.id == selectedPoiId
                            ? selectedMapPoiMarkerSize
                            : mapPoiMarkerSize,
                        child: MapPoiMarker(
                          key: Key('map_poi_${poi.id}'),
                          poi: poi,
                          selected: poi.id == selectedPoiId,
                          onTap: onPoiTap == null
                              ? null
                              : () => onPoiTap!(poi.id),
                        ),
                      ),
                    if (currentLocation != null)
                      _PositionedCoordinate(
                        point: projection.project(currentLocation!, size),
                        size: currentLocationMarkerSize,
                        child: const _CurrentLocationDot(
                          key: Key('map_current_location'),
                        ),
                      ),
                    const JianTripMapAttribution(),
                    if (padding != EdgeInsets.zero)
                      IgnorePointer(
                        child: Padding(
                          padding: padding,
                          child: const SizedBox.expand(),
                        ),
                      ),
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

class _PositionedCoordinate extends StatelessWidget {
  final Offset point;
  final double size;
  final Widget child;

  const _PositionedCoordinate({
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

@Deprecated('Use TripMapCanvas for the real draggable map.')
class MockMapCanvas extends TripMapCanvas {
  MockMapCanvas({
    super.key,
    required List<MockMapPoi> pois,
    bool showCurrentLocation = false,
    super.padding,
  }) : super(
         pois: [
           for (final poi in pois)
             MapPoiMarkerData(
               id: poi.id,
               name: poi.name,
               coordinate: poi.coordinate,
               icon: poi.icon,
             ),
         ],
         currentLocation: showCurrentLocation ? dalianMapCenter : null,
         initialCenter: dalianMapCenter,
       );
}

class MapPoiMarker extends StatelessWidget {
  final MapPoiMarkerData poi;
  final bool selected;
  final VoidCallback? onTap;

  const MapPoiMarker({
    super.key,
    required this.poi,
    this.selected = false,
    this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return Tooltip(
      message: poi.name,
      child: GestureDetector(
        onTap: onTap,
        child: AnimatedContainer(
          duration: const Duration(milliseconds: 160),
          decoration: BoxDecoration(
            color: selected ? _jianBlue : Colors.white,
            shape: BoxShape.circle,
            border: Border.all(
              color: Colors.white.withValues(alpha: selected ? 0.95 : 0.75),
              width: selected ? 2 : 1,
            ),
            boxShadow: [
              BoxShadow(
                color: _jianBlue.withValues(alpha: selected ? 0.24 : 0.12),
                blurRadius: selected ? 10 : 7,
                offset: const Offset(0, 3),
              ),
            ],
          ),
          child: Padding(
            padding: EdgeInsets.all(selected ? 7 : 6),
            child: Icon(
              poi.icon,
              color: selected ? Colors.white : _jianTeal,
              size: selected ? 22 : 18,
            ),
          ),
        ),
      ),
    );
  }
}

class _CurrentLocationDot extends StatelessWidget {
  const _CurrentLocationDot({super.key});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: _jianBlue,
        shape: BoxShape.circle,
        border: Border.all(color: Colors.white, width: 2),
        boxShadow: [
          BoxShadow(
            color: _jianBlue.withValues(alpha: 0.24),
            blurRadius: 8,
            spreadRadius: 1.5,
          ),
        ],
      ),
      child: const SizedBox.square(dimension: 14),
    );
  }
}
