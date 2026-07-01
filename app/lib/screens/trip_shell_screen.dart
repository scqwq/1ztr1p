import 'package:f_1ztrip/mock/trip_mock_data.dart';
import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/router/navigation.dart';
import 'package:f_1ztrip/screens/async_plan_screen.dart';
import 'package:f_1ztrip/screens/destination_search_screen.dart';
import 'package:f_1ztrip/screens/itinerary_list_screen.dart';
import 'package:f_1ztrip/screens/message_center_screen.dart';
import 'package:f_1ztrip/screens/place_detail_screen.dart';
import 'package:f_1ztrip/screens/user_profile_screen.dart';
import 'package:f_1ztrip/services/location_service.dart';
import 'package:f_1ztrip/widgets/app_toast.dart';
import 'package:f_1ztrip/widgets/jian_design.dart';
import 'package:f_1ztrip/widgets/mock_map_canvas.dart';
import 'package:f_1ztrip/widgets/travel_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:gap/gap.dart';
import 'package:latlong2/latlong.dart';

class TripShellScreen extends StatefulWidget {
  const TripShellScreen({super.key});

  @override
  State<TripShellScreen> createState() => _TripShellScreenState();
}

class _TripShellScreenState extends State<TripShellScreen> {
  int _selectedIndex = 0;

  void _openDestinationSearch() {
    pushAppRoute<void>(
      context,
      AppRoutes.destinationSearch,
      fallbackBuilder: (_) => const DestinationSearchScreen(),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: JianPalette.canvas,
      extendBody: true,
      body: Stack(
        children: [
          IndexedStack(
            index: _selectedIndex,
            children: [
              TripHomeScreen(onCreatePlan: _openDestinationSearch),
              const ItineraryListScreen(),
              const ExploreMapScreen(),
              const UserProfileScreen(showCloseButton: false),
            ],
          ),
          Align(
            alignment: Alignment.bottomCenter,
            child: SafeArea(
              top: false,
              child: Padding(
                padding: const EdgeInsets.fromLTRB(16, 0, 16, 10),
                child: _TripBottomNavigation(
                  selectedIndex: _selectedIndex,
                  onTabSelected: (index) => setState(() => _selectedIndex = index),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class TripHomeScreen extends StatelessWidget {
  final VoidCallback onCreatePlan;

  const TripHomeScreen({super.key, required this.onCreatePlan});

  void _openSearch(BuildContext context) {
    pushAppRoute<void>(
      context,
      AppRoutes.destinationSearch,
      fallbackBuilder: (_) => const DestinationSearchScreen(),
    );
  }

  void _openQuickPrompt(BuildContext context, String prompt) {
    pushAppRoute<void>(
      context,
      AppRoutes.asyncPlan,
      extra: AsyncPlanRouteExtra(
        initialPrompt: prompt,
        autoSubmit: true,
        initialTitle: '快捷服务',
      ),
      fallbackBuilder: (_) => AsyncPlanScreen(
        initialPrompt: prompt,
        autoSubmit: true,
        initialTitle: '快捷服务',
      ),
    );
  }

  void _openPlace(BuildContext context, String title, String subtitle) {
    pushAppRoute<void>(
      context,
      AppRoutes.placeDetail,
      extra: PlaceDetailRouteExtra(
        name: title,
        subtitle: subtitle,
        description: '$title 适合作为旅程中的重点停留点，先收藏，再交给简旅生成按天路线。',
      ),
      fallbackBuilder: (_) => PlaceDetailScreen(name: title, subtitle: subtitle),
    );
  }

  @override
  Widget build(BuildContext context) {
    final quickEntries = [
      (
        asset: 'assets/icon/3d_clips/map.png',
        fallbackAsset: 'assets/icon/3d_clips/map.png',
        label: '行程规划',
        action: () => onCreatePlan(),
      ),
      (
        asset: 'assets/icon/3d_clips/credit-card.png',
        fallbackAsset: 'assets/icon/3d_clips/wallet.png',
        label: '机票火车票',
        action: () => _openQuickPrompt(
          context,
          '帮我比较下周五上海到杭州的高铁和机票，优先推荐省时省心的方案。',
        ),
      ),
      (
        asset: 'assets/icon/3d_clips/bag.png',
        fallbackAsset: 'assets/icon/3d_clips/bag.png',
        label: '酒店住宿',
        action: () => _openQuickPrompt(
          context,
          '帮我推荐适合家庭出游、靠近西湖的酒店，预算每晚 600 元左右。',
        ),
      ),
      (
        asset: 'assets/icon/3d_clips/location.png',
        fallbackAsset: 'assets/icon/3d_clips/location.png',
        label: '景点门票',
        action: () => _openPlace(context, '灵隐寺', '浙江省杭州市西湖区灵隐路法云弄1号'),
      ),
      (
        asset: 'assets/icon/3d_clips/thumb.png',
        fallbackAsset: 'assets/icon/3d_clips/thumb.png',
        label: '更多',
        action: () => pushAppRoute<void>(
          context,
          AppRoutes.profile,
          fallbackBuilder: (_) => const UserProfileScreen(),
        ),
      ),
    ];

    return JianGradientShell(
      height: 325,
      child: SafeArea(
        child: ListView(
          key: const Key('trip_home_scroll'),
          padding: const EdgeInsets.fromLTRB(18, 14, 18, 120),
          children: [
            Row(
              children: [
                const ZTripBrandMark(size: 52),
                const Gap(12),
                Text(
                  '简旅',
                  style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                    color: Colors.white,
                    fontWeight: FontWeight.w900,
                  ),
                ),
                const Spacer(),
                IconButton(
                  onPressed: () => pushAppRoute<void>(
                    context,
                    AppRoutes.messages,
                    fallbackBuilder: (_) => const MessageCenterScreen(),
                  ),
                  icon: const Icon(
                    Icons.notifications_none_rounded,
                    color: Colors.white,
                    size: 28,
                  ),
                ),
              ],
            ),
            const Gap(20),
            Text(
              '你好，旅行者',
              style: Theme.of(context).textTheme.displaySmall?.copyWith(
                color: Colors.white,
                fontWeight: FontWeight.w900,
              ),
            ),
            const Gap(8),
            Text(
              '为你开启美好旅程',
              style: Theme.of(context).textTheme.titleLarge?.copyWith(
                color: Colors.white.withValues(alpha: 0.94),
                fontWeight: FontWeight.w600,
              ),
            ),
            const Gap(24),
            JianSearchPill(
              key: const Key('home_search_entry'),
              hint: '搜索目的地 / 景点 / 酒店 / 攻略',
              onTap: () => _openSearch(context),
            ),
            const Gap(18),
            JianSectionCard(
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 16),
              child: Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  for (final entry in quickEntries)
                    Expanded(
                      child: Jian3dIconTile(
                        assetPath: entry.asset.replaceAll('\\', '/'),
                        label: entry.label,
                        onTap: entry.action,
                      ),
                    ),
                ],
              ),
            ),
            const Gap(18),
            JianSectionCard(
              child: Column(
                children: [
                  JianSectionHeader(
                    title: '智能行程规划',
                    actionLabel: '更多',
                    onActionTap: onCreatePlan,
                  ),
                  const Gap(14),
                  Row(
                    children: [
                      Expanded(
                        flex: 11,
                        child: SizedBox(
                          height: 182,
                          child: ClipRRect(
                            borderRadius: BorderRadius.circular(22),
                            child: const TravelPhotoImage(
                              photo: TravelPhotos.westLake,
                              height: 182,
                              borderRadius: 22,
                            ),
                          ),
                        ),
                      ),
                      const Gap(14),
                      Expanded(
                        flex: 13,
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Row(
                              children: const [
                                Expanded(
                                  child: Text(
                                    '杭州 4 日游',
                                    style: TextStyle(
                                      color: JianPalette.ink,
                                      fontSize: 22,
                                      fontWeight: FontWeight.w900,
                                    ),
                                  ),
                                ),
                                JianBadge(label: '热门推荐'),
                              ],
                            ),
                            const Gap(14),
                            const _MetaRow(
                              icon: Icons.calendar_month_rounded,
                              label: '6月1日 - 6月4日',
                            ),
                            const Gap(8),
                            const Text(
                              '亮点：西湖 · 灵隐寺 · 西溪湿地 · 宋城',
                              style: TextStyle(
                                color: JianPalette.muted,
                                fontSize: 15,
                                height: 1.4,
                              ),
                            ),
                            const Gap(16),
                            JianPrimaryButton(
                              label: '查看行程',
                              onPressed: onCreatePlan,
                              padding: const EdgeInsets.symmetric(
                                horizontal: 18,
                                vertical: 14,
                              ),
                            ),
                          ],
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ),
            const Gap(18),
            JianSectionCard(
              child: Column(
                children: [
                  JianSectionHeader(title: '出行推荐', actionLabel: '更多'),
                  const Gap(14),
                  Row(
                    children: const [
                      Expanded(
                        child: _TravelDealCard(
                          title: '机票推荐',
                          route: '上海 → 北京',
                          date: '6月1日 周六',
                          price: '¥620 起',
                          imageAsset: 'assets/images/plane_window.jpg',
                        ),
                      ),
                      Gap(12),
                      Expanded(
                        child: _TravelDealCard(
                          title: '高铁推荐',
                          route: '上海 → 杭州',
                          date: '6月1日 周六',
                          price: '¥73 起',
                          imageAsset: 'assets/images/beijing_tianjin_train.jpg',
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ),
            const Gap(18),
            JianSectionCard(
              child: Column(
                children: [
                  JianSectionHeader(title: '目的地发现', actionLabel: '更多'),
                  const Gap(14),
                  SizedBox(
                    height: 218,
                    child: ListView(
                      scrollDirection: Axis.horizontal,
                      children: [
                        _DestinationPreviewCard(
                          title: '大理',
                          subtitle: '风花雪月',
                          imageAsset: 'assets/images/west_lake_hangzhou.jpg',
                          onTap: () => _openPlace(context, '大理', '云南省大理白族自治州'),
                        ),
                        const Gap(12),
                        _DestinationPreviewCard(
                          title: '桂林',
                          subtitle: '山水如画',
                          imageAsset: 'assets/images/plane_window.jpg',
                          onTap: () => _openPlace(context, '桂林', '广西壮族自治区桂林市'),
                        ),
                        const Gap(12),
                        _DestinationPreviewCard(
                          title: '厦门',
                          subtitle: '海上花园',
                          imageAsset: 'assets/images/hotel_room.jpg',
                          onTap: () => _openPlace(context, '厦门', '福建省厦门市'),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class ExploreMapScreen extends ConsumerStatefulWidget {
  const ExploreMapScreen({super.key});

  @override
  ConsumerState<ExploreMapScreen> createState() => _ExploreMapScreenState();
}

class _ExploreMapScreenState extends ConsumerState<ExploreMapScreen> {
  static const _locateZoom = 15.2;
  static const _locationFocusOffset = Offset(0, -160);

  final _mapController = MapController();
  LatLng? _currentLocation;
  String? _locationStatus;
  bool _isLocating = false;
  int _selectedFilter = 0;

  Future<void> _locate() async {
    if (_isLocating) return;
    setState(() {
      _isLocating = true;
      _locationStatus = '正在定位...';
    });

    final result = await ref.read(locationServiceProvider).getCurrentLocation();
    if (!mounted) return;

    final position = result.position;
    if (position != null) {
      final latLng = LatLng(position.latitude, position.longitude);
      _mapController.move(latLng, _locateZoom, offset: _locationFocusOffset);
      setState(() {
        _currentLocation = latLng;
        _locationStatus = null;
        _isLocating = false;
      });
      showSuccessToast(context, '已定位到当前位置');
      return;
    }

    final message = switch (result.failureReason) {
      LocationFailureReason.serviceDisabled => '定位服务未开启，请打开系统定位后重试。',
      LocationFailureReason.permissionDenied => '没有定位权限，请允许简旅访问位置后重试。',
      LocationFailureReason.permissionDeniedForever =>
        '定位权限已被永久拒绝，请到系统设置中开启。',
      _ => '暂时无法获取当前位置，请稍后重试。',
    };
    setState(() {
      _locationStatus = message;
      _isLocating = false;
    });
    showErrorMessageToast(context, message, title: '定位失败');
  }

  @override
  Widget build(BuildContext context) {
    final pois = [
      for (final place in mockExploreRegion.places)
        MockMapPoi(
          id: place.name,
          name: place.name,
          icon: place.icon,
          position: place.position,
          coordinate: place.coordinate,
        ),
    ];
    return Scaffold(
      backgroundColor: JianPalette.canvas,
      body: Stack(
        fit: StackFit.expand,
        children: [
          TripMapCanvas(
            pois: pois,
            controller: _mapController,
            initialCenter: dalianMapCenter,
            currentLocation: _currentLocation,
          ),
          JianGradientShell(
            height: 220,
            child: SafeArea(
              child: Padding(
                padding: const EdgeInsets.fromLTRB(18, 12, 18, 120),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        const ZTripBrandMark(size: 46),
                        const Gap(12),
                        Text(
                          '地图',
                          style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                            color: Colors.white,
                            fontWeight: FontWeight.w900,
                          ),
                        ),
                        const Spacer(),
                        IconButton(
                          onPressed: () => pushAppRoute<void>(
                            context,
                            AppRoutes.messages,
                            fallbackBuilder: (_) => const MessageCenterScreen(),
                          ),
                          icon: const Icon(
                            Icons.notifications_none_rounded,
                            color: Colors.white,
                          ),
                        ),
                      ],
                    ),
                    const Gap(16),
                    JianSearchPill(
                      hint: '搜索目的地 / 景点 / 酒店 / 攻略',
                      onTap: () => pushAppRoute<void>(
                        context,
                        AppRoutes.destinationSearch,
                        fallbackBuilder: (_) => const DestinationSearchScreen(),
                      ),
                    ),
                    const Gap(14),
                    SizedBox(
                      height: 52,
                      child: ListView.separated(
                        scrollDirection: Axis.horizontal,
                        itemCount: mockExploreRegion.filters.length,
                        separatorBuilder: (_, _) => const Gap(12),
                        itemBuilder: (context, index) {
                          final label = mockExploreRegion.filters[index];
                          return JianChip(
                            label: label,
                            selected: index == _selectedFilter,
                            onTap: () => setState(() => _selectedFilter = index),
                          );
                        },
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
          Positioned(
            right: 18,
            top: 300,
            child: Column(
              children: [
                _MapToolButton(
                  icon: Icons.my_location_rounded,
                  label: '定位',
                  keyName: 'explore_locate_button',
                  onTap: _isLocating ? null : _locate,
                ),
                const Gap(12),
                const _MapToolButton(icon: Icons.layers_rounded, label: '图层'),
                const Gap(12),
                const _MapToolButton(icon: Icons.navigation_rounded, label: '路线'),
              ],
            ),
          ),
          if (_locationStatus != null)
            Positioned(
              right: 18,
              top: 250,
              child: JianBadge(
                label: _locationStatus!,
                backgroundColor: Colors.white,
                foregroundColor: JianPalette.ink,
              ),
            ),
          Positioned(
            left: 18,
            right: 18,
            bottom: 176,
            child: JianSectionCard(
              padding: const EdgeInsets.all(16),
              child: Row(
                children: [
                  SizedBox(
                    width: 112,
                    height: 92,
                    child: ClipRRect(
                      borderRadius: BorderRadius.circular(18),
                      child: const TravelPhotoImage(
                        photo: TravelPhotos.westLake,
                        height: 92,
                        borderRadius: 18,
                      ),
                    ),
                  ),
                  const Gap(14),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: const [
                        Row(
                          children: [
                            Expanded(
                              child: Text(
                                '杭州 4 日游',
                                style: TextStyle(
                                  color: JianPalette.ink,
                                  fontSize: 22,
                                  fontWeight: FontWeight.w900,
                                ),
                              ),
                            ),
                            JianBadge(label: '进行中'),
                          ],
                        ),
                        Gap(8),
                        Text(
                          '第 2 天 · 西湖环线游览',
                          style: TextStyle(color: JianPalette.muted),
                        ),
                        Gap(12),
                        _RouteProgressRow(),
                      ],
                    ),
                  ),
                  const Gap(10),
                  const Icon(Icons.chevron_right_rounded, color: JianPalette.muted),
                ],
              ),
            ),
          ),
          Positioned(
            left: 18,
            right: 18,
            bottom: 84,
            child: JianSectionCard(
              padding: const EdgeInsets.fromLTRB(16, 16, 16, 14),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const JianSectionHeader(title: '附近景点', actionLabel: '查看更多'),
                  const Gap(14),
                  SizedBox(
                    height: 248,
                    child: ListView.separated(
                      scrollDirection: Axis.horizontal,
                      itemCount: mockExploreRegion.places.length,
                      separatorBuilder: (_, _) => const Gap(12),
                      itemBuilder: (context, index) {
                        final place = mockExploreRegion.places[index];
                        return SizedBox(
                          width: 168,
                          child: JianImageCard(
                            imageAsset: place.assetPath,
                            title: place.name,
                            subtitle: '距离 ${place.distance}',
                            footer: '★ 4.${8 - index} (${index + 1}.2万)',
                            badge: index == 0 ? '5A' : null,
                            height: 94,
                            onTap: () => pushAppRoute<void>(
                              context,
                              AppRoutes.placeDetail,
                              extra: PlaceDetailRouteExtra(
                                name: place.name,
                                subtitle: place.description,
                              ),
                              fallbackBuilder: (_) => PlaceDetailScreen(
                                name: place.name,
                                subtitle: place.description,
                              ),
                            ),
                          ),
                        );
                      },
                    ),
                  ),
                ],
              ),
            ),
          ),
          Align(
            alignment: Alignment.bottomCenter,
            child: SafeArea(
              top: false,
              child: Padding(
                padding: const EdgeInsets.fromLTRB(18, 0, 18, 100),
                child: JianPrimaryButton(
                  label: '开始导航',
                  icon: Icons.navigation_rounded,
                  onPressed: () {},
                  padding: const EdgeInsets.symmetric(vertical: 18),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _MapToolButton extends StatelessWidget {
  final IconData icon;
  final String label;
  final VoidCallback? onTap;
  final String? keyName;

  const _MapToolButton({
    required this.icon,
    required this.label,
    this.onTap,
    this.keyName,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      key: keyName == null ? null : Key(keyName!),
      onTap: onTap,
      borderRadius: BorderRadius.circular(22),
      child: DecoratedBox(
        decoration: jianCardDecoration(radius: 22),
        child: SizedBox(
          width: 68,
          height: 68,
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Icon(icon, color: JianPalette.sky),
              const Gap(4),
              Text(
                label,
                style: Theme.of(context).textTheme.labelMedium?.copyWith(
                  color: JianPalette.ink,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _RouteProgressRow extends StatelessWidget {
  const _RouteProgressRow();

  @override
  Widget build(BuildContext context) {
    return Row(
      children: const [
        _RouteStop(label: '西湖', active: true),
        Expanded(child: Divider(color: JianPalette.sky, thickness: 3)),
        _RouteStop(label: '断桥残雪', active: true),
        Expanded(child: Divider(color: JianPalette.line, thickness: 3)),
        _RouteStop(label: '雷峰塔'),
        Expanded(child: Divider(color: JianPalette.line, thickness: 3)),
        _RouteStop(label: '河坊街'),
      ],
    );
  }
}

class _RouteStop extends StatelessWidget {
  final String label;
  final bool active;

  const _RouteStop({required this.label, this.active = false});

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Container(
          width: 16,
          height: 16,
          decoration: BoxDecoration(
            shape: BoxShape.circle,
            color: active ? JianPalette.sky : Colors.white,
            border: Border.all(
              color: active ? JianPalette.sky : JianPalette.line,
              width: 2,
            ),
          ),
        ),
        const Gap(6),
        Text(
          label,
          style: Theme.of(context).textTheme.labelSmall?.copyWith(
            color: JianPalette.ink,
          ),
        ),
      ],
    );
  }
}

class _DestinationPreviewCard extends StatelessWidget {
  final String title;
  final String subtitle;
  final String imageAsset;
  final VoidCallback onTap;

  const _DestinationPreviewCard({
    required this.title,
    required this.subtitle,
    required this.imageAsset,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: 160,
      child: GestureDetector(
        onTap: onTap,
        child: Stack(
          children: [
            ClipRRect(
              borderRadius: BorderRadius.circular(24),
              child: Image.asset(
                imageAsset,
                width: 160,
                height: 218,
                fit: BoxFit.cover,
              ),
            ),
            Positioned.fill(
              child: DecoratedBox(
                decoration: BoxDecoration(
                  borderRadius: BorderRadius.circular(24),
                  gradient: LinearGradient(
                    begin: Alignment.topCenter,
                    end: Alignment.bottomCenter,
                    colors: [
                      Colors.transparent,
                      Colors.black.withValues(alpha: 0.56),
                    ],
                  ),
                ),
              ),
            ),
            Positioned(
              left: 14,
              right: 14,
              bottom: 16,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    title,
                    style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                      color: Colors.white,
                      fontWeight: FontWeight.w900,
                    ),
                  ),
                  const Gap(4),
                  Row(
                    children: [
                      const Icon(
                        Icons.location_on_outlined,
                        size: 16,
                        color: Colors.white,
                      ),
                      const Gap(4),
                      Text(
                        subtitle,
                        style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                          color: Colors.white.withValues(alpha: 0.92),
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _TravelDealCard extends StatelessWidget {
  final String title;
  final String route;
  final String date;
  final String price;
  final String imageAsset;

  const _TravelDealCard({
    required this.title,
    required this.route,
    required this.date,
    required this.price,
    required this.imageAsset,
  });

  @override
  Widget build(BuildContext context) {
    return JianImageCard(
      imageAsset: imageAsset,
      title: title,
      subtitle: '$route\n$date',
      footer: price,
      height: 130,
    );
  }
}

class _MetaRow extends StatelessWidget {
  final IconData icon;
  final String label;

  const _MetaRow({required this.icon, required this.label});

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        Icon(icon, size: 18, color: JianPalette.muted),
        const Gap(8),
        Text(
          label,
          style: Theme.of(context).textTheme.titleSmall?.copyWith(
            color: JianPalette.muted,
            fontWeight: FontWeight.w700,
          ),
        ),
      ],
    );
  }
}

class _TripBottomNavigation extends StatelessWidget {
  final int selectedIndex;
  final ValueChanged<int> onTabSelected;

  const _TripBottomNavigation({
    required this.selectedIndex,
    required this.onTabSelected,
  });

  @override
  Widget build(BuildContext context) {
    final items = const [
      ('首页', Icons.home_rounded),
      ('行程', Icons.calendar_today_rounded),
      ('地图', Icons.location_on_outlined),
      ('我的', Icons.person_outline_rounded),
    ];
    return DecoratedBox(
      decoration: jianCardDecoration(radius: 32),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
        child: Row(
          children: [
            for (var i = 0; i < items.length; i++)
              Expanded(
                child: InkWell(
                  onTap: () => onTabSelected(i),
                  borderRadius: BorderRadius.circular(24),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(vertical: 8),
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Icon(
                          items[i].$2,
                          color: selectedIndex == i
                              ? JianPalette.sky
                              : JianPalette.muted,
                        ),
                        const Gap(6),
                        Text(
                          items[i].$1,
                          style: Theme.of(context).textTheme.titleSmall?.copyWith(
                            color: selectedIndex == i
                                ? JianPalette.sky
                                : JianPalette.muted,
                            fontWeight: selectedIndex == i
                                ? FontWeight.w800
                                : FontWeight.w600,
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}
