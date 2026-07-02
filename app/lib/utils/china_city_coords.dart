import 'package:f_1ztrip/models/async_plan_presentation.dart';
import 'package:latlong2/latlong.dart';

const _cityCoords = <String, LatLng>{
  '北京': LatLng(39.9042, 116.4074),
  '北京南': LatLng(39.8652, 116.3790),
  '上海': LatLng(31.2304, 121.4737),
  '上海虹桥': LatLng(31.1950, 121.3260),
  '广州': LatLng(23.1291, 113.2644),
  '深圳': LatLng(22.5431, 114.0579),
  '杭州': LatLng(30.2741, 120.1551),
  '杭州东': LatLng(30.2908, 120.2095),
  '南京': LatLng(32.0603, 118.7969),
  '南京南': LatLng(31.9766, 118.7978),
  '苏州': LatLng(31.2990, 120.5853),
  '无锡': LatLng(31.4912, 120.3120),
  '宁波': LatLng(29.8683, 121.5440),
  '大连': LatLng(38.9140, 121.6147),
  '大连北': LatLng(39.0153, 121.6013),
  '沈阳': LatLng(41.8057, 123.4315),
  '天津': LatLng(39.3434, 117.3616),
  '济南': LatLng(36.6512, 117.1201),
  '青岛': LatLng(36.0671, 120.3826),
  '郑州': LatLng(34.7466, 113.6254),
  '西安': LatLng(34.3416, 108.9398),
  '武汉': LatLng(30.5928, 114.3055),
  '长沙': LatLng(28.2282, 112.9388),
  '成都': LatLng(30.5728, 104.0668),
  '重庆': LatLng(29.4316, 106.9123),
  '厦门': LatLng(24.4798, 118.0894),
  '福州': LatLng(26.0745, 119.2965),
  '合肥': LatLng(31.8206, 117.2272),
  '南昌': LatLng(28.6820, 115.8582),
  '昆明': LatLng(25.0389, 102.7183),
  '贵阳': LatLng(26.6470, 106.6302),
  '南宁': LatLng(22.8170, 108.3669),
  '三亚': LatLng(18.2528, 109.5119),
  '海口': LatLng(20.0440, 110.1999),
  '哈尔滨': LatLng(45.8038, 126.5349),
  '长春': LatLng(43.8171, 125.3235),
};

LatLng? resolveChinaPlaceCoord(String name) {
  final normalized = name
      .replaceAll('站', '')
      .replaceAll('市', '')
      .replaceAll('中国', '')
      .trim();
  if (normalized.isEmpty) return null;
  final exact = _cityCoords[normalized] ?? _cityCoords[name.trim()];
  if (exact != null) return exact;
  for (final entry in _cityCoords.entries) {
    if (normalized.contains(entry.key) || entry.key.contains(normalized)) {
      return entry.value;
    }
  }
  return null;
}

List<LatLng> coordsFromTicketOptions(List<TicketPlanOption> options) {
  final coords = <LatLng>[];
  final seen = <String>{};
  for (final option in options) {
    for (final leg in option.legs) {
      for (final name in [leg.from, leg.to]) {
        final coord = resolveChinaPlaceCoord(name);
        if (coord == null) continue;
        final key = '${coord.latitude},${coord.longitude}';
        if (seen.add(key)) coords.add(coord);
      }
    }
    if (coords.length >= 2) break;
  }
  return coords;
}

LatLng centerOfCoords(List<LatLng> coords, LatLng fallback) {
  if (coords.isEmpty) return fallback;
  final lat =
      coords.map((c) => c.latitude).reduce((a, b) => a + b) / coords.length;
  final lng =
      coords.map((c) => c.longitude).reduce((a, b) => a + b) / coords.length;
  return LatLng(lat, lng);
}
