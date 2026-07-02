import 'package:flutter/material.dart';
import 'package:latlong2/latlong.dart';

class MockDestination {
  final String name;
  final String subtitle;
  final bool highlighted;

  const MockDestination({
    required this.name,
    required this.subtitle,
    this.highlighted = false,
  });
}

class MockMapPoi {
  final String id;
  final String name;
  final IconData icon;
  final Offset position;
  final LatLng coordinate;

  const MockMapPoi({
    required this.id,
    required this.name,
    required this.icon,
    required this.position,
    required this.coordinate,
  });
}

class MockTopic {
  final String id;
  final String title;
  final String subtitle;
  final String tag;
  final int placeCount;
  final String assetPath;
  final String author;
  final String description;
  final List<MockMapPoi> pois;

  const MockTopic({
    required this.id,
    required this.title,
    required this.subtitle,
    required this.tag,
    required this.placeCount,
    required this.assetPath,
    required this.author,
    required this.description,
    required this.pois,
  });
}

class MockTravelPlan {
  final String id;
  final String title;
  final String destination;
  final String dateRange;
  final String statusLabel;
  final String summary;
  final int placeCount;
  final String updatedLabel;
  final String assetPath;
  final double progress;

  const MockTravelPlan({
    required this.id,
    required this.title,
    required this.destination,
    required this.dateRange,
    required this.statusLabel,
    required this.summary,
    required this.placeCount,
    required this.updatedLabel,
    required this.assetPath,
    required this.progress,
  });
}

class MockExplorePlace {
  final String name;
  final String description;
  final String assetPath;
  final String planCount;
  final String distance;
  final IconData icon;
  final Offset position;
  final LatLng coordinate;

  const MockExplorePlace({
    required this.name,
    required this.description,
    required this.assetPath,
    required this.planCount,
    required this.distance,
    required this.icon,
    required this.position,
    required this.coordinate,
  });
}

class MockExploreRegion {
  final String cityName;
  final String districtName;
  final String weather;
  final String summary;
  final List<String> filters;
  final List<MockExplorePlace> places;

  const MockExploreRegion({
    required this.cityName,
    required this.districtName,
    required this.weather,
    required this.summary,
    required this.filters,
    required this.places,
  });
}

const mockDestinations = [
  MockDestination(name: '大连市', subtitle: '中国辽宁省大连市', highlighted: true),
  MockDestination(name: '大阪市', subtitle: '日本大阪府大阪市'),
  MockDestination(name: '连云港市', subtitle: '中国江苏省连云港市'),
  MockDestination(name: '大阪府', subtitle: '日本大阪府'),
  MockDestination(name: '大田', subtitle: '日本东京都大田'),
  MockDestination(name: '意大利', subtitle: '意大利'),
  MockDestination(name: '大同市', subtitle: '中国山西省大同市'),
  MockDestination(name: '澳大利亚', subtitle: '澳大利亚'),
  MockDestination(name: '加拿大', subtitle: '加拿大'),
  MockDestination(name: '大津', subtitle: '日本滋贺县大津'),
];

const mockTrainCities = [
  MockDestination(name: '北京', subtitle: '中国北京市'),
  MockDestination(name: '上海', subtitle: '中国上海市'),
  MockDestination(name: '广州', subtitle: '中国广东省广州市'),
  MockDestination(name: '深圳', subtitle: '中国广东省深圳市'),
  MockDestination(name: '杭州', subtitle: '中国浙江省杭州市'),
  MockDestination(name: '南京', subtitle: '中国江苏省南京市'),
  MockDestination(name: '苏州', subtitle: '中国江苏省苏州市'),
  MockDestination(name: '成都', subtitle: '中国四川省成都市'),
  MockDestination(name: '重庆', subtitle: '中国重庆市'),
  MockDestination(name: '武汉', subtitle: '中国湖北省武汉市'),
  MockDestination(name: '西安', subtitle: '中国陕西省西安市'),
  MockDestination(name: '天津', subtitle: '中国天津市'),
  MockDestination(name: '长沙', subtitle: '中国湖南省长沙市'),
  MockDestination(name: '郑州', subtitle: '中国河南省郑州市'),
  MockDestination(name: '济南', subtitle: '中国山东省济南市'),
  MockDestination(name: '青岛', subtitle: '中国山东省青岛市'),
  MockDestination(name: '厦门', subtitle: '中国福建省厦门市'),
  MockDestination(name: '福州', subtitle: '中国福建省福州市'),
  MockDestination(name: '合肥', subtitle: '中国安徽省合肥市'),
  MockDestination(name: '南昌', subtitle: '中国江西省南昌市'),
  MockDestination(name: '昆明', subtitle: '中国云南省昆明市'),
  MockDestination(name: '贵阳', subtitle: '中国贵州省贵阳市'),
  MockDestination(name: '南宁', subtitle: '中国广西壮族自治区南宁市'),
  MockDestination(name: '海口', subtitle: '中国海南省海口市'),
  MockDestination(name: '三亚', subtitle: '中国海南省三亚市'),
  MockDestination(name: '哈尔滨', subtitle: '中国黑龙江省哈尔滨市'),
  MockDestination(name: '长春', subtitle: '中国吉林省长春市'),
  MockDestination(name: '沈阳', subtitle: '中国辽宁省沈阳市'),
  MockDestination(name: '大连', subtitle: '中国辽宁省大连市'),
  MockDestination(name: '石家庄', subtitle: '中国河北省石家庄市'),
  MockDestination(name: '太原', subtitle: '中国山西省太原市'),
  MockDestination(name: '呼和浩特', subtitle: '中国内蒙古自治区呼和浩特市'),
  MockDestination(name: '兰州', subtitle: '中国甘肃省兰州市'),
  MockDestination(name: '西宁', subtitle: '中国青海省西宁市'),
  MockDestination(name: '银川', subtitle: '中国宁夏回族自治区银川市'),
  MockDestination(name: '乌鲁木齐', subtitle: '中国新疆维吾尔自治区乌鲁木齐市'),
  MockDestination(name: '拉萨', subtitle: '中国西藏自治区拉萨市'),
  MockDestination(name: '香港', subtitle: '中国香港特别行政区'),
];

const mockTravelPlans = [
  MockTravelPlan(
    id: 'dalian-weekend',
    title: '大连周末慢旅行',
    destination: '大连市',
    dateRange: '06.01 - 06.03',
    statusLabel: '正在完善',
    summary: '海边散步、山景、咖啡和轻松晚餐，节奏不要太赶。',
    placeCount: 8,
    updatedLabel: '今天 08:20',
    assetPath: 'assets/images/west_lake_hangzhou.jpg',
    progress: 0.62,
  ),
  MockTravelPlan(
    id: 'hangzhou-nature',
    title: '杭州自然放空日',
    destination: '杭州市',
    dateRange: '待定',
    statusLabel: '草稿',
    summary: '先收藏几个安静地点，后面再补交通和当天路线。',
    placeCount: 5,
    updatedLabel: '昨天 21:14',
    assetPath: 'assets/images/plane_window.jpg',
    progress: 0.34,
  ),
];

const mockTopics = [
  MockTopic(
    id: 'hangzhou-layoff-nature',
    title: '防止你失业后在杭州不知道做什么',
    subtitle: '15个地点',
    tag: '出门转转',
    placeCount: 15,
    assetPath: 'assets/images/west_lake_hangzhou.jpg',
    author: '简旅编辑部',
    description: '暂时没有班上的日子，不如交给大自然吧！这15个杭州的安静角落，待一整天也不花一分钱。',
    pois: [
      MockMapPoi(
        id: 'west_lake',
        name: '西湖',
        icon: Icons.park_rounded,
        position: Offset(0.70, 0.44),
        coordinate: LatLng(30.2445, 120.1430),
      ),
      MockMapPoi(
        id: 'longjing',
        name: '龙井',
        icon: Icons.park_rounded,
        position: Offset(0.64, 0.58),
        coordinate: LatLng(30.2188, 120.1146),
      ),
      MockMapPoi(
        id: 'botanical',
        name: '植物园',
        icon: Icons.park_rounded,
        position: Offset(0.56, 0.48),
        coordinate: LatLng(30.2556, 120.1247),
      ),
      MockMapPoi(
        id: 'jiuxi',
        name: '九溪',
        icon: Icons.park_rounded,
        position: Offset(0.62, 0.72),
        coordinate: LatLng(30.1936, 120.1152),
      ),
      MockMapPoi(
        id: 'liangzhu',
        name: '良渚文化艺术中心',
        icon: Icons.park_rounded,
        position: Offset(0.18, 0.18),
        coordinate: LatLng(30.3759, 120.0396),
      ),
    ],
  ),
  MockTopic(
    id: 'nanjing-rain-walk',
    title: '雨季，金陵城漫步的好去处',
    subtitle: '10个地点',
    tag: '深度旅行',
    placeCount: 10,
    assetPath: 'assets/images/hotel_room.jpg',
    author: '简旅编辑部',
    description: '把湿润的街巷、老城墙和咖啡馆串成一条慢路线，适合雨天也不想宅着的人。',
    pois: [
      MockMapPoi(
        id: 'xuanwu',
        name: '玄武湖',
        icon: Icons.water_rounded,
        position: Offset(0.54, 0.36),
        coordinate: LatLng(32.0754, 118.7965),
      ),
      MockMapPoi(
        id: 'city_wall',
        name: '明城墙',
        icon: Icons.account_balance_rounded,
        position: Offset(0.62, 0.42),
        coordinate: LatLng(32.0647, 118.7937),
      ),
      MockMapPoi(
        id: 'laomendong',
        name: '老门东',
        icon: Icons.storefront_rounded,
        position: Offset(0.68, 0.62),
        coordinate: LatLng(32.0083, 118.7893),
      ),
    ],
  ),
];

const mockExploreRegion = MockExploreRegion(
  cityName: '大连市',
  districtName: '金州区',
  weather: '小雨 22°-24°',
  summary: '海风把渔船的腥味和刚捞上来的海鲜一起吹到岸上，这里的鲜是带着咸味的。基于用户真实数据，已为你梳理当前区域热门去处。',
  filters: ['景点', '美食', '饮品', '购物', '住宿'],
  places: [
    MockExplorePlace(
      name: '大黑山景区',
      description: '大黑山位于大连金州区，是辽南第一高峰，适合半日登山和俯瞰城市海岸线。',
      assetPath: 'assets/images/west_lake_hangzhou.jpg',
      planCount: '810人规划',
      distance: '3.3km',
      icon: Icons.park_rounded,
      position: Offset(0.34, 0.32),
      coordinate: LatLng(39.0963, 121.7548),
    ),
    MockExplorePlace(
      name: '劳动公园',
      description: '城市里的轻松散步点，适合雨停后的短暂停留。',
      assetPath: 'assets/images/plane_window.jpg',
      planCount: '276人规划',
      distance: '1.8km',
      icon: Icons.park_rounded,
      position: Offset(0.62, 0.58),
      coordinate: LatLng(38.9176, 121.6373),
    ),
    MockExplorePlace(
      name: '大连艺术学院',
      description: '校园周边有安静咖啡和展览空间，适合临时改变行程。',
      assetPath: 'assets/images/hotel_room.jpg',
      planCount: '192人规划',
      distance: '2.1km',
      icon: Icons.location_on_rounded,
      position: Offset(0.54, 0.42),
      coordinate: LatLng(39.0848, 121.7290),
    ),
  ],
);
