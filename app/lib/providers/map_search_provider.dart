import 'package:f_1ztrip/models/map_search.dart';
import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/logging/app_logger.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

final citySearchProvider =
    AutoDisposeNotifierProvider<
      CitySearchNotifier,
      MapQueryState<List<CitySearchResult>>
    >(CitySearchNotifier.new);

final poiSearchProvider =
    AutoDisposeNotifierProvider<
      PoiSearchNotifier,
      MapQueryState<List<PoiSearchResult>>
    >(PoiSearchNotifier.new);

final nearbyPoiProvider =
    AutoDisposeNotifierProvider<
      NearbyPoiNotifier,
      MapQueryState<List<PoiSearchResult>>
    >(NearbyPoiNotifier.new);

final nativeMapPauseProvider = NotifierProvider<NativeMapPauseNotifier, int>(
  NativeMapPauseNotifier.new,
);

final nativeMapPausedProvider = Provider<bool>(
  (ref) => ref.watch(nativeMapPauseProvider) > 0,
);

class NativeMapPauseNotifier extends Notifier<int> {
  @override
  int build() => 0;

  void acquire() => state++;

  void release() {
    if (state <= 0) {
      state = 0;
      return;
    }
    state--;
  }
}

class CitySearchNotifier
    extends AutoDisposeNotifier<MapQueryState<List<CitySearchResult>>> {
  @override
  MapQueryState<List<CitySearchResult>> build() =>
      MapQueryState.idle(const <CitySearchResult>[]);

  Future<void> search(String query) async {
    if (query.trim().isEmpty) {
      state = MapQueryState.idle(const <CitySearchResult>[]);
      return;
    }
    state = MapQueryState.loading(state.data);
    try {
      final result = await ref.read(apiServiceProvider).searchCities(query);
      state = MapQueryState.data(
        result.cities,
        partial: result.partial,
        sourceStatus: result.sourceStatus,
      );
    } catch (error, stackTrace) {
      final appError = AppError.from(
        error,
        area: 'MAP_CITY_SEARCH',
        stackTrace: stackTrace,
        fallbackTitle: '搜索失败',
        fallbackMessage: '目的地搜索暂时不可用，请稍后重试。',
      );
      logAppError(appError, module: 'MapSearch');
      state = MapQueryState.error(state.data, appError.userMessage);
    }
  }
}

class PoiSearchNotifier
    extends AutoDisposeNotifier<MapQueryState<List<PoiSearchResult>>> {
  @override
  MapQueryState<List<PoiSearchResult>> build() =>
      MapQueryState.idle(const <PoiSearchResult>[]);

  Future<void> search(String query, {CitySearchResult? city}) async {
    if (query.trim().isEmpty) {
      state = MapQueryState.idle(const <PoiSearchResult>[]);
      return;
    }
    state = MapQueryState.loading(state.data);
    try {
      final result = await ref
          .read(apiServiceProvider)
          .searchPois(query, cityId: city?.cityId, cityName: city?.name);
      state = MapQueryState.data(
        result.pois,
        partial: result.partial,
        sourceStatus: result.sourceStatus,
      );
    } catch (error, stackTrace) {
      final appError = AppError.from(
        error,
        area: 'MAP_POI_SEARCH',
        stackTrace: stackTrace,
        fallbackTitle: '搜索失败',
        fallbackMessage: '地点搜索暂时不可用，请稍后重试。',
      );
      logAppError(appError, module: 'MapSearch');
      state = MapQueryState.error(state.data, appError.userMessage);
    }
  }
}

class NearbyPoiNotifier
    extends AutoDisposeNotifier<MapQueryState<List<PoiSearchResult>>> {
  @override
  MapQueryState<List<PoiSearchResult>> build() =>
      MapQueryState.idle(const <PoiSearchResult>[]);

  Future<void> search({
    required double lat,
    required double lng,
    int radius = 1500,
    String category = '',
  }) async {
    state = MapQueryState.loading(state.data);
    try {
      final result = await ref
          .read(apiServiceProvider)
          .searchNearbyPois(
            lat: lat,
            lng: lng,
            radius: radius,
            category: category,
          );
      state = MapQueryState.data(
        result.pois,
        partial: result.partial,
        sourceStatus: result.sourceStatus,
      );
    } catch (error, stackTrace) {
      final appError = AppError.from(
        error,
        area: 'MAP_NEARBY_SEARCH',
        stackTrace: stackTrace,
        fallbackTitle: '搜索失败',
        fallbackMessage: '附近地点暂时不可用，请稍后重试。',
      );
      logAppError(appError, module: 'MapSearch');
      state = MapQueryState.error(state.data, appError.userMessage);
    }
  }
}
