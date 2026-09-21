import 'package:flutter/material.dart';
import 'package:latlong2/latlong.dart';

enum MapQueryStatus { idle, loading, data, partial, error }

class MapSourceStatus {
  final bool enabled;
  final bool success;
  final String message;

  const MapSourceStatus({
    required this.enabled,
    required this.success,
    this.message = '',
  });

  factory MapSourceStatus.fromJson(Map<String, dynamic> json) {
    return MapSourceStatus(
      enabled: json['enabled'] as bool? ?? false,
      success: json['success'] as bool? ?? false,
      message: json['message'] as String? ?? '',
    );
  }
}

class CitySearchResult {
  final String cityId;
  final String name;
  final String displayName;
  final String province;
  final String district;
  final double lat;
  final double lng;

  const CitySearchResult({
    required this.cityId,
    required this.name,
    required this.displayName,
    required this.province,
    required this.district,
    required this.lat,
    required this.lng,
  });

  factory CitySearchResult.fromJson(Map<String, dynamic> json) {
    return CitySearchResult(
      cityId: json['city_id'] as String? ?? '',
      name: json['name'] as String? ?? '',
      displayName: json['display_name'] as String? ?? '',
      province: json['province'] as String? ?? '',
      district: json['district'] as String? ?? '',
      lat: (json['lat'] as num?)?.toDouble() ?? 0,
      lng: (json['lng'] as num?)?.toDouble() ?? 0,
    );
  }

  String get subtitle {
    if (displayName.trim().isNotEmpty) {
      return displayName;
    }
    return [
      province,
      district,
    ].where((item) => item.trim().isNotEmpty).join(' · ');
  }

  LatLng get coordinate => LatLng(lat, lng);
}

class PoiPhoto {
  final String title;
  final String url;

  const PoiPhoto({this.title = '', required this.url});

  factory PoiPhoto.fromJson(Map<String, dynamic> json) {
    return PoiPhoto(
      title: json['title'] as String? ?? '',
      url: json['url'] as String? ?? '',
    );
  }
}

class PoiSearchResult {
  final String poiId;
  final String source;
  final String name;
  final String address;
  final String cityName;
  final String category;
  final double lat;
  final double lng;
  final int? distanceMeters;
  final int? score;
  final String province;
  final String district;
  final List<PoiPhoto> photos;

  const PoiSearchResult({
    required this.poiId,
    required this.source,
    required this.name,
    required this.address,
    required this.cityName,
    required this.category,
    required this.lat,
    required this.lng,
    this.distanceMeters,
    this.score,
    this.province = '',
    this.district = '',
    this.photos = const [],
  });

  factory PoiSearchResult.fromJson(Map<String, dynamic> json) {
    final rawPhotos = json['photos'] as List? ?? const [];
    return PoiSearchResult(
      poiId: json['poi_id'] as String? ?? '',
      source: json['source'] as String? ?? '',
      name: json['name'] as String? ?? '',
      address: json['address'] as String? ?? '',
      cityName: json['city_name'] as String? ?? '',
      category: json['category'] as String? ?? '',
      lat: (json['lat'] as num?)?.toDouble() ?? 0,
      lng: (json['lng'] as num?)?.toDouble() ?? 0,
      distanceMeters: json['distance_meters'] as int?,
      score: json['score'] as int?,
      province: json['province'] as String? ?? '',
      district: json['district'] as String? ?? '',
      photos: rawPhotos
          .whereType<Map>()
          .map((item) => PoiPhoto.fromJson(Map<String, dynamic>.from(item)))
          .where((photo) => photo.url.trim().isNotEmpty)
          .toList(),
    );
  }

  LatLng get coordinate => LatLng(lat, lng);

  String? get primaryPhotoUrl {
    for (final photo in photos) {
      final url = photo.url.trim();
      if (url.isNotEmpty) {
        return url;
      }
    }
    return null;
  }

  String get subtitle {
    final parts = <String>[
      if (cityName.trim().isNotEmpty) cityName,
      if (address.trim().isNotEmpty) address,
    ];
    return parts.join(' · ');
  }
}

class PoiSearchResponse {
  final List<PoiSearchResult> pois;
  final bool partial;
  final Map<String, MapSourceStatus> sourceStatus;

  const PoiSearchResponse({
    required this.pois,
    required this.partial,
    required this.sourceStatus,
  });

  factory PoiSearchResponse.fromJson(Map<String, dynamic> json) {
    final rawPois = json['pois'] as List? ?? const [];
    return PoiSearchResponse(
      pois: rawPois
          .whereType<Map>()
          .map(
            (item) => PoiSearchResult.fromJson(Map<String, dynamic>.from(item)),
          )
          .toList(),
      partial: json['partial'] as bool? ?? false,
      sourceStatus: _sourceStatusFromJson(json['source_status']),
    );
  }
}

class CitySearchResponse {
  final List<CitySearchResult> cities;
  final bool partial;
  final Map<String, MapSourceStatus> sourceStatus;

  const CitySearchResponse({
    required this.cities,
    required this.partial,
    required this.sourceStatus,
  });

  factory CitySearchResponse.fromJson(Map<String, dynamic> json) {
    final rawCities = json['cities'] as List? ?? const [];
    return CitySearchResponse(
      cities: rawCities
          .whereType<Map>()
          .map(
            (item) =>
                CitySearchResult.fromJson(Map<String, dynamic>.from(item)),
          )
          .toList(),
      partial: json['partial'] as bool? ?? false,
      sourceStatus: _sourceStatusFromJson(json['source_status']),
    );
  }
}

Map<String, MapSourceStatus> _sourceStatusFromJson(Object? value) {
  if (value is! Map) {
    return const {};
  }
  return value.map(
    (key, item) => MapEntry(
      key.toString(),
      MapSourceStatus.fromJson(Map<String, dynamic>.from(item as Map)),
    ),
  );
}

class MapQueryState<T> {
  final MapQueryStatus status;
  final T data;
  final String message;
  final bool partial;
  final Map<String, MapSourceStatus> sourceStatus;

  const MapQueryState({
    required this.status,
    required this.data,
    this.message = '',
    this.partial = false,
    this.sourceStatus = const {},
  });

  factory MapQueryState.idle(T data) =>
      MapQueryState(status: MapQueryStatus.idle, data: data);

  factory MapQueryState.loading(T data) =>
      MapQueryState(status: MapQueryStatus.loading, data: data);

  factory MapQueryState.data(
    T data, {
    bool partial = false,
    Map<String, MapSourceStatus> sourceStatus = const {},
  }) => MapQueryState(
    status: partial ? MapQueryStatus.partial : MapQueryStatus.data,
    data: data,
    partial: partial,
    sourceStatus: sourceStatus,
  );

  factory MapQueryState.error(
    T data,
    String message, {
    Map<String, MapSourceStatus> sourceStatus = const {},
  }) => MapQueryState(
    status: MapQueryStatus.error,
    data: data,
    message: message,
    sourceStatus: sourceStatus,
  );
}

class MapPoiMarkerData {
  final String id;
  final String name;
  final LatLng coordinate;
  final IconData icon;

  const MapPoiMarkerData({
    required this.id,
    required this.name,
    required this.coordinate,
    required this.icon,
  });
}

MapPoiMarkerData markerFromPoi(PoiSearchResult poi) {
  return MapPoiMarkerData(
    id: poi.poiId,
    name: poi.name,
    coordinate: poi.coordinate,
    icon: mapIconForCategory(poi.category),
  );
}

IconData mapIconForCategory(String category) {
  final value = category.toLowerCase();
  if (value.contains('酒店') || value.contains('住宿')) {
    return Icons.hotel_rounded;
  }
  if (value.contains('餐') || value.contains('美食') || value.contains('咖啡')) {
    return Icons.restaurant_rounded;
  }
  if (value.contains('购物') || value.contains('商场')) {
    return Icons.shopping_bag_rounded;
  }
  if (value.contains('交通') || value.contains('地铁') || value.contains('车站')) {
    return Icons.directions_transit_rounded;
  }
  return Icons.place_rounded;
}

class DestinationSearchSelection {
  final CitySearchResult? city;
  final PoiSearchResult? poi;

  const DestinationSearchSelection.city(this.city) : poi = null;

  const DestinationSearchSelection.poi(this.poi) : city = null;
}
