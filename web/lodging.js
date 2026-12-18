import { api, node } from "./state.js";
import { action, cityName, field, input } from "./workspace.js";

const lodgingCategory = /住宿|酒店|旅[馆社店]|宾馆|客栈|民宿|公寓|招待所|青旅|度假村|hotel|lodg|hostel|\binn\b/i;

export function lodgingFields(visit, onChange, choosePoint, title = "住宿") {
  const element = node("fieldset", null, "lodging-fields");
  element.append(node("legend", title));
  const mode = node("select");
  for (const [value, title] of [
    ["", "未确定"], ["place", "搜索并选择门店"], ["area", "只确定区域"], ["manual", "手填地址或地图选点"],
  ]) mode.add(new Option(title, value));
  mode.value = visit.lodging_mode || "";
  mode.setAttribute("aria-label", "住宿方式");
  element.append(mode);

  const lookup = node("div");
  const searchRow = node("div", null, "actions lodging-search");
  const query = field(searchRow, "住宿名称", input("text", visit.hotel));
  query.placeholder = "输入门店名或地址";
  const results = node("ul", null, "lodging-results");
  const status = node("p", null, "lodging-status");
  status.setAttribute("role", "status");
  lookup.append(searchRow, status, results);
  let selected = visit.lodging_mode === "place" ? {
    name: visit.hotel, address: visit.hotel_address, poi_id: visit.hotel_poi, ...visit.hotel_point,
  } : null;
  let sequence = 0;

  const region = field(element, "住宿区域", input("text", visit.lodging_mode === "area" ? visit.hotel : ""));
  region.placeholder = "例如西湖附近";
  const manual = node("div");
  const name = field(manual, "住宿名称（选填）", input("text", visit.lodging_mode === "manual" ? visit.hotel : ""));
  const address = field(manual, "详细地址", input("text", visit.hotel_address));
  address.maxLength = 180;
  const pinStatus = node("p", null, "lodging-status");
  pinStatus.setAttribute("role", "status");
  const pin = action("在地图选点", () => choosePoint(pinStatus));
  let point = visit.lodging_mode === "manual" ? visit.hotel_point : undefined;
  let pointAddress = point ? address.value.trim() : "";
  function resetPoint() {
    point = undefined;
    pointAddress = "";
    pinStatus.textContent = "";
    validate();
    onChange();
  }
  const clearPin = action("移除地图点", resetPoint);
  clearPin.className = "text";
  const pinActions = node("div", null, "actions");
  pinActions.append(pin, clearPin);
  manual.append(pinActions, pinStatus);
  const previous = node("p", visit.hotel && !visit.lodging_mode ? "待确认 · " + visit.hotel : "", "lodging-status");
  const removeOld = action("清除原记录", () => {
    previous.textContent = "";
    removeOld.hidden = true;
    onChange();
  });
  element.append(previous, removeOld, lookup, manual);

  function validate() {
    lookup.hidden = mode.value !== "place";
    region.parentNode.hidden = mode.value !== "area";
    manual.hidden = mode.value !== "manual";
    previous.hidden = removeOld.hidden = !!mode.value || !previous.textContent;
    query.required = mode.value === "place";
    query.setCustomValidity(mode.value === "place" && !selected ? "请从搜索结果选择门店。" : "");
    region.required = mode.value === "area";
    address.required = mode.value === "manual" && !point;
    clearPin.hidden = !point;
    pinStatus.hidden = !pinStatus.textContent;
  }
  function confirmPlace(place) {
    selected = place;
    query.value = place.name;
    results.replaceChildren();
    status.textContent = place.address;
    validate();
    query.focus();
    onChange();
  }
  const search = action("搜索", async () => {
    const name = query.value.trim();
    if (!name) {
      query.focus();
      status.textContent = "请输入门店名称或地址。";
      return;
    }
    const id = ++sequence;
    search.disabled = true;
    status.textContent = "正在搜索…";
    results.replaceChildren();
    try {
      const city = cityName(visit.city);
      const params = new URLSearchParams({ q: name, city_name: city });
      const data = await api("/app/map/pois/search?" + params, { map: true });
      if (id !== sequence || !element.isConnected) return;
      const places = (data.pois || []).filter((place) => place.poi_id && place.address &&
        (!place.category || lodgingCategory.test(place.category)) &&
        place.city_name?.replace(/市$/, "") === city.replace(/市$/, "") &&
        Number.isFinite(place.lng) && Number.isFinite(place.lat) && (place.lng || place.lat));
      status.textContent = places.length ? "" : "没找到可用地点，可以手填地址或地图选点。";
      for (const place of places) {
        const item = node("li");
        const button = action("", () => confirmPlace(place));
        const location = [place.district, place.address].filter(Boolean).join(" · ");
        button.append(node("strong", place.name), node("span", location));
        item.append(button);
        results.append(item);
      }
    } catch {
      if (id === sequence) status.textContent = "地点搜索暂不可用，可以手填地址或地图选点。";
    } finally {
      if (id === sequence) search.disabled = false;
    }
  });
  searchRow.append(search);
  query.addEventListener("input", () => {
    sequence++;
    selected = null;
    search.disabled = false;
    status.textContent = "";
    results.replaceChildren();
    validate();
    onChange();
  });
  query.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && !event.isComposing) {
      event.preventDefault();
      search.click();
    }
  });
  element.addEventListener("invalid", () => {
    const section = element.closest("details");
    if (section) section.open = true;
  }, true);
  mode.onchange = () => {
    if (mode.value !== "place") {
      sequence++;
      search.disabled = false;
      results.replaceChildren();
      status.textContent = selected?.address || "";
    }
    if (mode.value !== "manual") pinStatus.textContent = point ? "已选地图位置" : "";
    validate();
    onChange();
  };
  for (const el of [region, name]) el.addEventListener("input", onChange);
  address.addEventListener("input", () => {
    if (point && pointAddress && address.value.trim() !== pointAddress) resetPoint();
    else onChange();
  });
  address.addEventListener("change", () => {
    if (point) pointAddress = address.value.trim();
  });
  if (selected) status.textContent = selected.address;
  if (point) pinStatus.textContent = "已选地图位置";
  validate();

  return {
    element,
    picking: () => mode.value === "manual",
    pick({ lng, lat }) {
      point = { lng: Number(lng.toFixed(6)), lat: Number(lat.toFixed(6)) };
      pointAddress = address.value.trim();
      pinStatus.textContent = "已选地图位置";
      validate();
      onChange();
    },
    read() {
      const lodging = { hotel: "", lodging_mode: mode.value, hotel_address: "", hotel_poi: "", hotel_point: undefined };
      if (mode.value === "place" && selected) {
        lodging.hotel = selected.name;
        lodging.hotel_address = selected.address;
        lodging.hotel_poi = selected.poi_id;
        lodging.hotel_point = { lng: selected.lng, lat: selected.lat };
      } else if (mode.value === "area") lodging.hotel = region.value.trim();
      else if (mode.value === "manual") {
        lodging.hotel_address = address.value.trim();
        lodging.hotel = name.value.trim() || lodging.hotel_address || (point ? "地图选点" : "");
        lodging.hotel_point = point;
      } else if (!mode.value && previous.textContent) lodging.hotel = visit.hotel;
      return lodging;
    },
  };
}
