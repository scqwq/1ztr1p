import 'package:f_1ztrip/models/map_search.dart';
import 'package:f_1ztrip/mock/trip_mock_data.dart';
import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:latlong2/latlong.dart';

const _jianBlue = Color(0xff159df2);
const _jianTeal = Color(0xff33d7bd);
const _mapTileBackground = Color(0xffd6eef7);

const _highDefinitionMapStyle =
    'https://basemaps.cartocdn.com/light_all/{z}/{x}/{y}{r}.png';

const dalianMapCenter = LatLng(39.0872, 121.7441);
const hangzhouMapCenter = LatLng(30.2460, 120.1406);
const nanjingMapCenter = LatLng(32.0457, 118.7904);

class TripMapCanvas extends StatelessWidget {
  final List<MapPoiMarkerData> pois;
  final LatLng initialCenter;
  final double initialZoom;
  final LatLng? currentLocation;
  final MapController? controller;
  final EdgeInsets padding;
  final String? selectedPoiId;
  final ValueChanged<String>? onPoiTap;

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
  });

  @override
  Widget build(BuildContext context) {
    final mapController = controller ?? MapController();
    return ColoredBox(
      color: _mapTileBackground,
      child: FlutterMap(
        mapController: mapController,
        options: MapOptions(
          initialCenter: initialCenter,
          initialZoom: initialZoom,
        ),
        children: [
          TileLayer(
            urlTemplate: _highDefinitionMapStyle,
            retinaMode: MediaQuery.devicePixelRatioOf(context) > 1,
            maxZoom: 20,
            maxNativeZoom: 20,
            userAgentPackageName: 'com.aimmetal.f_1ztrip',
            tileDisplay: const TileDisplay.instantaneous(),
          ),
          MarkerLayer(
            markers: [
              for (final poi in pois)
                Marker(
                  point: poi.coordinate,
                  width: 56,
                  height: 56,
                  child: MapPoiMarker(
                    key: Key('map_poi_${poi.id}'),
                    poi: poi,
                    selected: poi.id == selectedPoiId,
                    onTap: onPoiTap == null ? null : () => onPoiTap!(poi.id),
                  ),
                ),
              if (currentLocation != null)
                Marker(
                  point: currentLocation!,
                  width: 38,
                  height: 38,
                  child: const _CurrentLocationDot(),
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
          if (padding != EdgeInsets.zero)
            IgnorePointer(
              child: Padding(padding: padding, child: const SizedBox.expand()),
            ),
        ],
      ),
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
        child: DecoratedBox(
          decoration: BoxDecoration(
            color: selected ? _jianBlue : Colors.white,
            shape: BoxShape.circle,
            boxShadow: [
              BoxShadow(
                color: _jianBlue.withValues(alpha: 0.16),
                blurRadius: 12,
                offset: const Offset(0, 4),
              ),
            ],
          ),
          child: Padding(
            padding: const EdgeInsets.all(8),
            child: Icon(
              poi.icon,
              color: selected ? Colors.white : _jianTeal,
              size: 24,
            ),
          ),
        ),
      ),
    );
  }
}

class _CurrentLocationDot extends StatelessWidget {
  const _CurrentLocationDot();

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: _jianBlue,
        shape: BoxShape.circle,
        border: Border.all(color: Colors.white, width: 3),
        boxShadow: [
          BoxShadow(
            color: _jianBlue.withValues(alpha: 0.3),
            blurRadius: 14,
            spreadRadius: 4,
          ),
        ],
      ),
      child: const SizedBox.square(dimension: 22),
    );
  }
}
