import 'dart:async';

import 'package:f_1ztrip/models/map_search.dart';
import 'package:f_1ztrip/router/app_router.dart';
import 'package:f_1ztrip/router/navigation.dart';
import 'package:f_1ztrip/screens/async_plan_screen.dart';
import 'package:f_1ztrip/providers/map_search_provider.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:gap/gap.dart';
import 'package:go_router/go_router.dart';

const _jianIconAsset = 'assets/icon/1ztrip.png';
const _jianBlue = Color(0xff159df2);
const _jianInk = Color(0xff073f5f);
const _jianMuted = Color(0xff6d8796);
const _jianSurface = Color(0xfff2fbff);
const _jianLine = Color(0xffd7f0f7);

class DestinationSearchScreen extends ConsumerStatefulWidget {
  final bool selectionMode;
  final String? title;
  final String? hintText;
  final String? initialQuery;
  final CitySearchResult? selectedCity;

  const DestinationSearchScreen({
    super.key,
    this.selectionMode = false,
    this.title,
    this.hintText,
    this.initialQuery,
    this.selectedCity,
  });

  @override
  ConsumerState<DestinationSearchScreen> createState() =>
      _DestinationSearchScreenState();
}

class _DestinationSearchScreenState
    extends ConsumerState<DestinationSearchScreen> {
  final _controller = TextEditingController();
  Timer? _debounce;

  @override
  void initState() {
    super.initState();
    _controller.text = widget.initialQuery ?? '';
    _controller.addListener(_onQueryChanged);
    if (_controller.text.trim().isNotEmpty) {
      WidgetsBinding.instance.addPostFrameCallback((_) => _runSearch());
    }
  }

  @override
  void dispose() {
    _debounce?.cancel();
    _controller.removeListener(_onQueryChanged);
    _controller.dispose();
    super.dispose();
  }

  void _onQueryChanged() {
    setState(() {});
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 320), _runSearch);
  }

  Future<void> _runSearch() async {
    final query = _controller.text.trim();
    if (query.isEmpty) {
      return;
    }

    await ref.read(citySearchProvider.notifier).search(query);
    final cities = ref.read(citySearchProvider).data;
    final city =
        widget.selectedCity ?? (cities.isNotEmpty ? cities.first : null);
    await ref.read(poiSearchProvider.notifier).search(query, city: city);
  }

  void _openDraft({required String name, required String subtitle}) {
    final prompt =
        '请帮我规划$name旅行，目的地是$subtitle。请先整理适合游玩的区域、地点和可执行路线。请用清晰小节输出，便于前端渲染成卡片和时间线。';
    pushAppRoute<void>(
      context,
      AppRoutes.asyncPlan,
      extra: AsyncPlanRouteExtra(initialPrompt: prompt),
      fallbackBuilder: (_) => AsyncPlanScreen(initialPrompt: prompt),
    );
  }

  void _selectCity(CitySearchResult city) {
    if (widget.selectionMode) {
      Navigator.of(context).pop(DestinationSearchSelection.city(city));
      return;
    }
    _openDraft(name: city.name, subtitle: city.subtitle);
  }

  void _selectPoi(PoiSearchResult poi) {
    if (widget.selectionMode) {
      Navigator.of(context).pop(DestinationSearchSelection.poi(poi));
      return;
    }
    _openDraft(name: poi.name, subtitle: poi.subtitle);
  }

  @override
  Widget build(BuildContext context) {
    final query = _controller.text.trim();
    final cityState = ref.watch(citySearchProvider);
    final poiState = ref.watch(poiSearchProvider);
    final cities = cityState.data;
    final pois = poiState.data;
    final isLoading =
        cityState.status == MapQueryStatus.loading ||
        poiState.status == MapQueryStatus.loading;
    final shouldShowResults = query.isNotEmpty;

    return Scaffold(
      backgroundColor: _jianSurface,
      body: SafeArea(
        child: ListView(
          keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
          padding: const EdgeInsets.fromLTRB(22, 18, 22, 28),
          children: [
            Row(
              children: [
                IconButton(
                  tooltip: '返回',
                  onPressed: () => context.pop(),
                  icon: const Icon(Icons.arrow_back_ios_new_rounded),
                  color: _jianInk,
                ),
                if (!widget.selectionMode) ...[
                  const Spacer(),
                  FilledButton(
                    key: const Key('create_empty_plan_button'),
                    style: FilledButton.styleFrom(
                      backgroundColor: _jianBlue,
                      foregroundColor: Colors.white,
                      shape: const StadiumBorder(),
                      padding: const EdgeInsets.symmetric(
                        horizontal: 18,
                        vertical: 12,
                      ),
                    ),
                    onPressed: () => _openDraft(
                      name: '新的旅行计划',
                      subtitle: '先从你感兴趣的目的地开始整理路线和地点',
                    ),
                    child: const Text('创建空计划'),
                  ),
                ],
              ],
            ),
            Gap(widget.selectionMode ? 56 : 112),
            Align(
              alignment: Alignment.centerLeft,
              child: ClipRRect(
                borderRadius: BorderRadius.circular(18),
                child: Image.asset(
                  _jianIconAsset,
                  width: 54,
                  height: 54,
                  fit: BoxFit.cover,
                  semanticLabel: '简旅图标',
                ),
              ),
            ),
            const Gap(18),
            Text(
              widget.title ?? (widget.selectionMode ? '搜索城市' : '你想去哪里？'),
              style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                color: _jianInk,
                fontWeight: FontWeight.w900,
              ),
            ),
            const Gap(28),
            _DestinationInput(
              controller: _controller,
              hintText:
                  widget.hintText ??
                  (widget.selectionMode
                      ? '输入城市名，例如 北京 / 上海'
                      : '输入目的地 / 景点 / 酒店'),
            ),
            if (widget.selectedCity != null) ...[
              const Gap(18),
              _SelectedCityChip(city: widget.selectedCity!),
            ],
            if (shouldShowResults) ...[
              const Gap(26),
              if (isLoading && cities.isEmpty && pois.isEmpty)
                const Center(child: CircularProgressIndicator())
              else ...[
                _ResultHeader(
                  query: query,
                  cityCount: cities.length,
                  poiCount: pois.length,
                  partial: cityState.partial || poiState.partial,
                ),
                if (cities.isNotEmpty) ...[
                  const Gap(14),
                  Text(
                    '城市结果',
                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                      color: _jianInk,
                      fontWeight: FontWeight.w900,
                    ),
                  ),
                  const Gap(8),
                  for (final city in cities)
                    _CityResultTile(
                      city: city,
                      onSelected: () => _selectCity(city),
                    ),
                ],
                if (pois.isNotEmpty) ...[
                  const Gap(18),
                  Text(
                    widget.selectionMode ? '相关地点' : '地点结果',
                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                      color: _jianInk,
                      fontWeight: FontWeight.w900,
                    ),
                  ),
                  const Gap(8),
                  for (final poi in pois)
                    _PoiResultTile(
                      poi: poi,
                      selectionMode: widget.selectionMode,
                      onSelected: () => _selectPoi(poi),
                    ),
                ],
                if (cities.isEmpty && pois.isEmpty)
                  _NoDestinationResult(
                    query: query,
                    message: poiState.message.isNotEmpty
                        ? poiState.message
                        : cityState.message,
                  ),
              ],
            ],
          ],
        ),
      ),
    );
  }
}

class _DestinationInput extends StatelessWidget {
  final TextEditingController controller;
  final String hintText;

  const _DestinationInput({required this.controller, required this.hintText});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: _jianLine, width: 4),
        boxShadow: [
          BoxShadow(
            color: _jianBlue.withValues(alpha: 0.08),
            blurRadius: 18,
            offset: const Offset(0, 8),
          ),
        ],
      ),
      child: TextField(
        key: const Key('destination_search_input'),
        controller: controller,
        textInputAction: TextInputAction.search,
        style: Theme.of(context).textTheme.titleLarge?.copyWith(
          color: _jianInk,
          fontWeight: FontWeight.w800,
        ),
        decoration: InputDecoration(
          hintText: hintText,
          hintStyle: Theme.of(context).textTheme.titleMedium?.copyWith(
            color: _jianMuted.withValues(alpha: 0.55),
            fontWeight: FontWeight.w800,
          ),
          prefixIcon: const Icon(Icons.auto_awesome_rounded, color: _jianBlue),
          suffixIcon: controller.text.isEmpty
              ? null
              : IconButton(
                  key: const Key('clear_destination_query'),
                  tooltip: '清空',
                  onPressed: controller.clear,
                  icon: const Icon(Icons.cancel_rounded),
                ),
          filled: false,
          border: InputBorder.none,
          enabledBorder: InputBorder.none,
          focusedBorder: InputBorder.none,
          contentPadding: const EdgeInsets.symmetric(
            horizontal: 18,
            vertical: 18,
          ),
        ),
      ),
    );
  }
}

class _ResultHeader extends StatelessWidget {
  final String query;
  final int cityCount;
  final int poiCount;
  final bool partial;

  const _ResultHeader({
    required this.query,
    required this.cityCount,
    required this.poiCount,
    required this.partial,
  });

  @override
  Widget build(BuildContext context) {
    final pieces = <String>[
      if (cityCount > 0) '$cityCount 个城市',
      if (poiCount > 0) '$poiCount 个地点',
    ];
    final summary = pieces.isEmpty ? '没有找到结果' : pieces.join('，');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          query.isEmpty ? '开始搜索吧' : '“$query” 的搜索结果',
          style: Theme.of(context).textTheme.titleLarge?.copyWith(
            color: _jianInk,
            fontWeight: FontWeight.w900,
          ),
        ),
        const Gap(6),
        Text(
          partial ? '$summary，部分结果已展示。' : summary,
          style: Theme.of(
            context,
          ).textTheme.bodyMedium?.copyWith(color: _jianMuted),
        ),
      ],
    );
  }
}

class _SelectedCityChip extends StatelessWidget {
  final CitySearchResult city;

  const _SelectedCityChip({required this.city});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: _jianLine),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(Icons.location_city_rounded, color: _jianBlue, size: 18),
            const Gap(8),
            Flexible(
              child: Text(
                '当前城市：${city.name}',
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

class _CityResultTile extends StatelessWidget {
  final CitySearchResult city;
  final VoidCallback onSelected;

  const _CityResultTile({required this.city, required this.onSelected});

  @override
  Widget build(BuildContext context) {
    return ListTile(
      contentPadding: EdgeInsets.zero,
      title: Text(
        city.name,
        style: Theme.of(context).textTheme.headlineSmall?.copyWith(
          color: _jianInk,
          fontWeight: FontWeight.w800,
        ),
      ),
      subtitle: Padding(
        padding: const EdgeInsets.only(top: 4),
        child: Text(
          city.subtitle,
          style: Theme.of(context).textTheme.bodyLarge?.copyWith(
            color: _jianMuted,
            fontWeight: FontWeight.w600,
          ),
        ),
      ),
      trailing: IconButton(
        key: Key('add_destination_${city.name}'),
        tooltip: '选择${city.name}',
        onPressed: onSelected,
        icon: const Icon(Icons.check_rounded),
        color: _jianBlue,
      ),
      onTap: onSelected,
    );
  }
}

class _PoiResultTile extends StatelessWidget {
  final PoiSearchResult poi;
  final bool selectionMode;
  final VoidCallback onSelected;

  const _PoiResultTile({
    required this.poi,
    required this.selectionMode,
    required this.onSelected,
  });

  @override
  Widget build(BuildContext context) {
    final distanceText = poi.distanceMeters == null
        ? poi.cityName
        : '${(poi.distanceMeters! / 1000).toStringAsFixed(1)}km';
    final categoryText = poi.category.trim().isEmpty ? 'POI' : poi.category;
    return Material(
      color: Colors.transparent,
      child: InkWell(
        key: Key('poi_result_${poi.poiId}'),
        borderRadius: BorderRadius.circular(18),
        onTap: onSelected,
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 10),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              CircleAvatar(
                backgroundColor: Colors.white,
                foregroundColor: _jianBlue,
                child: Icon(mapIconForCategory(poi.category)),
              ),
              const Gap(14),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      poi.name,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.titleLarge?.copyWith(
                        color: _jianInk,
                        fontWeight: FontWeight.w900,
                      ),
                    ),
                    const Gap(4),
                    Text(
                      poi.subtitle,
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                        color: _jianMuted,
                        height: 1.35,
                      ),
                    ),
                  ],
                ),
              ),
              const Gap(12),
              ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 108),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: [
                    Text(
                      categoryText,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      textAlign: TextAlign.end,
                      style: Theme.of(context).textTheme.labelLarge?.copyWith(
                        color: _jianBlue,
                        fontWeight: FontWeight.w800,
                      ),
                    ),
                    const Gap(4),
                    Text(
                      distanceText,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      textAlign: TextAlign.end,
                      style: Theme.of(
                        context,
                      ).textTheme.labelMedium?.copyWith(color: _jianMuted),
                    ),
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

class _NoDestinationResult extends StatelessWidget {
  final String query;
  final String message;

  const _NoDestinationResult({required this.query, this.message = ''});

  @override
  Widget build(BuildContext context) {
    return Text(
      message.isNotEmpty ? message : '没有找到“$query”，可以换个关键词试试。',
      style: Theme.of(context).textTheme.bodyLarge?.copyWith(color: _jianMuted),
    );
  }
}
