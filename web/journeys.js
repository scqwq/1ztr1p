import { api, byId, node, readable, requireUser, state } from "./state.js";
import { focusJourneyMap, setJourneyMap } from "./maps.js";
import { openTripDraft } from "./plans.js";

const fields = {
  origin: "journey-origin", destination: "journey-destination", via: "journey-via",
  first: "journey-side-one", second: "journey-side-two"
};
const labels = {
  origin: "起点", destination: "终点", via: "必经城市",
  first: "边界城市一", second: "边界城市二"
};
const timeFormat = new Intl.DateTimeFormat("zh-CN", {
  month: "numeric", day: "numeric", hour: "2-digit", minute: "2-digit",
  hourCycle: "h23", timeZone: "Asia/Shanghai"
});
const modeLabels = { rail: "高铁动车", flight: "航班" };
let catalog = [];
let loadingCatalog;
let travelDates = [""];
let tourStops = [];
let stopKeys = 0;
let edgesEnabled = false;
let savedID = "";
let savedItems = [];
let savedPage = 0;
let revision = 0;

const value = id => byId(id).value;
const mode = () => value("journey-mode");
const city = id => catalog.find(item => item.id === id);
const name = id => city(id)?.name || "";
const status = message => { byId("journey-status").textContent = message; };

function loadCities() {
  if (!loadingCatalog) {
    loadingCatalog = api("/app/journey-cities").then(items => {
      catalog = items.slice().sort((a, b) => a.name.localeCompare(b.name, "zh-CN"));
      for (const id of Object.values(fields)) fillSelect(byId(id), value(id));
      refreshForm();
    }).catch(error => {
      loadingCatalog = undefined;
      throw error;
    });
  }
  return loadingCatalog;
}

export async function openJourney() {
  if (!state.base) return status("登录并连接后端后可查票。");
  return loadCities();
}

function fillSelect(select, selection = "") {
  select.replaceChildren(new Option(select.id === fields.via ? "自动选择" : "请选择", ""));
  for (const item of catalog) select.add(new Option(item.name, item.id));
  select.value = selection;
}

function renderStops() {
  const list = byId("journey-stops");
  list.replaceChildren();
  for (const [index, entry] of tourStops.entries()) {
    const wrap = node("div", null, "journey-stop");
    const row = node("div", null, "row");
    const id = "journey-stop-" + entry.key;
    const label = node("label", "旅游城市 " + (index + 1));
    label.htmlFor = id;
    const remove = node("button", "移除");
    remove.type = "button";
    remove.setAttribute("aria-label", "移除旅游城市 " + (index + 1));
    remove.onclick = () => {
      tourStops.splice(index, 1);
      travelDates.splice(index + 1, 1);
      renderStops();
      changed();
    };
    row.append(label, remove);
    const select = node("select");
    select.id = id;
    select.required = true;
    fillSelect(select, entry.city);
    select.onchange = () => {
      entry.city = select.value;
      changed(true);
    };
    wrap.append(row, select);
    list.append(wrap);
  }
  byId("add-journey-stop").hidden = tourStops.length >= 3;
}

function pathIDs() {
  const extra = mode() === "tour" ? tourStops.map(item => item.city) :
    mode() === "transfer" && value(fields.via) ? [value(fields.via)] : [];
  return [value(fields.origin), ...extra, value(fields.destination)];
}

function renderDates() {
  const wrap = byId("journey-dates");
  wrap.replaceChildren();
  const route = pathIDs();
  const count = mode() === "tour" ? route.length - 1 : 1;
  for (let index = 0; index < count; index++) {
    const input = node("input");
    input.id = "journey-date-" + index;
    input.type = "date";
    input.required = true;
    input.value = travelDates[index] || "";
    input.onchange = () => {
      travelDates[index] = input.value;
      invalidate();
    };
    const segment = [name(route[index]), name(route[index + 1])].filter(Boolean);
    const label = node("label", count === 1 ? "出发日期" :
      segment.length === 2 ? segment.join(" 至 ") + "出发日" : "第 " + (index + 1) + " 段出发日");
    label.htmlFor = input.id;
    wrap.append(label, input);
  }
}

function mapRoles() {
  const roles = ["origin", "destination"];
  if (mode() === "transfer") {
    roles.push("via");
    if (edgesEnabled) roles.push("first", "second");
  }
  if (mode() === "tour") roles.push(...tourStops.map(item => "stop-" + item.key));
  return roles;
}

function updateRoleChoices() {
  const select = byId("journey-pick");
  const old = select.value;
  select.replaceChildren(new Option("浏览地图", ""));
  for (const role of mapRoles()) {
    const index = tourStops.findIndex(item => role === "stop-" + item.key);
    select.append(new Option(labels[role] || "旅游城市 " + (index + 1), role));
  }
  select.value = Array.from(select.options).some(option => option.value === old) ? old : "";
}

function updateMap(focus = false) {
  const path = pathIDs().map(city).filter(Boolean);
  const around = [value(fields.origin), value(fields.first), value(fields.destination), value(fields.second)].map(city);
  const area = mode() === "transfer" && edgesEnabled && around.every(Boolean) ? around : [];
  setJourneyMap({ cities: catalog, path, area, role: value("journey-pick") });
  if (focus) focusJourneyMap([...path, ...area]);
}

function refreshForm(focus = false) {
  byId("journey-form").classList.toggle("journey-is-tour", mode() === "tour");
  byId("journey-transfer").hidden = mode() !== "transfer";
  byId("journey-tour").hidden = mode() !== "tour";
  byId("journey-boundaries").hidden = !edgesEnabled;
  byId("add-journey-boundaries").hidden = edgesEnabled;
  byId(fields.first).required = edgesEnabled && mode() === "transfer";
  byId(fields.second).required = edgesEnabled && mode() === "transfer";
  for (const select of byId("journey-stops").querySelectorAll("select")) select.disabled = mode() !== "tour";
  updateRoleChoices();
  renderDates();
  updateMap(focus);
}

function invalidate() {
  revision++;
  byId("journey-results").hidden = true;
  status("");
}

function changed(focus = false) {
  invalidate();
  refreshForm(focus);
}

function request() {
  const selected = mode();
  const count = selected === "tour" ? tourStops.length + 1 : 1;
  const result = {
    mode: selected, origin: value(fields.origin), destination: value(fields.destination),
    dates: Array.from({ length: count }, (_, index) => travelDates[index] || ""), order: value("journey-order")
  };
  if (selected === "transfer") {
    result.via = value(fields.via);
    if (edgesEnabled) result.boundaries = [value(fields.first), value(fields.second)];
  }
  if (selected === "tour") result.stopovers = tourStops.map(item => item.city);
  return result;
}

function duration(minutes) {
  const hours = Math.floor(minutes / 60);
  return [hours ? hours + " 小时" : "", minutes % 60 ? minutes % 60 + " 分钟" : ""].filter(Boolean).join(" ") || "0 分钟";
}

const price = amount => "¥" + (amount / 100).toLocaleString("zh-CN", { maximumFractionDigits: 2 });

function showGroup(parent, title, options, empty) {
  const group = node("article");
  group.append(node("h3", title));
  if (!options.length) group.append(node("p", empty));
  for (const option of options) {
    const details = node("details");
    const stops = option.legs.slice(0, -1).map(leg => name(leg.to.city)).filter(Boolean);
    const modes = option.legs.map(leg => modeLabels[leg.mode]).join(" + ");
    details.append(node("summary", [modes, stops.join("、"), price(option.fare_fen), duration(option.elapsed_minutes)].filter(Boolean).join(" · ")));
    const steps = node("ol");
    for (const [index, leg] of option.legs.entries()) {
      const departure = timeFormat.format(new Date(leg.departs));
      const arrival = timeFormat.format(new Date(leg.arrives));
      steps.append(node("li", leg.from.name + " → " + leg.to.name + " · " + departure + " 至 " + arrival + " · " + price(leg.fare_fen)));
      const connection = option.connections?.[index];
      if (connection) {
        const label = option.kind === "tour" ? "停留" : "换乘间隔";
        const parts = [label + " " + duration(connection.wait_minutes),
          connection.travel_minutes ? "接驳约 " + duration(connection.travel_minutes) : "",
          "预留 " + duration(connection.buffer_minutes), connection.fare_fen ?
            (connection.estimated ? "接驳约 " : "接驳 ") + price(connection.fare_fen) : ""];
        steps.append(node("li", parts.filter(Boolean).join(" · ")));
      }
    }
    details.append(steps);
    group.append(details);
  }
  parent.append(group);
}

function showResults(result, submitted) {
  const target = byId("journey-options");
  target.replaceChildren();
  byId("journey-source").textContent = result.simulated ? "模拟票源 · 班次与价格仅供测试" : "";
  if (submitted.mode === "tour") {
    const empty = result.missing_segments?.length ? "以下路段没有可用班次：" + result.missing_segments.join("、") :
      "这些日期没有能接上的完整方案，请调整出发日期。";
    showGroup(target, "多城行程", result.tour ?? [], empty);
  } else {
    showGroup(target, "直达方案", result.direct ?? [], "这一天没有查到直达班次。");
    if (submitted.mode === "transfer") {
      const transfers = result.transfers ?? [];
      const empty = submitted.via ? "没有符合必经城市和换乘限制的方案。" : "没有查到符合换乘限制的方案。";
      if (result.checked_cities?.length) target.append(node("p", "已查中转城市：" + result.checked_cities.join("、")));
      showGroup(target, "空铁联运", transfers.filter(item => item.kind === "air_rail"), empty);
      showGroup(target, "铁路换乘", transfers.filter(item => item.kind === "rail_rail"), empty);
      const flights = transfers.filter(item => item.kind === "flight_flight");
      if (flights.length) showGroup(target, "航班中转", flights, empty);
    }
  }
  byId("journey-results").hidden = false;
}

byId("journey-form").onsubmit = async event => {
  event.preventDefault();
  if (!requireUser()) return;
  const submitted = request();
  const generation = ++revision;
  const owner = state.user;
  const button = byId("search-journey");
  button.disabled = true;
  byId("journey-results").hidden = true;
  status("正在查询方案…");
  try {
    const data = await api("/agent/journeys/search", { method: "POST", body: submitted });
    if (generation !== revision || owner !== state.user) return;
    showResults(data, submitted);
    status("查询完成。");
  } catch (error) {
    if (owner === state.user) status(error.message);
  } finally {
    button.disabled = false;
  }
};

byId("save-journey").onclick = async () => {
  if (!requireUser()) return;
  const button = byId("save-journey");
  const owner = state.user;
  const generation = revision;
  button.disabled = true;
  try {
    const path = savedID ? "/agent/journeys/" + encodeURIComponent(savedID) : "/agent/journeys";
    const item = await api(path, { method: savedID ? "PUT" : "POST", body: request() });
    if (owner === state.user && generation === revision) {
      savedID = item.id;
      status("行程已保存，可在首页打开。");
    }
  } catch (error) {
    if (owner === state.user) status(error.message);
  } finally {
    button.disabled = false;
  }
};

function addStop() {
  if (tourStops.length >= 3) return;
  tourStops.push({ key: ++stopKeys, city: "" });
  renderStops();
  changed();
}

function nextBoundary() {
  if (value(fields.first) && !value(fields.second)) {
    byId("journey-pick").value = "second";
    updateMap();
    status("请选择另一个边界城市。");
  }
}

byId("add-journey-stop").onclick = addStop;
byId("journey-mode").onchange = () => {
  if (mode() === "tour" && tourStops.length === 0) addStop();
  else changed(true);
};
byId("journey-order").onchange = invalidate;
for (const [role, id] of Object.entries(fields)) {
  byId(id).onchange = () => {
    changed(true);
    if (role === "first") nextBoundary();
    if (role === "second" && value(fields.first) && value(fields.second)) {
      byId("journey-pick").value = "";
      updateMap();
    }
  };
}
byId("add-journey-boundaries").onclick = () => {
  edgesEnabled = true;
  changed();
  byId("journey-pick").value = "first";
  updateMap();
  status("请选择第一个边界城市。");
};
byId("clear-journey-boundaries").onclick = () => {
  edgesEnabled = false;
  byId(fields.first).value = "";
  byId(fields.second).value = "";
  changed(true);
};
byId("journey-pick").onchange = () => updateMap();
document.addEventListener("trip:journey-city", event => {
  const role = value("journey-pick");
  const id = fields[role] || (role.startsWith("stop-") ? "journey-" + role : "");
  const select = byId(id);
  if (!select || !city(event.detail)) return;
  select.value = event.detail;
  select.dispatchEvent(new Event("change"));
});

function loadDraft(req = {}, id = "") {
  savedID = id;
  byId("journey-mode").value = req.mode || "transfer";
  byId("journey-order").value = req.order || "price";
  edgesEnabled = Boolean(req.boundaries?.length);
  byId(fields.origin).value = req.origin || "";
  byId(fields.destination).value = req.destination || "";
  byId(fields.via).value = req.via || "";
  byId(fields.first).value = req.boundaries?.[0] || "";
  byId(fields.second).value = req.boundaries?.[1] || "";
  byId("journey-pick").value = "";
  travelDates = req.dates?.slice() || [""];
  tourStops = (req.stopovers ?? []).map(item => ({ key: ++stopKeys, city: item }));
  renderStops();
  changed(true);
}

export function resetJourneys() {
  loadDraft();
  savedItems = [];
  savedPage = 0;
  byId("saved-journeys").hidden = true;
  byId("saved-list").replaceChildren();
}

byId("new-journey").onclick = () => loadDraft();
byId("start-saved-journey").onclick = () => loadDraft();

function renderSaved() {
  byId("saved-journeys").hidden = !savedItems.length;
  const list = byId("saved-list");
  list.replaceChildren();
  for (const item of savedItems) {
    const details = node("details");
    details.append(node("summary", item.title));
    const req = item.request;
    const path = [req.origin, ...(req.stopovers ?? []), req.destination];
    const open = node("button", "在地图打开");
    open.type = "button";
    open.onclick = () => {
      loadDraft(req, item.id);
      location.hash = "map";
    };
    details.append(open);
    for (const [index, id] of path.slice(1).entries()) {
      const row = node("div", null, "actions");
      const destination = name(id);
      const start = req.dates[index] || "";
      const end = req.dates[index + 1] || "";
      const plan = node("button", "规划游玩");
      plan.type = "button";
      plan.onclick = () => openTripDraft({ destination, start, end });
      const lodging = node("button", "找住宿");
      lodging.type = "button";
      lodging.onclick = () => {
        byId("question").value = "请帮我比较" + destination + "的住宿区域" +
          (start ? "，预计 " + start + " 出发前往" : "") + (end ? "，" + end + " 离开" : "") + "。";
        location.hash = "chat";
      };
      row.append(node("p", [destination, start].filter(Boolean).join(" · ")), plan, lodging);
      details.append(row);
    }
    list.append(details);
  }
}

export async function refreshSaved(next = false) {
  if (!state.user) return;
  await loadCities();
  const owner = state.user;
  if (!owner) return;
  const page = next ? savedPage + 1 : 1;
  const result = await api("/agent/journeys?page=" + page + "&page_size=10");
  if (state.user !== owner) return;
  savedPage = page;
  savedItems = (next ? savedItems : []).concat(result.journeys ?? []);
  renderSaved();
  byId("more-journeys").hidden = result.pagination.total_pages <= page;
}

byId("more-journeys").onclick = readable(() => refreshSaved(true));
refreshForm();
