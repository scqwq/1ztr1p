import { api, byId, listButton, notice, readable, state } from "./state.js";

const libraryURL = "https://cdn.jsdelivr.net/npm/maplibre-gl@5.9.0/dist/maplibre-gl.";
const style = "https://tiles.openfreemap.org/styles/positron";
const localPlaces = [
  { name: "杭州", lng: 120.155, lat: 30.274 },
  { name: "杭州西湖", lng: 120.142, lat: 30.246 },
  { name: "北京", lng: 116.4074, lat: 39.9042 },
  { name: "天津", lng: 117.201, lat: 39.084 }
];
const pointLabels = ["起点", "终点", "第一侧边界", "另一侧边界"];
let library;
let map;
let locationPoint = null;
let drawing = false;
let picked = [];
let pickMarkers = [];
let searchMarkers = [];
let positionMarker;

function loadLibrary() {
  if (!library) {
    library = new Promise((resolve, reject) => {
      const css = document.createElement("link");
      css.rel = "stylesheet";
      css.href = libraryURL + "css";
      css.integrity = "sha384-gNYNsUmuZqDYiT3gbirWTV5K7rt71RoveS/yXAaU09d4ZUmeDVTD3XoqB6uJAIFR";
      css.crossOrigin = "anonymous";
      document.head.append(css);
      const script = document.createElement("script");
      script.src = libraryURL + "js";
      script.integrity = "sha384-81ppUWZZO+pveTPk4qU9cZuScEFULHfuOMHVJHFZ7xVBlWQTG1zsPrVIMGAl1WMb";
      script.crossOrigin = "anonymous";
      script.onload = () => resolve(window.maplibregl);
      script.onerror = () => {
        css.remove();
        script.remove();
        library = undefined;
        reject(new Error("地图组件未能加载，请检查网络后重新打开地图。"));
      };
      document.head.append(script);
    });
  }
  return library;
}

const pointArray = p => [p.lng, p.lat];
const polygon = points => points.length === 4 ? [points[0], points[2], points[1], points[3]] : [];
const cross = (a, b, p) => (b.lng - a.lng) * (p.lat - a.lat) - (b.lat - a.lat) * (p.lng - a.lng);

function feature(type, coordinates) {
  return { type: "Feature", properties: {}, geometry: { type, coordinates } };
}

function updateArea() {
  if (!map?.getSource("area")) return;
  const perimeter = polygon(picked);
  map.getSource("area").setData({
    type: "FeatureCollection", features: perimeter.length
      ? [feature("Polygon", [[...perimeter, perimeter[0]].map(pointArray)])]
      : picked.length > 1 ? [feature("LineString", picked.map(pointArray))] : []
  });
}

function addPoint(point) {
  if (!drawing) return;
  if (picked.some(p => Math.abs(p.lng - point.lng) < 1e-6 && Math.abs(p.lat - point.lat) < 1e-6)) {
    return status("请选择一个不同位置。");
  }
  if (picked.length === 2 && Math.abs(cross(picked[0], picked[1], point)) < 1e-8) {
    return status("第三点需要偏离起点和终点的连线。");
  }
  if (picked.length === 3 && cross(picked[0], picked[1], picked[2]) * cross(picked[0], picked[1], point) >= -1e-16) {
    return status("请在起终点连线的另一侧选第四点。");
  }
  const label = pointLabels[picked.length];
  const element = document.createElement("span");
  element.className = "map-pin";
  element.textContent = label;
  pickMarkers.push(new window.maplibregl.Marker({ element }).setLngLat(pointArray(point)).addTo(map));
  picked.push(point);
  updateArea();
  if (picked.length === 4) {
    drawing = false;
    map.getCanvas().style.cursor = "";
    byId("use-area").hidden = false;
    status("选区已完成。请在车票表单核对站名，选区只限制换乘站。");
  } else {
    status("选择" + pointLabels[picked.length] + "。");
  }
}

function status(message) {
  byId("map-status").textContent = message;
}

export async function openMap() {
  const maplibre = await loadLibrary();
  if (state.page !== "map") return;
  if (map) {
    map.resize();
    return;
  }
  map = new maplibre.Map({ container: "map-canvas", style, center: [120.155, 30.274], zoom: 8 });
  map.addControl(new maplibre.NavigationControl());
  map.on("load", () => {
    map.addSource("area", { type: "geojson", data: { type: "FeatureCollection", features: [] } });
    map.addLayer({ id: "area-fill", type: "fill", source: "area", paint: { "fill-color": "#2c795c", "fill-opacity": 0.20 } });
    map.addLayer({ id: "area-border", type: "line", source: "area", paint: { "line-color": "#17594d", "line-width": 3 } });
    updateArea();
  });
  map.on("click", event => addPoint({ lng: event.lngLat.lng, lat: event.lngLat.lat }));
}

export function resetMap() {
  for (const marker of pickMarkers) marker.remove();
  for (const marker of searchMarkers) marker.remove();
  positionMarker?.remove();
  pickMarkers = [];
  searchMarkers = [];
  picked = [];
  drawing = false;
  locationPoint = null;
  if (map) map.getCanvas().style.cursor = "";
  updateArea();
  byId("use-area").hidden = true;
  byId("map-results").replaceChildren();
  status("");
}

function showPlaces(places) {
  const list = byId("map-results");
  list.replaceChildren();
  for (const marker of searchMarkers) marker.remove();
  searchMarkers = [];
  for (const place of places) {
    if (!Number.isFinite(place.lat) || !Number.isFinite(place.lng)) continue;
    listButton(list, place.display_name || place.name, () => {
      map.jumpTo({ center: pointArray(place), zoom: 13 });
      if (drawing) addPoint(place);
      else {
        for (const marker of searchMarkers) marker.remove();
        searchMarkers = [new window.maplibregl.Marker().setLngLat(pointArray(place)).addTo(map)];
      }
    });
  }
}

byId("map-search").onsubmit = readable(async event => {
  event.preventDefault();
  if (!map) await openMap();
  if (!map) return;
  const query = byId("map-query").value.trim();
  if (!query) return;
  const local = localPlaces.filter(place => place.name.includes(query));
  if (!state.user) {
    showPlaces(local);
    return status(local.length ? "本地地点" : "本地未找到。登录后可使用在线搜索。");
  }
  status("正在搜索…");
  const encoded = encodeURIComponent(query);
  const results = await Promise.allSettled([
    api("/app/map/cities/search?q=" + encoded, { map: true }),
    api("/app/map/pois/search?q=" + encoded, { map: true })
  ]);
  const online = results.flatMap(({ value }) => value?.pois ?? value?.cities ?? []);
  showPlaces(online.length ? online : local);
  status(online.length ? "" : local.length ? "本地地点" : "未找到。在线搜索可在个人中心配置高德 Key。");
});

byId("draw").onclick = readable(async () => {
  if (!map) await openMap();
  if (!map) return;
  for (const marker of pickMarkers) marker.remove();
  pickMarkers = [];
  picked = [];
  drawing = true;
  updateArea();
  byId("use-area").hidden = true;
  map.getCanvas().style.cursor = "crosshair";
  status("选择起点，再选终点和两侧边界。");
});
byId("clear-map").onclick = resetMap;
byId("use-area").onclick = () => {
  if (picked.length !== 4) return;
  state.area = polygon(picked).map(({ lat, lng }) => ({ lat, lng }));
  byId("plan-type").value = "ticket";
  if (picked[0].name) byId("origin").value = picked[0].name;
  if (picked[1].name) byId("destination").value = picked[1].name;
  document.dispatchEvent(new Event("trip:apply-area"));
  location.hash = "plans";
};
byId("locate").onclick = readable(async () => {
  if (!map) await openMap();
  if (!map) return;
  if (!navigator.geolocation) return status("浏览器定位不可用。");
  navigator.geolocation.getCurrentPosition(({ coords }) => {
    locationPoint = { lng: coords.longitude, lat: coords.latitude };
    positionMarker?.remove();
    positionMarker = new window.maplibregl.Marker({ color: "#265d98" }).setLngLat(pointArray(locationPoint)).addTo(map);
    map.jumpTo({ center: pointArray(locationPoint), zoom: 13 });
    status("已定位。");
  }, () => status("无法获取位置，可以搜索城市。"), { timeout: 10000 });
});
byId("nearby").onclick = readable(async () => {
  if (!state.user) return notice("登录后可搜索附近地点。");
  if (!map) return;
  const point = locationPoint || map.getCenter();
  try {
    const data = await api("/app/map/pois/nearby?lat=" + point.lat + "&lng=" + point.lng, { map: true });
    showPlaces(data.pois ?? []);
    status(data.pois?.length ? "" : "附近没有搜索结果。");
  } catch {
    status("附近地点暂不可用，可在个人中心配置高德 Key。");
  }
});

export async function renderRouteMap(container, days) {
  const maplibre = await loadLibrary();
  if (!container.isConnected) return;
  const points = days.flatMap(day => day.stops ?? []).filter(p => Number.isFinite(p.lng) && Number.isFinite(p.lat));
  if (!points.length) { container.remove(); return; }
  const preview = new maplibre.Map({ container, style, center: pointArray(points[0]), zoom: 10 });
  preview.on("load", () => {
    const paths = days.flatMap(day => {
      const stops = (day.stops ?? []).filter(p => Number.isFinite(p.lng) && Number.isFinite(p.lat));
      return stops.length > 1 ? [feature("LineString", stops.map(pointArray))] : [];
    });
    preview.addSource("itinerary", { type: "geojson", data: { type: "FeatureCollection", features: paths } });
    preview.addLayer({ id: "itinerary", type: "line", source: "itinerary", paint: { "line-color": "#17594d", "line-width": 3 } });
  });
  const bounds = new maplibre.LngLatBounds();
  for (const point of points) {
    bounds.extend(pointArray(point));
    const caption = document.createElement("span");
    caption.textContent = point.name;
    new maplibre.Marker().setLngLat(pointArray(point)).setPopup(new maplibre.Popup().setDOMContent(caption)).addTo(preview);
  }
  if (points.length > 1) preview.fitBounds(bounds, { padding: 45, maxZoom: 14, duration: 0 });
  return preview;
}
