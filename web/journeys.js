import { ask, api, byId, node, press, readable, state } from "./state.js";
import { fareBreakdown, flightCharges, loadOfferPage, money } from "./ticket-results.js";
import {
  action,
  assist,
  cityID,
  cityName,
  content,
  editTrip,
  pickEndpoint,
  field,
  input,
  saveWorkspace,
  work,
} from "./workspace.js";
import { markdown } from "./markdown.js";
import {
  explicitFields,
  routeValues,
  changedFields,
  describeConditions,
  describeWindows,
  normalizeWindows,
  stayLabel,
  routeBounds,
  routeSegments,
} from "./route-conditions.js";
import { seatPicker } from "./seat-picker.js";
import { setJourneyMap, focusJourneyMap } from "./maps.js";

const clock = new Intl.DateTimeFormat("zh-CN", {
  month: "numeric",
  day: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
  timeZone: "Asia/Shanghai",
});
let selected = "",
  generation = 0,
  pickCity,
  applyArea;
function duration(minutes) {
  return Math.floor(minutes / 60) + " 小时 " + (minutes % 60) + " 分钟";
}
const categories = {
  recommended: "智能推荐",
  rail: "直达火车",
  flight: "直达飞机",
  rail_transfer: "铁路中转",
  flight_transfer: "航班中转",
  air_rail: "空铁联运",
};

function resultMessage(r) {
  const stats = r.stats || {};
  const count = Object.values(r.counts || {}).reduce((sum, n) => sum + n, 0);
  const shown = r.options?.length || 0;
  let message = "";
  if (shown) {
    if (stats.failures) message = "部分票源不可用";
  } else if (count) message = "暂无符合中转要求的方案，可另看直达";
  else if (stats.failures) message = "票源查询不完整";
  else if (stats.filtered || stats.unique) message = "没有符合当前条件的班次";
  else if (stats.rail_rows || stats.flight_rows) message = "暂无可核实的在售报价";
  else if (!stats.limited && !r.rail_notices?.length) message = "未查到班次";
  return [message, ...(r.warnings || [])].filter(Boolean).join("。");
}

function showRailNotices(parent, result) {
  for (const notice of result.rail_notices || []) {
    const section = node("section", null, "rail-reference");
    const [, month, day] = notice.expected_sale_on.split("-").map(Number);
    section.append(node("h3", "预计 " + month + " 月 " + day + " 日开售"));
    const references = notice.references || [];
    if (references.length) {
      section.append(node("p", "以下班次参考近期日常运行情况，实际开行、时刻和余票以开售后查询为准。"));
      const list = node("ul");
      for (const ref of references) {
        const time = ref.departs + "–" + ref.arrives + (ref.arrival_days ? " +" + ref.arrival_days + "天" : "");
        const entry = node("li");
        entry.append(node("strong", ref.train + " · " + time), node("span", ref.from + " → " + ref.to +
          (ref.target_listed ? " · 目标日已查到时刻" : "")));
        list.append(entry);
      }
      section.append(list);
    }
    parent.append(section);
  }
}

function showOffers(root, result, save) {
  const pages = new Map();
  const tabs = node("div", null, "offer-tabs");
  tabs.setAttribute("role", "group");
  tabs.setAttribute("aria-label", "方案分类");
  const list = node("div");
  const answer = root.querySelector(".answer");
  const results = root.closest(".offers");
  const pane = root.closest(".route-pane");
  const pager = node("div", null, "offer-pages");
  pager.setAttribute("aria-live", "polite");
  const counts = { recommended: result.options?.length || 0, ...result.counts };
  const expiresAt = Date.parse(result.expires_at);
  let pending,
    invalidated = false;
  const expired = () => invalidated || expiresAt <= Date.now();
  const fresh = () => {
    if (expired()) throw new Error("报价已失效，请重新查询。");
  };
  async function display(key, page = pages.get(key) || 1) {
    // Keep the scroll range while the list is empty and when the next page is shorter.
    if (pending) {
      const visibleHeight = pane.getBoundingClientRect().bottom - results.getBoundingClientRect().top;
      results.style.minHeight = Math.max(0, Math.ceil(visibleHeight)) + "px";
    }
    pending?.abort();
    const controller = new AbortController();
    pending = controller;
    const current = () => !controller.signal.aborted && tabs.isConnected;
    for (const button of tabs.children) press(button, button.value === key);
    if (answer) answer.hidden = key !== "recommended";
    pager.replaceChildren();
    list.replaceChildren();
    let offers;
    try {
      fresh();
      if (key === "recommended") {
        offers = result.options;
      } else {
        pager.textContent = "正在加载" + categories[key] + "…";
        offers = await loadOfferPage(result, key, page, api, controller.signal);
      }
      if (!current()) return;
      fresh();
    } catch (err) {
      if (!current()) return;
      if (err.status === 400) invalidated = true;
      const message = expired()
        ? "报价已失效，请重新查询。"
        : err.status === 429
          ? "切换过于频繁，请稍后重试。"
          : "方案加载失败。";
      pager.replaceChildren(node("span", message));
      if (!expired()) pager.append(action("重试", () => display(key, page)));
      return;
    }
    pages.set(key, page);
    pager.replaceChildren();
    for (const offer of offers) {
      const row = details({ ...offer, queried_at: result.queried_at });
      row.append(
        action("选用并保存", async () => {
          fresh();
          await save({ ...offer, queried_at: result.queried_at });
        }),
      );
      list.append(row);
    }
    const total = Math.ceil(counts[key] / 10);
    if (total > 1) {
      const previous = action("上一页", () => display(key, page - 1));
      const next = action("下一页", () => display(key, page + 1));
      previous.disabled = page === 1;
      next.disabled = page === total;
      const number = choices(
        Array.from({ length: total }, (_, i) => [i + 1, i + 1 + " / " + total]),
        page,
      );
      number.setAttribute("aria-label", "页码");
      number.onchange = readable(() => display(key, Number(number.value)));
      pager.append(previous, number, next);
    }
  }
  for (const [key, title] of Object.entries(categories)) {
    if (!counts[key]) continue;
    const button = action(title + " " + counts[key], () => display(key));
    button.value = key;
    tabs.append(button);
  }
  if (!tabs.children.length) return;
  if (tabs.children.length === 4) tabs.classList.add("two-columns");
  root.append(tabs, pager, list);
  if (answer) tabs.after(answer);
  const first = tabs.firstChild.value;
  return display(first);
}

const travelDate = new Intl.DateTimeFormat("zh-CN", { timeZone: "Asia/Shanghai", dateStyle: "long" });
function appendFlightCharges(panel, leg) {
  const charges = flightCharges(leg);
  if (!charges) return;
  const line = node("p", null, "flight-charges");
  for (const [label, fen] of charges) {
    line.append(node("span", label + " " + money(fen)));
  }
  panel.append(line);
}

function details(o) {
  const panel = node("details", null, "offer");
  const first = o.legs[0],
    last = o.legs.at(-1);
  const summary = node("summary");
  const day = (t) => Math.floor((Date.parse(t) + 8 * 3600000) / 86400000);
  const time = (t) => clock.format(new Date(t)).slice(-5);
  const extra = day(last.arrives) - day(first.departs);
  const line = node("span", null, "offer-line");
  const breakdown = fareBreakdown(o);
  line.append(
    node("strong", time(first.departs) + " → " + time(last.arrives) + (extra ? " +" + extra + "天" : "")),
    node("strong", (o.legs.length > 1 ? "票价 " : "") + money(o.fare_fen), breakdown ? "fare-total" : ""),
  );
  if (breakdown) line.append(node("strong", breakdown, "fare-parts"));
  summary.append(
    line,
    node("span", (first.from.name || first.from.id) + " → " + (last.to.name || last.to.id)),
    node(
      "span",
      [
        o.legs.map((l) => l.id).join(" / "),
        o.legs.length > 1 ? "中转 " + (o.legs.length - 1) + " 次" : first.seat,
        duration(o.elapsed_minutes),
      ]
        .filter(Boolean)
        .join(" · "),
      "muted",
    ),
  );
  panel.append(summary);
  if (o.legs.length === 1) {
    panel.append(
      node(
        "p",
        [first.source, travelDate.format(new Date(first.departs)) + "出发"].filter(Boolean).join(" · "),
      ),
    );
    appendFlightCharges(panel, first);
  } else {
    for (const [i, l] of o.legs.entries()) {
      const heading = node("div", null, "leg-heading");
      heading.append(
        node("strong", [l.id, l.seat, l.source].filter(Boolean).join(" · ")),
        node("strong", money(l.fare_fen)),
      );
      const route = node("p", (l.from.name || l.from.id) + " → " + (l.to.name || l.to.id));
      route.append(
        node("br"),
        clock.format(new Date(l.departs)) + " 至 " + clock.format(new Date(l.arrives)),
      );
      panel.append(heading, route);
      appendFlightCharges(panel, l);
      if (o.connections?.[i]) {
        const c = o.connections[i];
        let line =
          cityName(l.to.city) +
          (c.extended_stay ? " 停留 " : c.travel_minutes ? " 跨站换乘 " : " 同站换乘 ") +
          duration(c.wait_minutes) +
          "，预留 " +
          c.buffer_minutes +
          " 分钟";
        if (c.travel_minutes) line += "，预计跨站接驳 " + c.travel_minutes + " 分钟";
        if (c.fare_fen > 0) line += "（含接驳费 " + money(c.fare_fen) + "）";
        else if (c.travel_minutes) line += "（接驳费另计）";
        panel.append(node("p", line, "muted"));
      }
    }
  }
  const alerts = (o.reasons || [])
    .map((reason) => reason.replace(/ \+\d+ 分钟$/, ""))
    .filter((reason) => !["中转", "跨站接驳", "偏好直达", "携带行李"].includes(reason));
  if (alerts.length) panel.append(node("p", [...new Set(alerts)].join("，"), "warning"));
  if (o.queried_at) panel.append(node("p", "报价时间 " + clock.format(new Date(o.queried_at))));
  return panel;
}
function choices(pairs, value) {
  const select = node("select");
  for (const [v, text] of pairs) select.append(new Option(text, v));
  select.value = value;
  return select;
}
let drawn = -1;
document.addEventListener("trip:focus", ({ detail }) => {
  if (detail.page === "map" && detail.id && detail.id !== selected) {
    selected = detail.id;
    drawn = -1;
  }
});
function draw(previousSummary) {
  drawn = work.version;
  let serial = ++generation;
  const root = byId("route-work"),
    w = content();
  root.replaceChildren();
  root.parentElement.scrollTop = 0;
  pickCity = applyArea = null;
  for (const option of byId("journey-pick").options) {
    if (option.value.startsWith("boundary")) option.hidden = true;
  }
  if (state.page !== "map") return;
  if (byId("journey-pick").value.startsWith("boundary")) byId("journey-pick").value = "";
  const stops = w.visits || [],
    path = [w.origin, ...stops.map((v) => v.city), ...(w.return ? [w.origin] : [])]
      .map((id) => work.cities.find((c) => c.id === id))
      .filter(Boolean);
  let mapArea = [];
  function updateMap() {
    setJourneyMap({ cities: work.cities, path, area: mapArea, role: byId("journey-pick").value });
  }
  updateMap();
  focusJourneyMap(path);
  byId("journey-pick").onchange = updateMap;
  if (!stops.length || !w.origin || work.id === "new") {
    root.append(
      node("h2", "交通方案"),
      node("p", "添加出发城市和停留城市后，即可分段查询车票和机票。", "muted"),
      action(work.id === "new" ? "创建行程" : "编辑行程", editTrip, true),
    );
    return;
  }
  const legs = routeSegments(w);
  const leg = legs.find((l) => l.key === selected) || legs[0];
  selected = leg.key;
  const segment = choices(
    legs.map((l) => [l.key, (l.key === "return" ? "返程 · " : "") + cityName(l.a) + " → " + cityName(l.b)]),
    selected,
  );
  field(root, "交通段", segment);
  segment.onchange = () => {
    selected = segment.value;
    draw();
  };
  const saved = w.tickets?.[selected];
  if (saved) {
    root.append(node("h2", "已选方案"), details(saved));
  }
  const prefs = w.routes?.[selected] || {},
    form = node("form");
  root.append(form);
  const selectedFields = explicitFields(prefs, w.hour_value);
  const earliest = leg.earliest || "",
    latest = leg.latest || "";
  const timeWindow = routeBounds(leg, prefs);
  if (earliest || latest)
    form.append(
      node(
        "p",
        "行程限制 · " + [
          earliest ? "最早出发 " + earliest.replace("T", " ") : "",
          latest ? "最晚抵达 " + latest.replace("T", " ") : "",
        ]
          .filter(Boolean)
          .join("\n"),
      ),
    );
  const day = field(
    form,
    "查询日期",
    input(
      "date",
      prefs.date ||
        (leg.key === "return" && w.return_by === "arrive" && timeWindow.latest
          ? timeWindow.latest : timeWindow.earliest || timeWindow.latest).slice(0, 10),
    ),
  );
  day.required = true;
  const grid = node("div", null, "fields");
  form.append(grid);
  let transport = prefs.transport || "";
  const modes = node("div", null, "switch");
  modes.setAttribute("role", "group");
  modes.setAttribute("aria-label", "交通方式");
  for (const [value, title] of [
    ["", "火车和飞机"],
    ["rail", "火车"],
    ["flight", "飞机"],
  ]) {
    const b = action(title, () => {
      selectedFields.add("transport");
      transport = value;
      if (transport) mixed.checked = false;
      for (const button of modes.children) press(button, button === b);
      invalidate();
    });
    b.value = value;
    press(b, transport === value);
    modes.append(b);
  }
  grid.before(modes);
  const order = field(
    grid,
    "排序",
    choices(
      [
        ["value", "综合性价比"],
        ["price", "价格优先"],
        ["time", "时间优先"],
      ],
      prefs.order || "value",
    ),
  );
  const hour = field(form, "节省 1 小时愿意多付（元）", input("number", w.hour_value ?? 40));
  hour.min = 0;
  hour.max = 10000;
  const via = field(form, "指定中转城市", input("text", cityName(prefs.via || prefs.preferred_via)));
  via.setAttribute("list", "city-catalog");
  via.placeholder = "自动选择";
  const transfer = field(form, "允许中转", input("checkbox"));
  transfer.parentNode.className = "check";
  transfer.checked = !!prefs.transfer;
  const softVia = field(form, "优先经过，允许其他中转城市", input("checkbox"));
  const mixed = field(form, "优先空铁联运", input("checkbox"));
  softVia.checked = !!prefs.preferred_via;
  mixed.checked = !!prefs.prefer_air_rail;
  softVia.parentNode.className = mixed.parentNode.className = "check";
  let freeArea = prefs.area || [];
  const areaControls = node("div", null, "route-boundaries");
  const boundaryFields = node("div", null, "fields");
  const boundaryInputs = ["第一侧边界城市", "另一侧边界城市"].map((label, index) => {
    const boundary = field(boundaryFields, label, input("text", cityName(prefs.boundaries?.[index])));
    boundary.setAttribute("list", "city-catalog");
    boundary.onchange = () => updateBoundaries();
    return boundary;
  });
  const chooseBoundary = action("选择中转城市范围", () => {
    transfer.checked = true;
    selectedFields.add("transfer");
    showBoundaries = true;
    updateBoundaries();
    selectBoundary(0);
    invalidate();
    if (matchMedia("(max-width:767px)").matches) byId("view-map").click();
    else boundaryInputs[0].focus();
  });
  const removeBoundary = action("移除选区", () => {
    selectedFields.delete("area");
    showBoundaries = false;
    freeArea = [];
    boundaryInputs.forEach((input) => {
      input.value = "";
    });
    if (byId("journey-pick").value.startsWith("boundary")) byId("journey-pick").value = "";
    updateBoundaries();
    invalidate();
  });
  let showBoundaries = Boolean(prefs.boundaries?.length);
  const areaActions = node("div", null, "actions");
  const areaStatus = node("p");
  areaStatus.setAttribute("role", "status");
  areaActions.append(chooseBoundary, removeBoundary);
  areaControls.append(areaActions, boundaryFields, areaStatus);
  form.append(areaControls);

  const boundaryRoles = ["boundary-one", "boundary-two"];
  function selectBoundary(index) {
    byId("journey-pick").value = boundaryRoles[index] || "";
    updateMap();
  }
  function selectedBoundaries() {
    if (!transfer.checked || !showBoundaries) return [];
    return boundaryInputs.map((input) => cityID(input.value));
  }
  function boundaryPolygon(ids) {
    if (ids.length !== 2 || ids.includes("")) return [];
    const [a, first, b, second] = [leg.a, ids[0], leg.b, ids[1]].map((id) =>
      work.cities.find((city) => city.id === id),
    );
    if (!a || !first || !b || !second) return [];
    const side = (point) => (b.lng - a.lng) * (point.lat - a.lat) - (b.lat - a.lat) * (point.lng - a.lng);
    return side(first) * side(second) < -1e-16 ? [a, first, b, second] : [];
  }
  function updateBoundaries() {
    boundaryFields.hidden = !transfer.checked || !showBoundaries;
    chooseBoundary.hidden = !transfer.checked || showBoundaries;
    removeBoundary.hidden = !transfer.checked || (!showBoundaries && !freeArea.length);
    areaStatus.hidden = !transfer.checked || (!showBoundaries && !freeArea.length);
    for (const role of boundaryRoles)
      byId("journey-pick").querySelector(`[value="${role}"]`).hidden = boundaryFields.hidden;
    if (boundaryFields.hidden && byId("journey-pick").value.startsWith("boundary"))
      byId("journey-pick").value = "";
    let ids = [];
    try {
      ids = selectedBoundaries();
    } catch {
      /* Draft values remain editable. */
    }
    const polygon = boundaryPolygon(ids);
    mapArea = transfer.checked ? (showBoundaries ? polygon : freeArea) : [];
    areaStatus.textContent = showBoundaries
      ? polygon.length
        ? "中转城市须在选区内。"
        : "在起终点连线两侧各选一座城市。"
      : freeArea.length
        ? "中转城市须在选区内。"
        : "";
    areaStatus.hidden ||= !areaStatus.textContent;
    updateMap();
    if (mapArea.length) focusJourneyMap([...path, ...mapArea]);
  }
  transfer.onchange = updateBoundaries;
  updateBoundaries();
  pickCity = (id, role) => {
    changeGroup.open = true;
    const index = boundaryRoles.indexOf(role);
    if (index !== -1) {
      selectedFields.add("area");
      boundaryInputs[index].value = cityName(id);
      updateBoundaries();
      selectBoundary(index === 0 ? 1 : -1);
    } else {
      selectedFields.add("transfer");
      selectedFields.add("via");
      via.value = cityName(id);
      transfer.checked = true;
      updateBoundaries();
    }
    invalidate();
  };
  applyArea = () => {
    changeGroup.open = true;
    selectedFields.add("transfer");
    if (state.area?.length) selectedFields.add("area");
    else selectedFields.delete("area");
    freeArea = structuredClone(state.area);
    showBoundaries = false;
    boundaryInputs.forEach((input) => {
      input.value = "";
    });
    transfer.checked = true;
    updateBoundaries();
    invalidate();
  };
  const conditions = document.createDocumentFragment();
  const extraDeparture = prefs.earliest && prefs.earliest > earliest ? prefs.earliest : "";
  const extraArrival = prefs.latest && (!latest || prefs.latest < latest) ? prefs.latest : "";
  const depart = field(conditions, earliest ? "再限定最早出发" : "最早出发", input("datetime-local", extraDeparture));
  const arrive = field(conditions, latest ? "再限定最晚抵达" : "最晚抵达", input("datetime-local", extraArrival));
  depart.min = earliest;
  arrive.max = latest;
  const budget = field(
    conditions,
    "总票价上限（元）",
    input("number", prefs.budget_fen ? prefs.budget_fen / 100 : ""),
  );
  budget.min = 0;
  budget.step = "0.01";
  const seats = seatPicker("可选席别或舱位", prefs.seats?.length ? prefs.seats : prefs.preferred_seats);
  const softSeat = field(conditions, "优先这些席别，保留其他选择", input("checkbox"));
  softSeat.checked = !!prefs.preferred_seats?.length;
  softSeat.parentNode.className = "check";
  const maxChanges = field(
    conditions,
    "最多中转",
    choices(
      [
        ["1", "一次"],
        ["2", "两次"],
      ],
      String(prefs.max_transfers || 1),
    ),
  );
  const minWait = field(conditions, "最短中转（分钟）", input("number", prefs.min_wait || ""));
  minWait.min = 0;
  minWait.max = 360;
  const maxWait = field(conditions, "最长中转（分钟）", input("number", prefs.max_wait || ""));
  maxWait.min = 1;
  maxWait.max = 360;
  maxWait.placeholder = "360";
  const extended = field(conditions, "长时间停留（最多 24 小时）", input("checkbox"));
  extended.parentNode.className = "check";
  extended.checked = !!prefs.extended_stay;
  extended.onchange = () => {
    if (extended.checked) {
      softVia.checked = false;
      if (!minWait.value) minWait.value = 240;
      if (!maxWait.value) maxWait.value = 720;
    } else {
      if (!selectedFields.has("min_wait") || +minWait.value > 360) minWait.value = "";
      if (!selectedFields.has("max_wait") || +maxWait.value > 360) maxWait.value = "";
    }
    invalidate();
  };
  const perRide = field(conditions, "分程设置时间和席别", input("checkbox"));
  perRide.parentNode.className = "check";
  perRide.checked = !!prefs.leg_windows?.length;
  const rides = Array.from({ length: 3 }, (_, i) => {
    const row = node("div", null, "ride-window");
    const title = node("strong", "第" + (i + 1) + "程");
    const times = node("div", null, "fields");
    row.append(title, times);
    const controls = {};
    for (const [name, label] of [
      ["depart_from", "最早出发"],
      ["depart_to", "最晚出发"],
      ["arrive_from", "最早抵达"],
      ["arrive_to", "最晚抵达"],
    ]) {
      controls[name] = field(times, label, input("time"));
    }
    const overnight = field(row, "次日到达", input("checkbox"));
    overnight.parentNode.className = "check";
    const seat = seatPicker("本程席别或舱位");
    row.append(seat.element);
    function set(w = {}) {
      for (const [key, el] of Object.entries(controls)) el.value = w[key] || "";
      overnight.checked = !!w.overnight;
      seat.set(w.seats);
    }
    set(prefs.leg_windows?.[i]);
    return {
      row,
      title,
      seat,
      set,
      read: () => ({
        ...Object.fromEntries(Object.entries(controls).map(([k, v]) => [k, v.value])),
        overnight: overnight.checked,
        seats: seat.read(),
      }),
    };
  });
  const flags = {};
  for (const [key, label] of [
    ["luggage", "携带大件行李"],
    ["prefer_direct", "偏好直达"],
    ["avoid_early", "尽量避开早班"],
  ]) {
    const el = field(conditions, label, input("checkbox"));
    el.checked = !!prefs[key];
    el.parentNode.className = "check";
    flags[key] = el;
  }
  const enable = field(form, "让助手参与查票和比较", input("checkbox"));
  enable.parentNode.className = "check";
  const respect = field(form, "按照当前选择要求搜索", input("checkbox"));
  respect.parentNode.className = "check";
  const notes = field(form, "其他要求", node("textarea"));
  notes.rows = 2;
  notes.value = prefs.notes || "";
  notes.placeholder = "例如：允许中转，优先经徐州，预算 800 元";
  respect.title = "勾选后保留已选条件，助手只补充空缺";
  const door = field(form, "结合住宿位置分析接驳", input("checkbox"));
  door.parentNode.className = "check";
  function assistantFields() {
    respect.parentNode.hidden = door.parentNode.hidden = notes.parentNode.hidden = !enable.checked;
    day.required = !enable.checked || !notes.value.trim();
  }
  enable.onchange = assistantFields;
  assistantFields();
  const tags = node("div", null, "tags");
  grid.before(tags);
  function group(title, ...elements) {
    const section = node("details");
    section.append(node("summary", title), ...elements);
    form.append(section);
    return section;
  }
  const changeGroup = group(
    "中转设置",
    transfer.parentNode,
    via.parentNode,
    extended.parentNode,
    softVia.parentNode,
    mixed.parentNode,
    areaControls,
    maxChanges.parentNode,
    minWait.parentNode,
    maxWait.parentNode,
  );
  group("分程要求", perRide.parentNode, ...rides.map((r) => r.row));
  group(
    "时间与预算",
    budget.parentNode,
    hour.parentNode,
    depart.parentNode,
    arrive.parentNode,
    flags.avoid_early.parentNode,
  );
  const seatInventory = node("p", null, "seat-inventory");
  seatInventory.setAttribute("role", "status");
  seatInventory.hidden = true;
  group("席别与行李", seats.element, softSeat.parentNode, seatInventory, flags.luggage.parentNode);
  group(
    "更多偏好",
    flags.prefer_direct.parentNode,
    enable.parentNode,
    respect.parentNode,
    notes.parentNode,
    door.parentNode,
  );

  const controlsByField = new Map([
    [day, "date"],
    [order, "order"],
    [hour, "hour_value"],
    [transfer, "transfer"],
    [extended, "extended_stay"],
    [perRide, "leg_windows"],
    ...rides.flatMap(({ row }) => [...row.querySelectorAll("input")].map((el) => [el, "leg_windows"])),
    [via, "via"],
    [softVia, "via"],
    [mixed, "prefer_air_rail"],
    [depart, "earliest"],
    [arrive, "latest"],
    [budget, "budget_fen"],
    [softSeat, "seats"],
    [minWait, "min_wait"],
    [maxWait, "max_wait"],
    [maxChanges, "max_transfers"],
    ...boundaryInputs.map((el) => [el, "area"]),
    ...Object.entries(flags).map(([name, el]) => [el, name]),
  ]);
  function recordInput(el) {
    const key = seats.element.contains(el) ? "seats"
      : rides.some((r) => r.seat.element.contains(el)) ? "leg_windows" : controlsByField.get(el);
    if (!key) return;
    if (key === "seats") {
      if (seats.read().length) selectedFields.add(key);
      else {
        softSeat.checked = false;
        selectedFields.delete(key);
      }
      return;
    }
    if (key !== "leg_windows" && el.type !== "checkbox" && !el.value.trim()) selectedFields.delete(key);
    else selectedFields.add(key);
    if (el === via && !el.value.trim()) softVia.checked = false;
  }

  grid.className = "order";
  function rideCount() {
    return !transfer.checked ? 1 : extended.checked ? 2 : Number(maxChanges.value) + 1;
  }
  function summarize() {
    const selectedSeats = seats.read();
    seats.setTransport(transport);
    for (const { seat } of rides) seat.setTransport(transport);
    const stay = transfer.checked && extended.checked;
    extended.parentNode.hidden = !transfer.checked;
    via.placeholder = stay ? "请选择停留城市" : "自动选择";
    minWait.max = maxWait.max = stay ? 1440 : 360;
    maxWait.placeholder = stay ? "1440" : "360";
    minWait.parentNode.firstChild.textContent = stay ? "最短停留（分钟）" : "最短中转（分钟）";
    maxWait.parentNode.firstChild.textContent = stay ? "最长停留（分钟）" : "最长中转（分钟）";
    minWait.disabled = maxWait.disabled = !transfer.checked;
    for (const [i, ride] of rides.entries()) {
      ride.row.hidden = !perRide.checked || i >= rideCount();
      const stops =
        rideCount() === 2 && via.value && !softVia.checked
          ? [cityName(leg.a), via.value, cityName(leg.b)]
          : [];
      ride.title.textContent =
        "第" + (i + 1) + "程" + (stops[i + 1] ? " · " + stops[i] + " → " + stops[i + 1] : "");
    }
    const labels = [
      transfer.checked
        ? via.value
          ? (softVia.checked ? "优先经 " : "经 ") + via.value
          : "最多中转 " + maxChanges.value + " 次"
        : (!enable.checked || (respect.checked && selectedFields.has("transfer"))) && "仅直达",
      stay && "停留 " + stayLabel(Number(minWait.value), Number(maxWait.value)),
      perRide.checked && "分程设置",
      transfer.checked && mapArea.length && "限定选区",
      budget.value && "≤ ¥" + budget.value,
      selectedSeats.length > 3 ? "已选 " + selectedSeats.length + " 种席别"
        : selectedSeats.length && (softSeat.checked ? "优先" : "") + selectedSeats.join("、"),
      transfer.checked && mixed.checked && "优先空铁联运",
      flags.luggage.checked && "大件行李",
      flags.avoid_early.checked && "避开早班",
      flags.prefer_direct.checked && "偏好直达",
      enable.checked && (respect.checked ? "表单优先" : "描述优先"),
    ];
    softVia.parentNode.hidden = stay || !transfer.checked || !via.value.trim();
    mixed.parentNode.hidden = !transfer.checked || !!transport;
    softSeat.parentNode.hidden = !selectedSeats.length;
    assistantFields();
    tags.replaceChildren(...labels.filter(Boolean).map((t) => node("span", t, "tag")));
    for (const el of [via, minWait, maxWait]) el.parentNode.hidden = !transfer.checked;
    maxChanges.parentNode.hidden = !transfer.checked || stay;
  }
  summarize();
  form.addEventListener("change", summarize);
  const controls = node("div", null, "actions route-actions"),
    submit = node("button", "查询交通方案", "primary");
  form.append(controls);
  const readPrefs = () => {
    const boundaries = selectedBoundaries();
    if (boundaries.length && !boundaryPolygon(boundaries).length)
      throw new Error("请在起终点连线两侧各选一座边界城市。");
    const classes = seats.read();
    const stop = transfer.checked ? cityID(via.value) : "";
    if (transfer.checked && extended.checked && !stop) throw new Error("请选择停留城市。");
    const transferFields = [
      "extended_stay",
      "via",
      "area",
      "max_transfers",
      "min_wait",
      "max_wait",
      "prefer_air_rail",
    ];
    return {
      explicit_fields: [...selectedFields].filter((k) => transfer.checked || !transferFields.includes(k)),
      date: day.value,
      earliest: depart.value,
      latest: arrive.value,
      transport,
      order: order.value,
      transfer: transfer.checked,
      extended_stay: transfer.checked && extended.checked,
      leg_windows: perRide.checked ? normalizeWindows(rides.slice(0, rideCount()).map((r) => r.read())) : [],
      via: softVia.checked ? "" : stop,
      preferred_via: softVia.checked ? stop : "",
      prefer_air_rail: transfer.checked && !transport && mixed.checked,
      boundaries,
      area: transfer.checked && !boundaries.length ? freeArea : [],
      notes: notes.value,
      budget_fen: Math.round(Number(budget.value) * 100),
      seats: softSeat.checked ? [] : classes,
      preferred_seats: softSeat.checked ? classes : [],
      max_transfers: transfer.checked ? rideCount() - 1 : 0,
      min_wait: transfer.checked ? Number(minWait.value) : 0,
      max_wait: transfer.checked ? Number(maxWait.value) : 0,
      ...Object.fromEntries(Object.entries(flags).map(([key, el]) => [key, el.checked])),
    };
  };
  function applyConditions(values, changed) {
    day.value = values.date;
    transport = values.transport;
    for (const button of modes.children) press(button, button.value === transport);
    order.value = values.order;
    hour.value = values.hour_value;
    depart.value = values.earliest;
    arrive.value = values.latest;
    budget.value = values.budget_fen ? values.budget_fen / 100 : "";
    softSeat.checked = !!values.preferred_seats.length;
    seats.set(softSeat.checked ? values.preferred_seats : values.seats);
    transfer.checked = values.transfer;
    extended.checked = values.extended_stay;
    perRide.checked = values.leg_windows.length > 0;
    rides.forEach((r, i) => r.set(values.leg_windows[i]));
    softVia.checked = !!values.preferred_via;
    via.value = cityName(values.via || values.preferred_via);
    mixed.checked = values.prefer_air_rail;
    maxChanges.value = values.max_transfers || 1;
    minWait.value = values.min_wait || "";
    maxWait.value = values.max_wait || "";
    for (const [key, el] of Object.entries(flags)) el.checked = values[key];
    freeArea = values.area;
    showBoundaries = values.boundaries.length > 0;
    boundaryInputs.forEach((el, i) => {
      el.value = cityName(values.boundaries[i]);
    });
    for (const key of changed) {
      if (
        (key === "via" && !via.value) ||
        (key === "seats" && !seats.read().length) ||
        (key === "area" && !showBoundaries && !freeArea.length) ||
        (!values[key] && ["earliest", "latest", "min_wait", "max_wait", "budget_fen"].includes(key))
      )
        selectedFields.delete(key);
      else selectedFields.add(key);
    }
    updateBoundaries();
    summarize();
  }
  const withPrefs = () => ({
    ...w,
    hour_value: Number(hour.value),
    routes: { ...w.routes, [leg.key]: readPrefs() },
  });
  controls.append(
    submit,
    action("保存偏好", async () => {
      if (form.reportValidity()) await saveWorkspace(withPrefs());
    }),
    action("编辑行程", editTrip),
  );
  if (legs.length > 1) {
    controls.append(
      action("查询已保存的全部交通段", async () => {
        invalidate();
        const version = serial;
        status.textContent = "正在查询各段票源…";
        const response = await assist("all", "", "", {}, () => version === generation).finally(() => {
          if (version === generation) status.textContent = "";
        });
        if (!response || version !== generation) return;
        renderItinerary(response.itinerary);
      }),
    );
  }
  function renderItinerary(summary) {
    results.append(
      node(
        "h2",
        summary.complete
          ? "分段首选合计 ¥" + summary.total_fen / 100 + " · " + duration(summary.travel_minutes)
          : "部分路段待确认",
      ),
    );
    for (const part of summary.segments || []) {
      const section = node("section");
      const segment = legs.find((item) => item.key === part.id);
      if (!segment) continue;
      section.append(
        node(
          "h3",
          cityName(segment.a) + " → " + cityName(segment.b) + (w.tickets?.[part.id] ? " · 已选" : ""),
        ),
      );
      if (part.error) section.append(node("p", part.error));
      else {
        const r = part.result;
        const message = resultMessage(r);
        const preview = node("div");
        if (message) section.append(node("p", message));
        showRailNotices(section, r);
        for (const offer of (r.options || []).slice(0, 3)) preview.append(details(offer));
        section.append(preview);
        if (r.options?.length || r.snapshot) {
          const expand = action("查看全部方案", async () => {
            const full = node("div");
            section.append(full);
            try {
              await showOffers(full, r, async (offer) => {
                const saved = await saveWorkspace({ ...w, tickets: { ...w.tickets, [part.id]: offer } });
                if (saved && saved === work.record && state.page === "map") draw(summary);
              });
              preview.remove();
              expand.remove();
              section.scrollIntoView({ block: "start" });
            } catch (err) {
              full.remove();
              throw err;
            }
          });
          section.append(expand);
        }
      }
      section.append(
        action("打开此段", () => {
          selected = part.id;
          draw();
        }),
      );
      results.append(section);
    }
  }
  const roleActions = node("div", null, "actions");
  const promote = action("设为旅行城市", async () => {
    const city = cityID(via.value);
    if (!city || city === leg.a || city === leg.b) throw new Error("请先指定不同于起终点的中转城市。");
    const index = leg.key === "return" ? stops.length : stops.findIndex((v) => v.id === leg.key);
    if (
      !(await ask(
        "将 " + cityName(city) + " 加为独立停留，并拆分本段。原段的选票和中转限制会清除，需重新查票。",
      ))
    )
      return;
    const next = structuredClone(w),
      id = crypto.randomUUID();
    next.visits.splice(index, 0, { id, city });
    next.routes ||= {};
    next.routes[id] = { date: day.value };
    delete next.routes[leg.key];
    delete next.tickets?.[leg.key];
    await saveWorkspace(next);
  });
  roleActions.append(promote);
  const visitIndex = stops.findIndex((v) => v.id === leg.key);
  if (visitIndex >= 0 && (visitIndex < stops.length - 1 || (w.return && stops.length > 1))) {
    roleActions.append(
      action("设为中转城市", async () => {
        const stop = stops[visitIndex],
          nextKey = stops[visitIndex + 1]?.id || "return";
        const destination = stops[visitIndex + 1]?.city || w.origin;
        if (destination === leg.a || stop.city === leg.a || stop.city === destination)
          throw new Error("合并后的起点、终点和中转城市需不同。");
        if (
          !(await ask(
            "将 " +
              cityName(stop.city) +
              " 改为普通中转？将移除该次停留的住宿、" +
              (stop.days?.length || 0) +
              " 天安排及到离时间，并清除相邻两段的选票和查询偏好。",
          ))
        )
          return;
        const next = structuredClone(w);
        next.visits.splice(visitIndex, 1);
        next.routes ||= {};
        delete next.routes[leg.key];
        delete next.tickets?.[leg.key];
        delete next.tickets?.[nextKey];
        next.routes[nextKey] = { date: day.value, transfer: true, via: stop.city };
        await saveWorkspace(next);
      }),
    );
  }
  const convert = node("details");
  convert.append(node("summary", "调整旅行停留与中转"), roleActions);
  changeGroup.append(convert);
  const status = node("p");
  status.setAttribute("role", "status");
  const results = node("div", null, "offers");
  root.append(status, results);
  if (previousSummary) {
    renderItinerary(previousSummary);
    results.scrollIntoView({ block: "start" });
  }
  function invalidate() {
    summarize();
    serial = ++generation;
    results.style.minHeight = "";
    results.replaceChildren();
    status.textContent = "";
    seatInventory.hidden = true;
    submit.disabled = false;
  }
  form.oninput = (event) => {
    recordInput(event.target);
    invalidate();
  };
  form.addEventListener("change", (event) => recordInput(event.target));
  form.onsubmit = readable(async (e) => {
    e.preventDefault();
    invalidate();
    const requestID = serial,
      prefs = readPrefs();
    submit.disabled = true;
    status.textContent = "正在查询票源…";
    status.scrollIntoView({ block: "nearest" });
    try {
      let answer;
      if (enable.checked) {
        answer = await assist(
          "route",
          notes.value,
          "",
          {
            segment_id: leg.key,
            preferences: prefs,
            hour_value: Number(hour.value),
            door: door.checked,
            respect_form: respect.checked,
          },
          () => requestID === generation,
        );
        if (!answer) return;
      }
      const r =
        answer?.search ||
        (await api("/agent/journeys/search", {
          method: "POST",
          body: {
            ...prefs,
            mode: prefs.transfer ? "transfer" : "direct",
            origin: leg.a,
            destination: leg.b,
            dates: [prefs.date],
            hour_value: Number(hour.value),
            ...routeBounds(leg, prefs),
          },
        }));
      if (requestID !== generation) return;
      if (r.available_seats) {
        seats.discover(r.available_seats);
        for (const { seat } of rides) seat.discover(r.available_seats);
        const seatsFound = [...(r.available_seats.rail || []), ...(r.available_seats.flight || [])];
        if (seatsFound.length) {
          seatInventory.textContent = "本次票源有票 · " + seatsFound.join("、");
          seatInventory.hidden = false;
        }
      }
      if (r.replanned) results.append(node("p", "已扩大中转城市搜索范围。"));
      if (answer?.message) {
        const message = node("div", null, "answer");
        markdown(message, answer.message);
        results.append(message);
      }
      showRailNotices(results, r);
      if (r.applied) {
        const applied = routeValues(r.applied, earliest, latest);
        const changes = changedFields({ ...prefs, hour_value: Number(hour.value) }, applied);
        const row = node("div", null, "applied-conditions");
        row.append(node("span", "本次条件 · " + describeConditions({ ...applied, earliest: r.applied.earliest, latest: r.applied.latest }, cityName)));
        for (const text of describeWindows(applied)) row.append(node("div", text));
        if (changes.length) {
          const apply = action("应用本次条件", () => {
            applyConditions(applied, changes);
            apply.replaceWith(node("span", "已回填，尚未保存", "muted"));
          });
          apply.className = "text";
          row.append(apply);
        }
        results.append(row);
      }
      for (const issue of r.check?.issues || [])
        if (issue.code !== "no_offer") results.append(node("p", issue.message));
      status.textContent = resultMessage(r);
      await showOffers(results, r, (offer) => {
        const next = withPrefs();
        next.tickets = { ...w.tickets, [leg.key]: offer };
        return saveWorkspace(next);
      });
    } catch (err) {
      if (requestID === generation) status.textContent = err.message;
    } finally {
      if (requestID === generation) submit.disabled = false;
    }
  });
}
document.addEventListener("trip:workspace", () => {
  if (work.version !== drawn) {
    if (state.page === "map") draw();
    else {
      generation++;
      pickCity = applyArea = null;
      byId("route-work").replaceChildren();
      setJourneyMap({ cities: [], path: [], area: [], role: "" });
    }
  }
});
document.addEventListener(
  "trip:journey-city",
  readable(async (e) => {
    const role = byId("journey-pick").value;
    if (role === "via" || role.startsWith("boundary")) pickCity?.(e.detail, role);
    else if (role) await pickEndpoint(e.detail, role);
  }),
);
document.addEventListener("trip:route-area", () => applyArea?.());
