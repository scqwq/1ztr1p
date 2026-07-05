import 'dart:async';
import 'dart:math' as math;

import 'package:f_1ztrip/widgets/map_runtime.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:latlong2/latlong.dart' as ll;
import 'package:maplibre_gl/maplibre_gl.dart' as ml;

const jianTripVectorStyleAsset = 'assets/maps/jiantrip_positron.json';
const jianTripMapAttributionText = 'OpenStreetMap · OpenFreeMap';
const jianTripMapBackground = Color(0xffeef0ec);
const jianTripMapPrimary = Color(0xff159df2);
const jianTripMapTeal = Color(0xff33d7bd);
const jianTripMapRoute = Color(0xff159df2);
const jianTripMapNeutralText = Color(0xff4f5961);

bool get useNativeVectorMap {
  if (isFlutterTestRuntime) return false;
  if (kIsWeb) return true;
  return switch (defaultTargetPlatform) {
    TargetPlatform.android || TargetPlatform.iOS => true,
    _ => false,
  };
}

ml.LatLng toMapLibreLatLng(ll.LatLng value) {
  return ml.LatLng(value.latitude, value.longitude);
}

ll.LatLng fromMapLibreLatLng(ml.LatLng value) {
  return ll.LatLng(value.latitude, value.longitude);
}

String mapColorHex(Color color) {
  final value = color.toARGB32();
  final rgb = value & 0x00ffffff;
  return '#${rgb.toRadixString(16).padLeft(6, '0')}';
}

ml.LatLngBounds mapLibreBoundsFor(Iterable<ll.LatLng> coordinates) {
  final list = coordinates.toList(growable: false);
  if (list.isEmpty) {
    final center = toMapLibreLatLng(const ll.LatLng(39.0872, 121.7441));
    return ml.LatLngBounds(southwest: center, northeast: center);
  }
  var minLat = list.first.latitude;
  var maxLat = list.first.latitude;
  var minLng = list.first.longitude;
  var maxLng = list.first.longitude;
  for (final item in list.skip(1)) {
    minLat = math.min(minLat, item.latitude);
    maxLat = math.max(maxLat, item.latitude);
    minLng = math.min(minLng, item.longitude);
    maxLng = math.max(maxLng, item.longitude);
  }
  const padding = 0.001;
  if ((maxLat - minLat).abs() < padding) {
    minLat -= padding;
    maxLat += padding;
  }
  if ((maxLng - minLng).abs() < padding) {
    minLng -= padding;
    maxLng += padding;
  }
  return ml.LatLngBounds(
    southwest: ml.LatLng(minLat, minLng),
    northeast: ml.LatLng(maxLat, maxLng),
  );
}

class TripMapCamera {
  final ll.LatLng center;
  final double zoom;

  const TripMapCamera({required this.center, required this.zoom});
}

class TripMapController extends ChangeNotifier {
  TripMapCamera _camera = const TripMapCamera(
    center: ll.LatLng(39.0872, 121.7441),
    zoom: 12.2,
  );
  ml.MapLibreMapController? _nativeController;
  ml.CameraUpdate? _pendingCamera;
  bool _styleReady = false;

  TripMapCamera get camera => _camera;
  bool get isNativeReady => _nativeController != null && _styleReady;

  void initialize({required ll.LatLng center, required double zoom}) {
    _camera = TripMapCamera(center: center, zoom: zoom);
  }

  void attachNativeMap(ml.MapLibreMapController controller) {
    _nativeController = controller;
    _styleReady = false;
  }

  void detachNativeMap(ml.MapLibreMapController controller) {
    if (!identical(_nativeController, controller)) return;
    _nativeController = null;
    _styleReady = false;
  }

  void markNativeStyleReady() {
    _styleReady = true;
    final pending = _pendingCamera;
    if (pending != null) {
      _pendingCamera = null;
      unawaited(_animateNativeCamera(pending));
    }
  }

  void move(ll.LatLng center, double zoom, {Offset? offset}) {
    _camera = TripMapCamera(center: center, zoom: zoom);
    notifyListeners();
    _queueOrMoveNative(
      ml.CameraUpdate.newLatLngZoom(toMapLibreLatLng(center), zoom),
    );
  }

  void fitCoordinates(
    Iterable<ll.LatLng> coordinates, {
    double singlePointZoom = 13.4,
    double left = 32,
    double top = 32,
    double right = 32,
    double bottom = 32,
  }) {
    final list = coordinates.toList(growable: false);
    if (list.isEmpty) return;
    if (list.length == 1) {
      move(list.first, singlePointZoom);
      return;
    }
    final bounds = mapLibreBoundsFor(list);
    final center = ll.LatLng(
      (bounds.southwest.latitude + bounds.northeast.latitude) / 2,
      (bounds.southwest.longitude + bounds.northeast.longitude) / 2,
    );
    _camera = TripMapCamera(center: center, zoom: _camera.zoom);
    notifyListeners();
    _queueOrMoveNative(
      ml.CameraUpdate.newLatLngBounds(
        bounds,
        left: left,
        top: top,
        right: right,
        bottom: bottom,
      ),
    );
  }

  void _queueOrMoveNative(ml.CameraUpdate update) {
    final controller = _nativeController;
    if (controller == null || !_styleReady) {
      _pendingCamera = update;
      return;
    }
    unawaited(_animateNativeCamera(update));
  }

  Future<void> _animateNativeCamera(ml.CameraUpdate update) async {
    final controller = _nativeController;
    if (controller == null) return;
    await controller.animateCamera(
      update,
      duration: const Duration(milliseconds: 360),
    );
  }
}

class MapCoordinateProjection {
  final List<ll.LatLng> coordinates;
  final ll.LatLng fallbackCenter;

  const MapCoordinateProjection({
    required this.coordinates,
    required this.fallbackCenter,
  });

  Offset project(ll.LatLng coordinate, Size size, {double padding = 36}) {
    final bounds = _bounds();
    final usableWidth = math.max(1, size.width - padding * 2);
    final usableHeight = math.max(1, size.height - padding * 2);
    final lngSpan = math.max(0.001, bounds.maxLng - bounds.minLng);
    final latSpan = math.max(0.001, bounds.maxLat - bounds.minLat);
    final x =
        padding +
        ((coordinate.longitude - bounds.minLng) / lngSpan) * usableWidth;
    final y =
        padding +
        (1 - ((coordinate.latitude - bounds.minLat) / latSpan)) * usableHeight;
    return Offset(
      x.clamp(padding, size.width - padding),
      y.clamp(padding, size.height - padding),
    );
  }

  _CoordinateBounds _bounds() {
    final list = coordinates.isEmpty ? [fallbackCenter] : coordinates;
    var minLat = list.first.latitude;
    var maxLat = list.first.latitude;
    var minLng = list.first.longitude;
    var maxLng = list.first.longitude;
    for (final item in list.skip(1)) {
      minLat = math.min(minLat, item.latitude);
      maxLat = math.max(maxLat, item.latitude);
      minLng = math.min(minLng, item.longitude);
      maxLng = math.max(maxLng, item.longitude);
    }
    const minSpan = 0.01;
    if (maxLat - minLat < minSpan) {
      final center = (minLat + maxLat) / 2;
      minLat = center - minSpan / 2;
      maxLat = center + minSpan / 2;
    }
    if (maxLng - minLng < minSpan) {
      final center = (minLng + maxLng) / 2;
      minLng = center - minSpan / 2;
      maxLng = center + minSpan / 2;
    }
    return _CoordinateBounds(
      minLat: minLat,
      maxLat: maxLat,
      minLng: minLng,
      maxLng: maxLng,
    );
  }
}

class _CoordinateBounds {
  final double minLat;
  final double maxLat;
  final double minLng;
  final double maxLng;

  const _CoordinateBounds({
    required this.minLat,
    required this.maxLat,
    required this.minLng,
    required this.maxLng,
  });
}

class JianTripMapFallbackBackground extends StatelessWidget {
  final Widget child;

  const JianTripMapFallbackBackground({super.key, required this.child});

  @override
  Widget build(BuildContext context) {
    return CustomPaint(painter: const _FallbackMapPainter(), child: child);
  }
}

class JianTripMapAttribution extends StatelessWidget {
  const JianTripMapAttribution({super.key});

  @override
  Widget build(BuildContext context) {
    return Positioned(
      left: 8,
      bottom: 8,
      child: DecoratedBox(
        decoration: BoxDecoration(
          color: Colors.white.withValues(alpha: 0.78),
          borderRadius: BorderRadius.circular(4),
        ),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 3),
          child: Text(
            jianTripMapAttributionText,
            style: Theme.of(context).textTheme.labelSmall?.copyWith(
              color: jianTripMapNeutralText,
              fontSize: 9,
            ),
          ),
        ),
      ),
    );
  }
}

class _FallbackMapPainter extends CustomPainter {
  const _FallbackMapPainter();

  @override
  void paint(Canvas canvas, Size size) {
    canvas.drawRect(Offset.zero & size, Paint()..color = jianTripMapBackground);
    final water = Paint()
      ..color = const Color(0xffd7dddd)
      ..style = PaintingStyle.stroke
      ..strokeWidth = 16
      ..strokeCap = StrokeCap.round;
    final roadMajor = Paint()
      ..color = Colors.white.withValues(alpha: 0.86)
      ..style = PaintingStyle.stroke
      ..strokeWidth = 8
      ..strokeCap = StrokeCap.round;
    final roadMinor = Paint()
      ..color = const Color(0xffd6d9d6)
      ..style = PaintingStyle.stroke
      ..strokeWidth = 2
      ..strokeCap = StrokeCap.round;

    final waterPath = Path()
      ..moveTo(-24, size.height * 0.62)
      ..cubicTo(
        size.width * 0.22,
        size.height * 0.48,
        size.width * 0.52,
        size.height * 0.8,
        size.width + 24,
        size.height * 0.56,
      );
    canvas.drawPath(waterPath, water);

    for (var i = 0; i < 8; i++) {
      final y = (i + 1) * size.height / 9;
      canvas.drawLine(Offset(0, y), Offset(size.width, y + 18), roadMinor);
    }
    for (var i = 0; i < 6; i++) {
      final x = (i + 1) * size.width / 7;
      canvas.drawLine(Offset(x, 0), Offset(x - 22, size.height), roadMinor);
    }
    canvas.drawLine(
      Offset(-20, size.height * 0.28),
      Offset(size.width + 20, size.height * 0.24),
      roadMajor,
    );
    canvas.drawLine(
      Offset(size.width * 0.18, -20),
      Offset(size.width * 0.72, size.height + 20),
      roadMajor,
    );
  }

  @override
  bool shouldRepaint(covariant CustomPainter oldDelegate) => false;
}
