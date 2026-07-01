import 'package:f_1ztrip/mock/trip_mock_data.dart';
import 'package:f_1ztrip/models/ticket_plan_request.dart';
import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/router/navigation.dart';
import 'package:f_1ztrip/screens/async_plan_screen.dart';
import 'package:f_1ztrip/screens/destination_search_screen.dart';
import 'package:f_1ztrip/screens/user_profile_screen.dart';
import 'package:f_1ztrip/services/location_service.dart';
import 'package:f_1ztrip/widgets/app_toast.dart';
import 'package:f_1ztrip/widgets/mock_map_canvas.dart';
import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:gap/gap.dart';
import 'package:latlong2/latlong.dart';

const _jianIconAsset = 'assets/icon/1ztrip.png';
const _jianBlue = Color(0xff159df2);
const _jianCyan = Color(0xff19c7df);
const _jianTeal = Color(0xff33d7bd);
const _jianInk = Color(0xff073f5f);
const _jianMuted = Color(0xff6d8796);
const _jianSurface = Color(0xfff2fbff);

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
      backgroundColor: _jianSurface,
      body: IndexedStack(
        index: _selectedIndex,
        children: [
          TripHomeScreen(onCreatePlan: _openDestinationSearch),
          const TicketPlanningTab(),
          const ExploreMapScreen(),
        ],
      ),
      floatingActionButton: _selectedIndex == 0
          ? FloatingActionButton(
              key: const Key('trip_create_fab'),
              tooltip: '创建计划',
              onPressed: _openDestinationSearch,
              backgroundColor: _jianBlue,
              foregroundColor: Colors.white,
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(20),
              ),
              child: const Icon(Icons.add_rounded, size: 34),
            )
          : null,
      floatingActionButtonLocation: FloatingActionButtonLocation.endFloat,
      bottomNavigationBar: TripBottomNavigation(
        selectedIndex: _selectedIndex,
        onTabSelected: (index) => setState(() => _selectedIndex = index),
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

  void _openPlan(BuildContext context, MockTravelPlan plan) {
    Navigator.push(
      context,
      MaterialPageRoute(
        builder: (_) => _FeaturePlaceholderScreen(
          title: plan.title,
          body: '这里会展示${plan.destination}的计划详情、地点清单和路线进度。',
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return SafeArea(
      child: LayoutBuilder(
        builder: (context, constraints) {
          final horizontalPadding = constraints.maxWidth >= 640 ? 32.0 : 22.0;
          return ListView(
            key: const Key('trip_home_scroll'),
            padding: EdgeInsets.fromLTRB(
              horizontalPadding,
              24,
              horizontalPadding,
              40,
            ),
            children: [
              _TripHomeHeader(onSearch: () => _openSearch(context)),
              const Gap(24),
              _HomePlanBanner(onCreatePlan: onCreatePlan),
              const Gap(28),
              Row(
                children: [
                  Text(
                    '我的计划',
                    style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                      color: _jianInk,
                      fontWeight: FontWeight.w900,
                    ),
                  ),
                  const Spacer(),
                  TextButton.icon(
                    onPressed: () {},
                    label: const Text('查看全部'),
                    icon: const Icon(Icons.chevron_right_rounded),
                    iconAlignment: IconAlignment.end,
                    style: TextButton.styleFrom(foregroundColor: _jianBlue),
                  ),
                ],
              ),
              const Gap(14),
              SizedBox(
                height: 238,
                child: ListView.separated(
                  scrollDirection: Axis.horizontal,
                  itemCount: mockTravelPlans.length,
                  separatorBuilder: (_, _) => const Gap(16),
                  itemBuilder: (context, index) {
                    final plan = mockTravelPlans[index];
                    return SizedBox(
                      width: constraints.maxWidth >= 640 ? 360 : 284,
                      child: _PlanCard(
                        plan: plan,
                        onTap: () => _openPlan(context, plan),
                      ),
                    );
                  },
                ),
              ),
            ],
          );
        },
      ),
    );
  }
}

class _TripHomeHeader extends StatelessWidget {
  final VoidCallback onSearch;

  const _TripHomeHeader({required this.onSearch});

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        const _JianTripLogo(size: 48),
        const Gap(12),
        Expanded(
          child: Text(
            '简旅',
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: Theme.of(context).textTheme.headlineSmall?.copyWith(
              color: _jianInk,
              fontWeight: FontWeight.w900,
            ),
          ),
        ),
        IconButton(
          key: const Key('trip_home_search_button'),
          tooltip: '搜索',
          onPressed: onSearch,
          icon: const Icon(Icons.search_rounded),
          color: _jianInk,
          iconSize: 34,
        ),
        const Gap(10),
        IconButton.filledTonal(
          tooltip: '个人中心',
          onPressed: () {
            pushAppRoute<void>(
              context,
              AppRoutes.profile,
              fallbackBuilder: (_) => const UserProfileScreen(),
            );
          },
          icon: const Icon(Icons.person_outline_rounded),
          style: IconButton.styleFrom(
            backgroundColor: Colors.white,
            foregroundColor: _jianMuted,
          ),
        ),
      ],
    );
  }
}

class _HomePlanBanner extends StatelessWidget {
  final VoidCallback onCreatePlan;

  const _HomePlanBanner({required this.onCreatePlan});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(28),
        gradient: const LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [_jianTeal, _jianCyan, _jianBlue],
        ),
        boxShadow: [
          BoxShadow(
            color: _jianBlue.withValues(alpha: 0.22),
            blurRadius: 26,
            offset: const Offset(0, 12),
          ),
        ],
      ),
      child: Stack(
        children: [
          Positioned(
            right: -34,
            top: -28,
            child: Icon(
              Icons.explore_rounded,
              size: 148,
              color: Colors.white.withValues(alpha: 0.16),
            ),
          ),
          Padding(
            padding: const EdgeInsets.all(22),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                DecoratedBox(
                  decoration: BoxDecoration(
                    color: Colors.white.withValues(alpha: 0.18),
                    borderRadius: BorderRadius.circular(999),
                  ),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 12,
                      vertical: 7,
                    ),
                    child: Text(
                      'AI 旅行灵感台',
                      style: Theme.of(context).textTheme.labelLarge?.copyWith(
                        color: Colors.white,
                        fontWeight: FontWeight.w900,
                      ),
                    ),
                  ),
                ),
                const Gap(18),
                Text(
                  '把想去的地方，整理成会动的路线',
                  style: Theme.of(context).textTheme.headlineMedium?.copyWith(
                    color: Colors.white,
                    fontWeight: FontWeight.w900,
                    height: 1.12,
                  ),
                ),
                const Gap(10),
                Text(
                  '从一个目的地开始，简旅会帮你拆成地点、区域和可执行计划。',
                  style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                    color: Colors.white.withValues(alpha: 0.88),
                    height: 1.45,
                  ),
                ),
                const Gap(20),
                FilledButton.icon(
                  key: const Key('home_create_plan_button'),
                  onPressed: onCreatePlan,
                  icon: const Icon(Icons.add_location_alt_rounded),
                  label: const Text('创建计划'),
                  style: FilledButton.styleFrom(
                    backgroundColor: Colors.white,
                    foregroundColor: _jianInk,
                    shape: const StadiumBorder(),
                    padding: const EdgeInsets.symmetric(
                      horizontal: 20,
                      vertical: 14,
                    ),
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

class _PlanCard extends StatelessWidget {
  final MockTravelPlan plan;
  final VoidCallback onTap;

  const _PlanCard({required this.plan, required this.onTap});

  @override
  Widget build(BuildContext context) {
    return Semantics(
      button: true,
      label: '打开计划${plan.title}',
      child: Material(
        color: Colors.white,
        borderRadius: BorderRadius.circular(26),
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          key: Key('plan_card_${plan.id}'),
          onTap: onTap,
          child: DecoratedBox(
            decoration: BoxDecoration(
              border: Border.all(color: _jianBlue.withValues(alpha: 0.10)),
              borderRadius: BorderRadius.circular(26),
              boxShadow: [
                BoxShadow(
                  color: _jianBlue.withValues(alpha: 0.08),
                  blurRadius: 22,
                  offset: const Offset(0, 10),
                ),
              ],
            ),
            child: Padding(
              padding: const EdgeInsets.all(12),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      ClipRRect(
                        borderRadius: BorderRadius.circular(18),
                        child: Image.asset(
                          plan.assetPath,
                          width: 72,
                          height: 72,
                          fit: BoxFit.cover,
                          semanticLabel: plan.title,
                        ),
                      ),
                      const Gap(12),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Row(
                              children: [
                                Flexible(
                                  child: Text(
                                    plan.statusLabel,
                                    maxLines: 1,
                                    overflow: TextOverflow.ellipsis,
                                    style: Theme.of(context)
                                        .textTheme
                                        .labelLarge
                                        ?.copyWith(
                                          color: _jianBlue,
                                          fontWeight: FontWeight.w900,
                                        ),
                                  ),
                                ),
                                const Gap(6),
                                const Icon(
                                  Icons.trip_origin_rounded,
                                  color: _jianTeal,
                                  size: 14,
                                ),
                              ],
                            ),
                            const Gap(5),
                            Text(
                              plan.title,
                              maxLines: 2,
                              overflow: TextOverflow.ellipsis,
                              style: Theme.of(context).textTheme.titleLarge
                                  ?.copyWith(
                                    color: _jianInk,
                                    fontWeight: FontWeight.w900,
                                    height: 1.12,
                                  ),
                            ),
                          ],
                        ),
                      ),
                    ],
                  ),
                  const Gap(10),
                  Text(
                    plan.summary,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                      color: _jianMuted,
                      height: 1.35,
                    ),
                  ),
                  const Spacer(),
                  ClipRRect(
                    borderRadius: BorderRadius.circular(999),
                    child: LinearProgressIndicator(
                      value: plan.progress,
                      minHeight: 6,
                      backgroundColor: const Color(0xffe5f5fb),
                      color: _jianBlue,
                    ),
                  ),
                  const Gap(8),
                  Row(
                    children: [
                      _PlanMetaChip(
                        icon: Icons.place_rounded,
                        label: plan.destination,
                      ),
                      const Gap(8),
                      _PlanMetaChip(
                        icon: Icons.calendar_month_rounded,
                        label: plan.dateRange,
                      ),
                    ],
                  ),
                  const Gap(8),
                  Row(
                    children: [
                      Text(
                        '${plan.placeCount} 个地点',
                        style: Theme.of(context).textTheme.labelLarge?.copyWith(
                          color: _jianInk,
                          fontWeight: FontWeight.w800,
                        ),
                      ),
                      const Spacer(),
                      Text(
                        plan.updatedLabel,
                        style: Theme.of(
                          context,
                        ).textTheme.labelMedium?.copyWith(color: _jianMuted),
                      ),
                    ],
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _PlanMetaChip extends StatelessWidget {
  final IconData icon;
  final String label;

  const _PlanMetaChip({required this.icon, required this.label});

  @override
  Widget build(BuildContext context) {
    return Flexible(
      child: DecoratedBox(
        decoration: BoxDecoration(
          color: const Color(0xffeffaff),
          borderRadius: BorderRadius.circular(999),
        ),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 5),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(icon, color: _jianBlue, size: 14),
              const Gap(4),
              Flexible(
                child: Text(
                  label,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.labelMedium?.copyWith(
                    color: _jianInk,
                    fontWeight: FontWeight.w800,
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class TicketPlanningTab extends StatefulWidget {
  const TicketPlanningTab({super.key});

  @override
  State<TicketPlanningTab> createState() => _TicketPlanningTabState();
}

class _TicketPlanningTabState extends State<TicketPlanningTab> {
  final _originController = TextEditingController();
  final _destinationController = TextEditingController();
  final _budgetController = TextEditingController();
  final _latestArrivalController = TextEditingController();
  final _seatController = TextEditingController();
  final _noteController = TextEditingController();
  DateTime? _departureDate;
  String _preference = '综合最优';
  bool _acceptTransfer = true;

  @override
  void dispose() {
    _originController.dispose();
    _destinationController.dispose();
    _budgetController.dispose();
    _latestArrivalController.dispose();
    _seatController.dispose();
    _noteController.dispose();
    super.dispose();
  }

  Future<void> _pickDepartureDate() async {
    final today = DateUtils.dateOnly(DateTime.now());
    final picked = await showDatePicker(
      context: context,
      initialDate: _departureDate ?? today,
      firstDate: today,
      lastDate: DateTime(today.year + 1, today.month, today.day),
      helpText: '选择出发日期',
      cancelText: '取消',
      confirmText: '确定',
    );
    if (picked == null) return;
    setState(() => _departureDate = picked);
  }

  void _swapRoute() {
    setState(() {
      final origin = _originController.text;
      _originController.text = _destinationController.text;
      _destinationController.text = origin;
    });
  }

  Future<void> _pickTicketCity({required bool origin}) async {
    final controller = origin ? _originController : _destinationController;
    final selected = await Navigator.of(context).push<String>(
      MaterialPageRoute(
        builder: (_) => DestinationSearchScreen(
          selectionMode: true,
          title: origin ? '选择出发城市' : '选择到达城市',
          initialQuery: controller.text.trim(),
        ),
      ),
    );
    if (selected == null || selected.trim().isEmpty) return;
    setState(() => controller.text = selected.trim());
  }

  void _submitTicketPlan() {
    final origin = _originController.text.trim();
    final destination = _destinationController.text.trim();
    if (origin.isEmpty) {
      showErrorMessageToast(context, '请先填写出发地。', title: '缺少出发地');
      return;
    }
    if (destination.isEmpty) {
      showErrorMessageToast(context, '请先填写目的地。', title: '缺少目的地');
      return;
    }
    if (origin == destination) {
      showErrorMessageToast(context, '出发地和目的地不能相同。', title: '路线无效');
      return;
    }
    final departureDate = _departureDate;
    if (departureDate == null) {
      showErrorMessageToast(context, '请选择计划出发日期。', title: '缺少日期');
      return;
    }

    final request = _buildTicketRequest(
      origin: origin,
      destination: destination,
      departureDate: departureDate,
    );
    final prompt = buildTicketPlanPrompt(request);
    final title = '$origin 到 $destination 车票规划';
    pushAppRoute<void>(
      context,
      AppRoutes.asyncPlan,
      extra: AsyncPlanRouteExtra(
        initialPrompt: prompt,
        autoSubmit: true,
        initialTitle: title,
        ticketRequest: request,
      ),
      fallbackBuilder: (_) => AsyncPlanScreen(
        initialPrompt: prompt,
        autoSubmit: true,
        initialTitle: title,
        ticketRequest: request,
      ),
    );
  }

  TicketPlanRequest _buildTicketRequest({
    required String origin,
    required String destination,
    required DateTime departureDate,
  }) {
    final machineDate = _formatMachineDate(departureDate);
    return TicketPlanRequest(
      origin: origin,
      destination: destination,
      travelDate: machineDate,
      displayDate: _formatDate(departureDate),
      objective: '返回最佳中转路线的方案集合，综合考虑价格、耗时、换乘次数、换乘风险和可靠性。',
      preference: _preference,
      acceptTransfer: _acceptTransfer,
      budget: _budgetController.text.trim(),
      seat: _seatController.text.trim(),
      latestArrival: _latestArrivalController.text.trim(),
      notes: _noteController.text.trim(),
    );
  }

  String _formatDate(DateTime value) {
    final local = value.toLocal();
    String two(int number) => number.toString().padLeft(2, '0');
    return '${local.year}年${two(local.month)}月${two(local.day)}日';
  }

  String _formatMachineDate(DateTime value) {
    final local = value.toLocal();
    String two(int number) => number.toString().padLeft(2, '0');
    return '${local.year}-${two(local.month)}-${two(local.day)}';
  }

  @override
  Widget build(BuildContext context) {
    final dateLabel = _departureDate == null
        ? '选择出发日期'
        : _formatDate(_departureDate!);
    return SafeArea(
      child: LayoutBuilder(
        builder: (context, constraints) {
          final horizontalPadding = constraints.maxWidth >= 640 ? 32.0 : 22.0;
          return ListView(
            key: const Key('ticket_planning_scroll'),
            padding: EdgeInsets.fromLTRB(
              horizontalPadding,
              24,
              horizontalPadding,
              116,
            ),
            children: [
              const _TicketHero(),
              const Gap(22),
              _TicketFormCard(
                originController: _originController,
                destinationController: _destinationController,
                budgetController: _budgetController,
                latestArrivalController: _latestArrivalController,
                seatController: _seatController,
                noteController: _noteController,
                preference: _preference,
                dateLabel: dateLabel,
                acceptTransfer: _acceptTransfer,
                onPreferenceChanged: (value) =>
                    setState(() => _preference = value),
                onAcceptTransferChanged: (value) =>
                    setState(() => _acceptTransfer = value),
                onPickDate: _pickDepartureDate,
                onSwapRoute: _swapRoute,
                onPickOrigin: () => _pickTicketCity(origin: true),
                onPickDestination: () => _pickTicketCity(origin: false),
                onSubmit: _submitTicketPlan,
              ),
            ],
          );
        },
      ),
    );
  }
}

class _TicketHero extends StatelessWidget {
  const _TicketHero();

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        const _JianTripLogo(size: 46),
        const Gap(12),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                '火车票',
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                  color: _jianInk,
                  fontWeight: FontWeight.w900,
                ),
              ),
              const Gap(4),
              Text(
                '用 Agent 查询直达、中转与拆票方案集合',
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                  color: _jianMuted,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ],
          ),
        ),
        IconButton.filledTonal(
          tooltip: '车票助手',
          onPressed: () {},
          icon: const Icon(Icons.train_rounded),
          style: IconButton.styleFrom(
            backgroundColor: Colors.white,
            foregroundColor: _jianBlue,
          ),
        ),
      ],
    );
  }
}

class _TicketFormCard extends StatelessWidget {
  final TextEditingController originController;
  final TextEditingController destinationController;
  final TextEditingController budgetController;
  final TextEditingController latestArrivalController;
  final TextEditingController seatController;
  final TextEditingController noteController;
  final String preference;
  final String dateLabel;
  final bool acceptTransfer;
  final ValueChanged<String> onPreferenceChanged;
  final ValueChanged<bool> onAcceptTransferChanged;
  final VoidCallback onPickDate;
  final VoidCallback onSwapRoute;
  final VoidCallback onPickOrigin;
  final VoidCallback onPickDestination;
  final VoidCallback onSubmit;

  const _TicketFormCard({
    required this.originController,
    required this.destinationController,
    required this.budgetController,
    required this.latestArrivalController,
    required this.seatController,
    required this.noteController,
    required this.preference,
    required this.dateLabel,
    required this.acceptTransfer,
    required this.onPreferenceChanged,
    required this.onAcceptTransferChanged,
    required this.onPickDate,
    required this.onSwapRoute,
    required this.onPickOrigin,
    required this.onPickDestination,
    required this.onSubmit,
  });

  @override
  Widget build(BuildContext context) {
    final isWide = MediaQuery.sizeOf(context).width >= 720;
    final originField = _StationSearchField(
      key: const Key('ticket_origin_input'),
      controller: originController,
      label: '出发地',
      hintText: '上海 / 上海虹桥',
      icon: Icons.trip_origin_rounded,
      onTap: onPickOrigin,
    );
    final destinationField = _StationSearchField(
      key: const Key('ticket_destination_input'),
      controller: destinationController,
      label: '到达地',
      hintText: '杭州 / 杭州东',
      icon: Icons.flag_rounded,
      onTap: onPickDestination,
    );
    final dateButton = _DateSearchButton(
      dateLabel: dateLabel,
      onPickDate: onPickDate,
    );
    final submitButton = FilledButton.icon(
      key: const Key('ticket_submit_button'),
      onPressed: onSubmit,
      icon: const Icon(Icons.auto_awesome_rounded),
      label: const Text('智能查询'),
      style: FilledButton.styleFrom(
        backgroundColor: const Color(0xffff8a1f),
        foregroundColor: Colors.white,
        minimumSize: const Size.fromHeight(64),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
        textStyle: Theme.of(
          context,
        ).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.w900),
      ),
    );
    final swapButton = Center(
      child: IconButton.filledTonal(
        key: const Key('ticket_swap_route_button'),
        tooltip: '交换出发地和到达地',
        onPressed: onSwapRoute,
        icon: Icon(isWide ? Icons.swap_horiz_rounded : Icons.swap_vert_rounded),
        style: IconButton.styleFrom(
          backgroundColor: const Color(0xffedf9ff),
          foregroundColor: _jianBlue,
          fixedSize: const Size(44, 44),
        ),
      ),
    );
    return Material(
      color: Colors.white,
      borderRadius: BorderRadius.circular(22),
      clipBehavior: Clip.antiAlias,
      elevation: 0,
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                _ModePill(
                  selected: true,
                  icon: Icons.train_rounded,
                  label: '高铁动车',
                  onTap: () => onPreferenceChanged('综合最优'),
                ),
                const Gap(10),
                _ModePill(
                  selected: preference == '最便宜',
                  icon: Icons.school_rounded,
                  label: '学生票',
                  onTap: () => onPreferenceChanged('最便宜'),
                ),
                const Spacer(),
                Text(
                  '智能查票',
                  style: Theme.of(context).textTheme.labelLarge?.copyWith(
                    color: _jianMuted,
                    fontWeight: FontWeight.w900,
                  ),
                ),
              ],
            ),
            const Gap(16),
            if (isWide)
              Row(
                crossAxisAlignment: CrossAxisAlignment.center,
                children: [
                  Flexible(flex: 5, child: originField),
                  Padding(
                    padding: const EdgeInsets.symmetric(horizontal: 10),
                    child: swapButton,
                  ),
                  Flexible(flex: 5, child: destinationField),
                  const Gap(12),
                  Flexible(flex: 4, child: dateButton),
                  const Gap(12),
                  Flexible(flex: 3, child: submitButton),
                ],
              )
            else
              Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  originField,
                  Padding(
                    padding: const EdgeInsets.symmetric(vertical: 8),
                    child: swapButton,
                  ),
                  destinationField,
                  const Gap(12),
                  dateButton,
                  const Gap(12),
                  submitButton,
                ],
              ),
            const Gap(14),
            Wrap(
              spacing: 10,
              runSpacing: 10,
              children: [
                for (final item in const ['综合最优', '最快', '最便宜', '少换乘'])
                  ChoiceChip(
                    key: Key('ticket_preference_$item'),
                    label: Text(item),
                    selected: preference == item,
                    onSelected: (_) => onPreferenceChanged(item),
                    selectedColor: const Color(0xffdcf8ff),
                    backgroundColor: const Color(0xfff4fbfe),
                    side: BorderSide(color: _jianBlue.withValues(alpha: 0.12)),
                    labelStyle: Theme.of(context).textTheme.labelLarge
                        ?.copyWith(
                          color: preference == item ? _jianBlue : _jianMuted,
                          fontWeight: FontWeight.w900,
                        ),
                  ),
              ],
            ),
            const Gap(10),
            _InlineSwitch(
              key: const Key('ticket_transfer_switch'),
              value: acceptTransfer,
              onChanged: onAcceptTransferChanged,
              label: acceptTransfer ? '接受合理中转或拆票' : '优先直达',
            ),
            const Gap(18),
            Theme(
              data: Theme.of(
                context,
              ).copyWith(dividerColor: Colors.transparent),
              child: ExpansionTile(
                tilePadding: EdgeInsets.zero,
                childrenPadding: EdgeInsets.zero,
                title: Text(
                  '高级条件',
                  style: Theme.of(context).textTheme.titleMedium?.copyWith(
                    color: _jianInk,
                    fontWeight: FontWeight.w900,
                  ),
                ),
                subtitle: const Text('预算、座席、到达时间和补充要求'),
                iconColor: _jianBlue,
                collapsedIconColor: _jianMuted,
                children: [
                  const Gap(8),
                  _TicketTextField(
                    controller: budgetController,
                    label: '预算上限（可选）',
                    hintText: '例如 500',
                    icon: Icons.savings_rounded,
                    keyboardType: TextInputType.number,
                  ),
                  const Gap(12),
                  _TicketTextField(
                    controller: seatController,
                    label: '座席偏好（可选）',
                    hintText: '例如 二等座 / 一等座 / 卧铺',
                    icon: Icons.event_seat_rounded,
                  ),
                  const Gap(12),
                  _TicketTextField(
                    controller: latestArrivalController,
                    label: '最晚到达（可选）',
                    hintText: '例如 18:00 前到达',
                    icon: Icons.schedule_rounded,
                  ),
                  const Gap(12),
                  _TicketTextField(
                    controller: noteController,
                    label: '补充要求（可选）',
                    hintText: '例如 带老人，换乘要宽松一些',
                    icon: Icons.edit_note_rounded,
                    maxLines: 3,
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

class _ModePill extends StatelessWidget {
  final bool selected;
  final IconData icon;
  final String label;
  final VoidCallback onTap;

  const _ModePill({
    required this.selected,
    required this.icon,
    required this.label,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      borderRadius: BorderRadius.circular(999),
      onTap: onTap,
      child: DecoratedBox(
        decoration: BoxDecoration(
          color: selected ? const Color(0xfffff1df) : const Color(0xfff4fbfe),
          borderRadius: BorderRadius.circular(999),
          border: Border.all(
            color: selected
                ? const Color(0xffff8a1f).withValues(alpha: 0.36)
                : _jianBlue.withValues(alpha: 0.12),
          ),
        ),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(
                icon,
                size: 16,
                color: selected ? const Color(0xffff8a1f) : _jianMuted,
              ),
              const Gap(6),
              Text(
                label,
                style: Theme.of(context).textTheme.labelLarge?.copyWith(
                  color: selected ? const Color(0xffa84e00) : _jianMuted,
                  fontWeight: FontWeight.w900,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _StationSearchField extends StatelessWidget {
  final TextEditingController controller;
  final String label;
  final String hintText;
  final IconData icon;
  final VoidCallback onTap;

  const _StationSearchField({
    super.key,
    required this.controller,
    required this.label,
    required this.hintText,
    required this.icon,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final value = controller.text.trim();
    return Material(
      color: const Color(0xfff6fcff),
      borderRadius: BorderRadius.circular(16),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onTap,
        child: DecoratedBox(
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(16),
            border: Border.all(color: _jianBlue.withValues(alpha: 0.12)),
          ),
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
            child: Row(
              children: [
                Icon(icon, color: _jianBlue, size: 22),
                const Gap(10),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Text(
                        label,
                        style: Theme.of(context).textTheme.labelMedium
                            ?.copyWith(
                              color: _jianMuted,
                              fontWeight: FontWeight.w800,
                            ),
                      ),
                      const Gap(4),
                      Text(
                        value.isEmpty ? hintText : value,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: Theme.of(context).textTheme.titleLarge?.copyWith(
                          color: value.isEmpty ? _jianMuted : _jianInk,
                          fontWeight: FontWeight.w900,
                        ),
                      ),
                    ],
                  ),
                ),
                const Gap(8),
                const Icon(
                  Icons.chevron_right_rounded,
                  color: _jianMuted,
                  size: 22,
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _DateSearchButton extends StatelessWidget {
  final String dateLabel;
  final VoidCallback onPickDate;

  const _DateSearchButton({required this.dateLabel, required this.onPickDate});

  @override
  Widget build(BuildContext context) {
    return OutlinedButton.icon(
      key: const Key('ticket_date_button'),
      onPressed: onPickDate,
      icon: const Icon(Icons.calendar_month_rounded),
      label: Align(alignment: Alignment.centerLeft, child: Text(dateLabel)),
      style: OutlinedButton.styleFrom(
        foregroundColor: _jianInk,
        backgroundColor: const Color(0xfff6fcff),
        side: BorderSide(color: _jianBlue.withValues(alpha: 0.14)),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
        minimumSize: const Size.fromHeight(64),
        alignment: Alignment.centerLeft,
        textStyle: Theme.of(
          context,
        ).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.w900),
      ),
    );
  }
}

class _InlineSwitch extends StatelessWidget {
  final bool value;
  final ValueChanged<bool> onChanged;
  final String label;

  const _InlineSwitch({
    super.key,
    required this.value,
    required this.onChanged,
    required this.label,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      borderRadius: BorderRadius.circular(16),
      onTap: () => onChanged(!value),
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 2),
        child: Row(
          children: [
            Switch.adaptive(
              value: value,
              onChanged: onChanged,
              activeThumbColor: _jianBlue,
              activeTrackColor: _jianBlue.withValues(alpha: 0.22),
            ),
            const Gap(8),
            Expanded(
              child: Text(
                label,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.titleMedium?.copyWith(
                  color: _jianInk,
                  fontWeight: FontWeight.w800,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _TicketTextField extends StatelessWidget {
  final TextEditingController controller;
  final String label;
  final String hintText;
  final IconData icon;
  final TextInputType? keyboardType;
  final int maxLines;

  const _TicketTextField({
    required this.controller,
    required this.label,
    required this.hintText,
    required this.icon,
    this.keyboardType,
    this.maxLines = 1,
  });

  @override
  Widget build(BuildContext context) {
    return TextField(
      controller: controller,
      keyboardType: keyboardType,
      maxLines: maxLines,
      textInputAction: maxLines == 1
          ? TextInputAction.next
          : TextInputAction.newline,
      decoration: InputDecoration(
        labelText: label,
        hintText: hintText,
        prefixIcon: Icon(icon),
        filled: true,
        fillColor: const Color(0xfff6fcff),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(18),
          borderSide: BorderSide(color: _jianBlue.withValues(alpha: 0.12)),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(18),
          borderSide: BorderSide(color: _jianBlue.withValues(alpha: 0.12)),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(18),
          borderSide: const BorderSide(color: _jianBlue, width: 1.4),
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

    final message = _locationFailureMessage(result.failureReason);
    setState(() {
      _locationStatus = message;
      _isLocating = false;
    });
    showErrorMessageToast(context, message, title: '定位失败');
  }

  String _locationFailureMessage(LocationFailureReason? reason) {
    return switch (reason) {
      LocationFailureReason.serviceDisabled => '定位服务未开启，请打开系统定位后重试。',
      LocationFailureReason.permissionDenied => '没有定位权限，请允许简旅访问位置后重试。',
      LocationFailureReason.permissionDeniedForever => '定位权限已被永久拒绝，请到系统设置中开启。',
      _ => '暂时无法获取当前位置，请稍后重试。',
    };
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
    return Stack(
      fit: StackFit.expand,
      children: [
        TripMapCanvas(
          pois: pois,
          controller: _mapController,
          initialCenter: dalianMapCenter,
          currentLocation: _currentLocation,
        ),
        SafeArea(
          child: Padding(
            padding: const EdgeInsets.fromLTRB(22, 28, 22, 0),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Row(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              Text(
                                mockExploreRegion.cityName,
                                style: Theme.of(context).textTheme.headlineSmall
                                    ?.copyWith(
                                      color: _jianInk,
                                      fontWeight: FontWeight.w900,
                                    ),
                              ),
                              const Gap(4),
                              const Icon(Icons.keyboard_arrow_down_rounded),
                            ],
                          ),
                          Text(
                            mockExploreRegion.weather,
                            style: Theme.of(context).textTheme.titleSmall
                                ?.copyWith(
                                  color: _jianMuted,
                                  fontWeight: FontWeight.w700,
                                ),
                          ),
                        ],
                      ),
                    ),
                    IconButton(
                      tooltip: '搜索',
                      onPressed: () {
                        pushAppRoute<void>(
                          context,
                          AppRoutes.destinationSearch,
                          fallbackBuilder: (_) =>
                              const DestinationSearchScreen(),
                        );
                      },
                      icon: const Icon(Icons.search_rounded),
                      color: _jianInk,
                      iconSize: 34,
                    ),
                    const Gap(8),
                    IconButton.filledTonal(
                      tooltip: '个人中心',
                      onPressed: () {
                        pushAppRoute<void>(
                          context,
                          AppRoutes.profile,
                          fallbackBuilder: (_) => const UserProfileScreen(),
                        );
                      },
                      icon: const Icon(Icons.person_outline_rounded),
                      style: IconButton.styleFrom(
                        backgroundColor: Colors.white.withValues(alpha: 0.82),
                        foregroundColor: _jianMuted,
                      ),
                    ),
                  ],
                ),
                const Gap(18),
                SizedBox(
                  height: 48,
                  child: ListView.separated(
                    scrollDirection: Axis.horizontal,
                    itemCount: mockExploreRegion.filters.length,
                    separatorBuilder: (_, _) => const Gap(10),
                    itemBuilder: (context, index) {
                      final filter = mockExploreRegion.filters[index];
                      return _ExploreFilterChip(
                        label: filter,
                        icon: _filterIcon(filter),
                        selected: index == 0,
                      );
                    },
                  ),
                ),
              ],
            ),
          ),
        ),
        Positioned(
          right: 22,
          bottom: 328,
          child: IconButton.filled(
            key: const Key('explore_locate_button'),
            tooltip: '定位',
            onPressed: _isLocating ? null : _locate,
            icon: _isLocating
                ? const SizedBox.square(
                    dimension: 18,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.my_location_rounded),
            style: IconButton.styleFrom(
              backgroundColor: Colors.white,
              foregroundColor: _jianBlue,
            ),
          ),
        ),
        if (_locationStatus != null)
          Positioned(
            right: 22,
            bottom: 384,
            child: _LocationStatusChip(label: _locationStatus!),
          ),
        Align(
          alignment: Alignment.bottomCenter,
          child: _ExploreRegionSheet(region: mockExploreRegion),
        ),
      ],
    );
  }
}

class _LocationStatusChip extends StatelessWidget {
  final String label;

  const _LocationStatusChip({required this.label});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: Colors.white.withValues(alpha: 0.94),
        borderRadius: BorderRadius.circular(999),
        boxShadow: [
          BoxShadow(
            color: _jianInk.withValues(alpha: 0.10),
            blurRadius: 14,
            offset: const Offset(0, 6),
          ),
        ],
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(Icons.my_location_rounded, color: _jianBlue, size: 17),
            const Gap(6),
            ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 220),
              child: Text(
                label,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.labelLarge?.copyWith(
                  color: _jianInk,
                  fontWeight: FontWeight.w800,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _ExploreFilterChip extends StatelessWidget {
  final String label;
  final IconData icon;
  final bool selected;

  const _ExploreFilterChip({
    required this.label,
    required this.icon,
    required this.selected,
  });

  @override
  Widget build(BuildContext context) {
    return FilterChip(
      key: Key('explore_filter_$label'),
      selected: selected,
      showCheckmark: false,
      avatar: Icon(icon, size: 19),
      label: Text(label),
      onSelected: (_) {},
      backgroundColor: Colors.white.withValues(alpha: 0.92),
      selectedColor: const Color(0xffe3fbff),
      side: BorderSide(color: _jianBlue.withValues(alpha: 0.10)),
      shape: const StadiumBorder(),
      labelStyle: Theme.of(context).textTheme.titleSmall?.copyWith(
        color: _jianInk,
        fontWeight: FontWeight.w800,
      ),
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
    );
  }
}

class _ExploreRegionSheet extends StatelessWidget {
  final MockExploreRegion region;

  const _ExploreRegionSheet({required this.region});

  @override
  Widget build(BuildContext context) {
    final firstPlace = region.places.first;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: const BorderRadius.vertical(top: Radius.circular(28)),
        boxShadow: [
          BoxShadow(
            color: _jianBlue.withValues(alpha: 0.13),
            blurRadius: 24,
            offset: const Offset(0, -8),
          ),
        ],
      ),
      child: SafeArea(
        top: false,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(22, 10, 22, 18),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Center(
                child: Container(
                  width: 44,
                  height: 4,
                  decoration: BoxDecoration(
                    color: Colors.black12,
                    borderRadius: BorderRadius.circular(999),
                  ),
                ),
              ),
              const Gap(26),
              Text(
                region.districtName,
                style: Theme.of(context).textTheme.headlineMedium?.copyWith(
                  color: _jianInk,
                  fontWeight: FontWeight.w900,
                ),
              ),
              const Gap(18),
              Text(
                region.summary,
                style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                  color: _jianInk.withValues(alpha: 0.86),
                  height: 1.45,
                ),
              ),
              const Gap(18),
              const Divider(height: 1),
              const Gap(16),
              Row(
                children: [
                  ClipRRect(
                    borderRadius: BorderRadius.circular(12),
                    child: Image.asset(
                      firstPlace.assetPath,
                      width: 88,
                      height: 88,
                      fit: BoxFit.cover,
                      semanticLabel: firstPlace.name,
                    ),
                  ),
                  const Gap(14),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Row(
                          children: [
                            Expanded(
                              child: Text(
                                firstPlace.name,
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                                style: Theme.of(context).textTheme.titleLarge
                                    ?.copyWith(
                                      color: _jianInk,
                                      fontWeight: FontWeight.w900,
                                    ),
                              ),
                            ),
                            IconButton(
                              key: const Key('add_explore_place_button'),
                              tooltip: '添加地点',
                              onPressed: () {},
                              icon: const Icon(Icons.add_rounded),
                              color: _jianBlue,
                            ),
                          ],
                        ),
                        Wrap(
                          spacing: 8,
                          runSpacing: 8,
                          children: [
                            _SmallMetric(label: firstPlace.planCount),
                            _SmallMetric(label: firstPlace.distance),
                          ],
                        ),
                        const Gap(8),
                        Text(
                          firstPlace.description,
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                          style: Theme.of(context).textTheme.bodyMedium
                              ?.copyWith(color: _jianMuted, height: 1.35),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _SmallMetric extends StatelessWidget {
  final String label;

  const _SmallMetric({required this.label});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: const Color(0xfff1f1f1),
        borderRadius: BorderRadius.circular(8),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
        child: Text(
          label,
          style: Theme.of(context).textTheme.labelLarge?.copyWith(
            color: _jianMuted,
            fontWeight: FontWeight.w700,
          ),
        ),
      ),
    );
  }
}

class TripBottomNavigation extends StatelessWidget {
  final int selectedIndex;
  final ValueChanged<int> onTabSelected;

  const TripBottomNavigation({
    super.key,
    required this.selectedIndex,
    required this.onTabSelected,
  });

  @override
  Widget build(BuildContext context) {
    return ColoredBox(
      color: Colors.white,
      child: SafeArea(
        top: false,
        child: SizedBox(
          height: 86,
          child: Row(
            children: [
              Expanded(
                child: _BottomNavItem(
                  label: '行程',
                  icon: Icons.work_rounded,
                  selected: selectedIndex == 0,
                  onTap: () => onTabSelected(0),
                ),
              ),
              Expanded(
                child: _BottomNavItem(
                  label: '车票',
                  icon: Icons.confirmation_number_rounded,
                  selected: selectedIndex == 1,
                  onTap: () => onTabSelected(1),
                ),
              ),
              Expanded(
                child: _BottomNavItem(
                  label: '探索',
                  icon: Icons.explore_rounded,
                  selected: selectedIndex == 2,
                  onTap: () => onTabSelected(2),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _BottomNavItem extends StatelessWidget {
  final String label;
  final IconData icon;
  final bool selected;
  final VoidCallback onTap;

  const _BottomNavItem({
    required this.label,
    required this.icon,
    required this.selected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final color = selected ? _jianBlue : _jianMuted.withValues(alpha: 0.55);
    return InkWell(
      onTap: onTap,
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Icon(icon, color: color, size: 31),
          const Gap(4),
          Text(
            label,
            style: Theme.of(context).textTheme.titleSmall?.copyWith(
              color: color,
              fontWeight: FontWeight.w900,
            ),
          ),
        ],
      ),
    );
  }
}

class _JianTripLogo extends StatelessWidget {
  final double size;

  const _JianTripLogo({required this.size});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(14),
        boxShadow: [
          BoxShadow(
            color: _jianBlue.withValues(alpha: 0.20),
            blurRadius: 14,
            offset: const Offset(0, 6),
          ),
        ],
      ),
      child: ClipRRect(
        borderRadius: BorderRadius.circular(14),
        child: Image.asset(
          _jianIconAsset,
          width: size,
          height: size,
          fit: BoxFit.cover,
          semanticLabel: '简旅图标',
          errorBuilder: (context, error, stackTrace) {
            return Container(
              width: size,
              height: size,
              color: _jianBlue,
              alignment: Alignment.center,
              child: const Icon(Icons.route_rounded, color: Colors.white),
            );
          },
        ),
      ),
    );
  }
}

class _FeaturePlaceholderScreen extends StatelessWidget {
  final String title;
  final String body;

  const _FeaturePlaceholderScreen({required this.title, required this.body});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text(title)),
      body: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 560),
          child: Padding(
            padding: const EdgeInsets.all(24),
            child: Card(
              child: Padding(
                padding: const EdgeInsets.all(20),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    const Icon(Icons.construction_rounded, size: 48),
                    const Gap(14),
                    Text(
                      title,
                      textAlign: TextAlign.center,
                      style: Theme.of(context).textTheme.headlineSmall
                          ?.copyWith(fontWeight: FontWeight.w900),
                    ),
                    const Gap(8),
                    Text(
                      body,
                      textAlign: TextAlign.center,
                      style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                        color: Theme.of(context).colorScheme.onSurfaceVariant,
                        height: 1.45,
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

IconData _filterIcon(String label) {
  return switch (label) {
    '景点' => Icons.park_rounded,
    '美食' => Icons.restaurant_rounded,
    '饮品' => Icons.local_cafe_rounded,
    '购物' => Icons.shopping_bag_rounded,
    '住宿' => Icons.hotel_rounded,
    _ => Icons.place_rounded,
  };
}
