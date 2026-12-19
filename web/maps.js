import { api, byId, icon, listButton, node, notice, readable, state } from "./state.js";
import { hasRoutePoint, routeDateLabel, stopTimeLabel } from "./city-route-data.js";

const libraryURL = "https://cdn.jsdelivr.net/npm/maplibre-gl@5.9.0/dist/maplibre-gl.";
const style = "https://tiles.openfreemap.org/styles/positron";
const localPlaces = [
  { name: "杭州", lng: 120.155, lat: 30.274 },
  { name: "杭州西湖", lng: 120.142, lat: 30.246 },
  { name: "北京", lng: 116.4074, lat: 39.9042 },
  { name: "天津", lng: 117.201, lat: 39.084 },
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
let journeyLayer = { cities: [], path: [], area: [], role: "" };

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

const pointArray = (p) => [p.lng, p.lat];
const polygon = (points) => (points.length === 4 ? [points[0], points[2], points[1], points[3]] : []);
const cross = (a, b, p) => (b.lng - a.lng) * (p.lat - a.lat) - (b.lat - a.lat) * (p.lng - a.lng);

function feature(type, coordinates) {
  return { type: "Feature", properties: {}, geometry: { type, coordinates } };
}

function updateArea() {
  if (!map?.getSource("area")) return;
  const perimeter = polygon(picked);
  map.getSource("area").setData({
    type: "FeatureCollection",
    features: perimeter.length
      ? [feature("Polygon", [[...perimeter, perimeter[0]].map(pointArray)])]
      : picked.length > 1
        ? [feature("LineString", picked.map(pointArray))]
        : [],
  });
}

function addPoint(point) {
  if (!drawing) return;
  if (picked.some((p) => Math.abs(p.lng - point.lng) < 1e-6 && Math.abs(p.lat - point.lat) < 1e-6)) {
    return status("请选择一个不同位置。");
  }
  if (picked.length === 2 && Math.abs(cross(picked[0], picked[1], point)) < 1e-8) {
    return status("第三点需要偏离起点和终点的连线。");
  }
  if (
    picked.length === 3 &&
    cross(picked[0], picked[1], picked[2]) * cross(picked[0], picked[1], point) >= -1e-16
  ) {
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
    byId("legacy-area").hidden = false;
    byId("use-area").hidden = !byId("route-work").querySelector("form");
    status("");
  } else {
    status("选择" + pointLabels[picked.length] + "。");
  }
}

function status(message) {
  byId("map-status").textContent = message;
}

export function setJourneyMap(next) {
  journeyLayer = next;
  updateJourneyLayer();
}

function updateJourneyLayer() {
  const source = map?.getSource("journey");
  if (!source) return;
  const { cities, path, area, role } = journeyLayer;
  const features = role
    ? cities.map((city) => ({
        ...feature("Point", pointArray(city)),
        properties: { city: city.id },
      }))
    : [];
  for (const city of path)
    features.push({ ...feature("Point", pointArray(city)), properties: { selected: true } });
  if (path.length > 1) features.push(feature("LineString", path.map(pointArray)));
  if (area.length === 4) features.push(feature("Polygon", [[...area, area[0]].map(pointArray)]));
  source.setData({ type: "FeatureCollection", features });
  if (!drawing) map.getCanvas().style.cursor = role ? "crosshair" : "";
}

export function focusJourneyMap(points) {
  if (!map || !points.length || state.page !== "map") return;
  if (byId("map-canvas").offsetWidth < 100 || byId("map-canvas").offsetHeight < 100) return;
  if (points.length === 1) {
    map.jumpTo({ center: pointArray(points[0]), zoom: 5 });
    return;
  }
  const bounds = new window.maplibregl.LngLatBounds();
  points.forEach((point) => bounds.extend(pointArray(point)));
  map.fitBounds(bounds, { padding: 42, maxZoom: 8, duration: 0 });
}

function observeSize(instance, container) {
  const observer = new ResizeObserver(() => {
    if (container.offsetWidth && container.offsetHeight) instance.resize();
  });
  observer.observe(container);
  instance.once("remove", () => observer.disconnect());
}
export async function openMap() {
  let maplibre;
  try {
    maplibre = await loadLibrary();
  } catch (err) {
    status(err.message);
    return;
  }
  if (state.page !== "map") return;
  if (map) {
    map.resize();
    focusJourneyMap([...journeyLayer.path, ...journeyLayer.area]);
    return;
  }
  map = new maplibre.Map({ container: "map-canvas", style, center: [113.5, 32.4], zoom: 4 });
  observeSize(map, byId("map-canvas"));
  byId("view-map").addEventListener("click", () => {
    map.resize();
    focusJourneyMap([...journeyLayer.path, ...journeyLayer.area]);
  });
  map.addControl(new maplibre.NavigationControl(), "bottom-right");
  map.once("style.load", () => {
    map.addSource("area", { type: "geojson", data: { type: "FeatureCollection", features: [] } });
    map.addLayer({
      id: "area-fill",
      type: "fill",
      source: "area",
      paint: { "fill-color": "#326b96", "fill-opacity": 0.2 },
    });
    map.addLayer({
      id: "area-border",
      type: "line",
      source: "area",
      paint: { "line-color": "#326b96", "line-width": 3 },
    });
    map.addSource("journey", { type: "geojson", data: { type: "FeatureCollection", features: [] } });
    map.addLayer({
      id: "journey-fill",
      type: "fill",
      source: "journey",
      paint: { "fill-color": "#326b96", "fill-opacity": 0.16, "fill-outline-color": "#326b96" },
    });
    map.addLayer({
      id: "journey-line",
      type: "line",
      source: "journey",
      paint: { "line-color": "#326b96", "line-width": 2, "line-dasharray": [2, 1] },
    });
    map.addLayer({
      id: "journey-cities",
      type: "circle",
      source: "journey",
      filter: ["has", "city"],
      paint: {
        "circle-radius": 5,
        "circle-color": "#326b96",
        "circle-stroke-color": "#fff",
        "circle-stroke-width": 1.5,
      },
    });
    map.addLayer({
      id: "journey-stops",
      type: "circle",
      source: "journey",
      filter: ["has", "selected"],
      paint: {
        "circle-radius": 8,
        "circle-color": "#326b96",
        "circle-stroke-color": "#fff",
        "circle-stroke-width": 2,
      },
    });
    updateArea();
    updateJourneyLayer();
    focusJourneyMap([...journeyLayer.path, ...journeyLayer.area]);
  });
  const activeMap = map;
  setTimeout(() => {
    if (map !== activeMap || map.getSource("journey")) return;
    map.setStyle({ version: 8, sources: {}, layers: [] }, { diff: false });
    status("底图暂不可用，仍可选择城市。");
  }, 4000);
  map.on("click", (event) => {
    if (drawing) {
      addPoint({ lng: event.lngLat.lng, lat: event.lngLat.lat });
      return;
    }
    if (!journeyLayer.role || !map.getLayer("journey-cities")) return;
    const { x, y } = event.point;
    const [place] = map.queryRenderedFeatures(
      [
        [x - 10, y - 10],
        [x + 10, y + 10],
      ],
      { layers: ["journey-cities"] },
    );
    if (place)
      document.dispatchEvent(new CustomEvent("trip:journey-city", { detail: place.properties.city }));
    else status("请选择地图上的城市圆点。");
  });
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
  if (map) map.getCanvas().style.cursor = journeyLayer.role ? "crosshair" : "";
  updateArea();
  byId("legacy-area").hidden = byId("use-area").hidden = true;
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
      list.replaceChildren();
      map.jumpTo({ center: pointArray(place), zoom: 13 });
      if (drawing) addPoint(place);
      else {
        for (const marker of searchMarkers) marker.remove();
        searchMarkers = [new window.maplibregl.Marker().setLngLat(pointArray(place)).addTo(map)];
      }
    });
  }
}

byId("map-search").onsubmit = readable(async (event) => {
  event.preventDefault();
  if (!map) await openMap();
  if (!map) return;
  const query = byId("map-query").value.trim();
  if (!query) return;
  const local = (journeyLayer.cities.length ? journeyLayer.cities : localPlaces).filter((place) =>
    place.name.includes(query),
  );
  if (!state.user) {
    showPlaces(local);
    return status(local.length ? "本地地点" : "本地未找到。登录后可使用在线搜索。");
  }
  status("正在搜索…");
  const encoded = encodeURIComponent(query);
  const results = await Promise.allSettled([
    api("/app/map/cities/search?q=" + encoded, { map: true }),
    api("/app/map/pois/search?q=" + encoded, { map: true }),
  ]);
  const online = results.flatMap(({ value }) => value?.pois ?? value?.cities ?? []);
  showPlaces(online.length ? online : local);
  status(online.length ? "" : local.length ? "本地地点" : "未找到。在线搜索可在设置中配置高德 Key。");
});

byId("draw").onclick = readable(async () => {
  if (!map) await openMap();
  if (!map) return;
  byId("journey-pick").value = "";
  byId("journey-pick").dispatchEvent(new Event("change"));
  for (const marker of pickMarkers) marker.remove();
  pickMarkers = [];
  picked = [];
  drawing = true;
  updateArea();
  byId("legacy-area").hidden = byId("use-area").hidden = true;
  map.getCanvas().style.cursor = "crosshair";
  status("选择起点，再选终点和两侧边界。");
});
document.addEventListener("trip:clear-map", resetMap);
byId("clear-map").onclick = resetMap;
byId("legacy-area").onclick = () => {
  if (picked.length !== 4) return;
  state.area = polygon(picked).map(({ lat, lng }) => ({ lat, lng }));
  document.dispatchEvent(new Event("trip:apply-area"));
};
byId("use-area").onclick = () => {
  if (picked.length !== 4) return;
  state.area = polygon(picked).map(({ lat, lng }) => ({ lat, lng }));
  document.dispatchEvent(new Event("trip:route-area"));
  if (matchMedia("(max-width:767px)").matches) byId("view-config").click();
  status("选区已应用。");
};
byId("locate").onclick = readable(async () => {
  if (!map) await openMap();
  if (!map) return;
  if (!navigator.geolocation) return status("浏览器定位不可用。");
  navigator.geolocation.getCurrentPosition(
    ({ coords }) => {
      locationPoint = { lng: coords.longitude, lat: coords.latitude };
      positionMarker?.remove();
      positionMarker = new window.maplibregl.Marker({ color: "#326b96" })
        .setLngLat(pointArray(locationPoint))
        .addTo(map);
      map.jumpTo({ center: pointArray(locationPoint), zoom: 13 });
      status("已定位。");
    },
    () => status("无法获取位置，可以搜索城市。"),
    { timeout: 10000 },
  );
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
    status("附近地点暂不可用，可在设置中配置高德 Key。");
  }
});

export async function renderRouteMap(container, days) {
  const maplibre = await loadLibrary();
  if (!container.isConnected) return;
  const points = days
    .flatMap((day) => day.stops ?? [])
    .filter((p) => Number.isFinite(p.lng) && Number.isFinite(p.lat) && (p.lng !== 0 || p.lat !== 0));
  if (!points.length) {
    container.remove();
    return;
  }
  const preview = new maplibre.Map({ container, style, center: pointArray(points[0]), zoom: 10 });
  preview.on("error", ({ error }) => {
    // Removing a preview cancels in-flight sprite and tile requests.
    if (error?.name === "AbortError" || /signal is aborted/i.test(error?.message)) return;
    console.error(error);
  });
  observeSize(preview, container);
  preview.once("style.load", () => {
    const paths = days.flatMap((day) => {
      const stops = (day.stops ?? []).filter(
        (p) => Number.isFinite(p.lng) && Number.isFinite(p.lat) && (p.lng !== 0 || p.lat !== 0),
      );
      return stops.length > 1 ? [feature("LineString", stops.map(pointArray))] : [];
    });
    preview.addSource("itinerary", { type: "geojson", data: { type: "FeatureCollection", features: paths } });
    preview.addLayer({
      id: "itinerary",
      type: "line",
      source: "itinerary",
      paint: { "line-color": "#326b96", "line-width": 3 },
    });
  });
  const bounds = new maplibre.LngLatBounds();
  for (const point of points) {
    bounds.extend(pointArray(point));
    const caption = document.createElement("span");
    caption.textContent = point.name;
    new maplibre.Marker()
      .setLngLat(pointArray(point))
      .setPopup(new maplibre.Popup().setDOMContent(caption))
      .addTo(preview);
  }
  if (points.length > 1) {
    const fit = () => preview.fitBounds(bounds, { padding: 45, maxZoom: 14, duration: 0 });
    if (container.offsetWidth > 100 && container.offsetHeight > 100) fit();
    else preview.once("resize", fit);
  }
  return preview;
}

export async function createCityRouteMap(container, city, onPoint, onPick) {
  const maplibre = await loadLibrary();
  if (!container.isConnected) return;
  const center = hasRoutePoint(city) ? pointArray(city) : [113.5, 32.4];
  const itinerary = new maplibre.Map({ container, style: { version: 8, sources: {}, layers: [] }, center, zoom: city ? 11 : 4 });
  const markers = new Map();
  let scene = { points: [], lines: [] }, active = "", needsFit = false;
  const controller = new AbortController();
  observeSize(itinerary, container);
  itinerary.on("click", ({ lngLat }) => onPick(lngLat));
  itinerary.on("resize", () => {
    needsFit = true;
    fit();
  });
  const arrow = document.createElement("canvas");
  arrow.width = arrow.height = 20;
  const brush = arrow.getContext("2d");
  brush.lineJoin = brush.lineCap = "round";
  brush.beginPath();
  brush.moveTo(7, 5);
  brush.lineTo(13, 10);
  brush.lineTo(7, 15);
  brush.strokeStyle = "#fff";
  brush.lineWidth = 5;
  brush.stroke();
  brush.strokeStyle = "#243648";
  brush.lineWidth = 2;
  brush.stroke();
  const arrowImage = brush.getImageData(0, 0, 20, 20);
  itinerary.on("style.load", () => {
    if (itinerary.getSource("city-order")) return;
    itinerary.addImage("city-route-arrow", arrowImage);
    itinerary.addSource("city-order", { type: "geojson", data: lineData() });
    itinerary.addLayer({
      id: "city-order-lines", type: "line", source: "city-order",
      paint: { "line-color": ["get", "color"], "line-width": 3, "line-opacity": 0.88 },
    });
    itinerary.addLayer({
      id: "city-order-arrows", type: "symbol", source: "city-order",
      layout: { "symbol-placement": "line-center", "icon-image": "city-route-arrow", "icon-rotation-alignment": "map", "icon-keep-upright": false },
    });
  });
  // Keep the itinerary visible while the independent basemap request is pending.
  const styleTimeout = setTimeout(() => controller.abort(), 6000);
  fetch(style, { signal: controller.signal }).then((response) => response.ok ? response.json() : null)
    .then((basemap) => {
      if (!controller.signal.aborted && basemap?.version === 8 && basemap.sources && Array.isArray(basemap.layers)) {
        itinerary.setStyle(basemap, { diff: false });
      }
    })
    .catch(() => { /* The activity overlay can still be read against the empty style. */ })
    .finally(() => clearTimeout(styleTimeout));
  function lineData() {
    return { type: "FeatureCollection", features: scene.lines.map((line) => ({
      ...feature("LineString", line.coordinates), properties: { color: line.color },
    })) };
  }
  function fit() {
    if (!needsFit || !container.clientWidth || !container.clientHeight) return;
    needsFit = false;
    if (scene.points.length <= 1) {
      itinerary.jumpTo({ center: scene.points.length ? pointArray(scene.points[0]) : center, zoom: city || scene.points.length ? 13 : 4 });
      return;
    }
    const bounds = new maplibre.LngLatBounds();
    for (const point of scene.points) bounds.extend(pointArray(point));
    itinerary.fitBounds(bounds, { padding: 46, maxZoom: 15, duration: 0 });
  }
  function select(key, locate = false) {
    active = key;
    for (const [id, { button }] of markers) {
      if (id === key) button.setAttribute("aria-current", "true");
      else button.removeAttribute("aria-current");
    }
    if (locate && markers.has(key)) {
      itinerary.jumpTo({ center: markers.get(key).marker.getLngLat(), zoom: Math.max(14, itinerary.getZoom()) });
    }
  }
  return {
    update(next) {
      scene = next;
      itinerary.getSource("city-order")?.setData(lineData());
      const visible = new Set(scene.points.map((point) => point.key));
      for (const [key, { marker }] of markers) {
        if (visible.has(key)) continue;
        marker.remove();
        markers.delete(key);
      }
      for (const point of scene.points) {
        const lodging = point.kind === "lodging";
        let entry = markers.get(point.key);
        if (!entry) {
          const button = node("button", lodging ? null : point.number, "city-map-pin " + (lodging ? "lodging-pin" : "activity-pin"));
          button.type = "button";
          if (lodging) button.append(icon("home"));
          const marker = new maplibre.Marker({ element: button }).setLngLat(pointArray(point)).addTo(itinerary);
          if (lodging) marker.setPopup(new maplibre.Popup({ offset: 18 }).setText(point.name));
          entry = { marker, button, point };
          markers.set(point.key, entry);
          button.onclick = (event) => {
            if (onPick(entry.point)) {
              event.stopPropagation();
              return;
            }
            if (!lodging) {
              event.stopPropagation();
              onPoint(entry.point.key);
            }
          };
        } else if (entry.point.lng !== point.lng || entry.point.lat !== point.lat) {
          entry.marker.setLngLat(pointArray(point));
        }
        entry.point = point;
        const { button } = entry;
        button.title = lodging ? "住宿 · " + point.name : [routeDateLabel(point.date), stopTimeLabel(point), point.name].join(" · ");
        button.setAttribute("aria-label", button.title);
        if (!lodging) {
          button.textContent = point.number;
          button.style.setProperty("--route-color", point.color);
        }
      }
      select(active);
      needsFit = true;
      fit();
    },
    select,
    resize: () => itinerary.resize(),
    remove() {
      clearTimeout(styleTimeout);
      controller.abort();
      itinerary.remove();
    },
  };
}
