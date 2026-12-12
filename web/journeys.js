import { api, byId, node, notice, readable, state } from "./state.js";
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
function label(o) {
  return (
    "¥" +
    (o.fare_fen / 100).toLocaleString("zh-CN") +
    " · " +
    duration(o.elapsed_minutes) +
    " · " +
    o.legs.map((l) => l.id).join(" → ")
  );
}
function details(o) {
  const panel = node("details");
  panel.append(node("summary", label(o)));
  for (const [i, l] of o.legs.entries()) {
    panel.append(
      node(
        "p",
        [
          l.source,
          l.id,
          l.seat,
          l.from.name + " → " + l.to.name,
          clock.format(new Date(l.departs)) + " 至 " + clock.format(new Date(l.arrives)),
        ]
          .filter(Boolean)
          .join(" · "),
      ),
    );
    if (o.connections?.[i]) {
      const c = o.connections[i];
      let line = "中转间隔 " + duration(c.wait_minutes) + "，预留 " + c.buffer_minutes + " 分钟";
      if (c.travel_minutes) line += "，预计接驳 " + c.travel_minutes + " 分钟（地面费用另计）";
      panel.append(node("p", line));
    }
  }
  if (o.queried_at) panel.append(node("p", "报价时间 " + clock.format(new Date(o.queried_at))));
  return panel;
}
function choices(pairs, value) {
  const select = node("select");
  for (const [v, text] of pairs) select.append(new Option(text, v));
  select.value = value;
  return select;
}
function draw() {
  let serial = ++generation;
  const root = byId("route-work"),
    w = content();
  root.replaceChildren();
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
      node("p", "添加出发城市和停留城市后，即可分段查询车票和机票。"),
      action("编辑行程", editTrip),
    );
    return;
  }
  const legs = stops.map((v, i) => ({
    key: v.id,
    a: i ? stops[i - 1].city : w.origin,
    b: v.city,
    earliest: i ? stops[i - 1].leave : w.depart_at,
    latest: v.arrive,
  }));
  if (w.return)
    legs.push({
      key: "return",
      a: stops.at(-1).city,
      b: w.origin,
      earliest: w.return_by === "depart" ? w.return_at : stops.at(-1).leave,
      latest: w.return_by === "arrive" ? w.return_at : "",
    });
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
  const earliest = leg.earliest || "",
    latest = leg.latest || "";
  if (earliest || latest)
    form.append(
      node(
        "p",
        [
          earliest ? "最早出发 " + earliest.replace("T", " ") : "",
          latest ? "最晚抵达 " + latest.replace("T", " ") : "",
        ]
          .filter(Boolean)
          .join(" · "),
      ),
    );
  const day = field(
    form,
    "查询日期",
    input(
      "date",
      prefs.date ||
        (leg.key === "return" && w.return_by === "arrive" ? latest : earliest || latest).slice(0, 10),
    ),
  );
  day.required = true;
  const grid = node("div", null, "fields");
  form.append(grid);
  const transport = field(
    grid,
    "交通方式",
    choices(
      [
        ["", "火车和飞机"],
        ["rail", "火车"],
        ["flight", "飞机"],
      ],
      prefs.transport || "",
    ),
  );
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
  const via = field(form, "指定中转城市", input("text", cityName(prefs.via)));
  via.setAttribute("list", "city-catalog");
  via.placeholder = "自动选择";
  const transfer = field(form, "允许中转", input("checkbox"));
  transfer.parentNode.className = "check";
  transfer.checked = !!prefs.transfer;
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
    showBoundaries = true;
    updateBoundaries();
    selectBoundary(0);
    boundaryInputs[0].focus();
  });
  const removeBoundary = action("移除选区", () => {
    showBoundaries = false;
    freeArea = [];
    boundaryInputs.forEach((input) => { input.value = ""; });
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
    const [a, first, b, second] = [leg.a, ids[0], leg.b, ids[1]]
      .map((id) => work.cities.find((city) => city.id === id));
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
    try { ids = selectedBoundaries(); } catch { /* Draft values remain editable. */ }
    const polygon = boundaryPolygon(ids);
    mapArea = transfer.checked ? (showBoundaries ? polygon : freeArea) : [];
    areaStatus.textContent = showBoundaries
      ? (polygon.length ? "中转城市须在选区内。" : "在起终点连线两侧各选一座城市。")
      : freeArea.length ? "中转城市须在选区内。" : "";
    areaStatus.hidden ||= !areaStatus.textContent;
    updateMap();
    if (mapArea.length) focusJourneyMap([...path, ...mapArea]);
  }
  transfer.onchange = updateBoundaries;
  updateBoundaries();
  pickCity = (id, role) => {
    const index = boundaryRoles.indexOf(role);
    if (index !== -1) {
      boundaryInputs[index].value = cityName(id);
      updateBoundaries();
      selectBoundary(index === 0 ? 1 : -1);
    } else {
      via.value = cityName(id);
      transfer.checked = true;
      updateBoundaries();
    }
    invalidate();
  };
  applyArea = () => {
    freeArea = structuredClone(state.area);
    showBoundaries = false;
    boundaryInputs.forEach((input) => { input.value = ""; });
    transfer.checked = true;
    updateBoundaries();
    invalidate();
  };
  const enable = field(form, "让助手比较结果", input("checkbox"));
  enable.parentNode.className = "check";
  const notes = field(form, "其他要求", input("text", prefs.notes));
  notes.parentNode.hidden = true;
  enable.onchange = () => {
    notes.parentNode.hidden = !enable.checked;
  };
  const controls = node("div", null, "actions"),
    submit = node("button", "查询方案", "primary");
  form.append(controls);
  const readPrefs = () => {
    const boundaries = selectedBoundaries();
    if (boundaries.length && !boundaryPolygon(boundaries).length)
      throw new Error("请在起终点连线两侧各选一座边界城市。");
    return {
      date: day.value,
      transport: transport.value,
      order: order.value,
      transfer: transfer.checked,
      via: transfer.checked ? cityID(via.value) : "",
      boundaries,
      area: transfer.checked && !boundaries.length ? freeArea : [],
      notes: notes.value,
    };
  };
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
  const status = node("p");
  status.setAttribute("role", "status");
  const results = node("div");
  root.append(status, results);
  function invalidate() {
    serial = ++generation;
    results.replaceChildren();
    status.textContent = "";
    submit.disabled = false;
  }
  form.oninput = invalidate;
  form.onsubmit = readable(async (e) => {
    e.preventDefault();
    invalidate();
    const requestID = serial,
      prefs = readPrefs();
    submit.disabled = true;
    status.textContent = "正在查询票源…";
    try {
      const r = await api("/agent/journeys/search", {
        method: "POST",
        body: {
          mode: prefs.transfer ? "transfer" : "direct",
          origin: leg.a,
          destination: leg.b,
          dates: [prefs.date],
          via: prefs.via,
          area: prefs.area,
          boundaries: prefs.boundaries,
          transport: prefs.transport,
          order: prefs.order,
          hour_value: Number(hour.value),
          earliest,
          latest,
        },
      });
      if (requestID !== generation) return;
      const options = r.options || [],
        warnings = r.warnings || [];
      status.textContent = [
        options.length
          ? "查到 " + options.length + " 个方案"
          : warnings.length
            ? "暂未取得符合条件的报价"
            : "没有符合条件的班次",
        ...warnings,
      ].join("。");
      function show(o, parent = results) {
        const d = details(o);
        d.append(
          action("选用并保存", async () => {
            const next = withPrefs();
            next.tickets = { ...w.tickets, [leg.key]: { ...o, queried_at: r.queried_at } };
            await saveWorkspace(next);
          }),
        );
        parent.append(d);
      }
      options.forEach((option) => show(option));
      if ((prefs.via || prefs.boundaries.length || prefs.area.length) && r.direct?.length) {
        const aside = node("details");
        aside.append(node("summary", "查看直达备选"));
        r.direct.slice(0, 10).forEach((o) => show(o, aside));
        results.append(aside);
      }
      if (enable.checked && options.length) {
        const summaries = options.map((o) => ({
          price: o.fare_fen / 100,
          minutes: o.elapsed_minutes,
          legs: o.legs.map((l) => ({
            number: l.id,
            from: l.from.name,
            to: l.to.name,
            start: l.departs,
            end: l.arrives,
            source: l.source,
          })),
        }));
        const answer = await assist(
          "route",
          "请比较" +
            cityName(leg.a) +
            "到" +
            cityName(leg.b) +
            "的以下报价，每小时估值 " +
            hour.value +
            " 元。" +
            notes.value +
            "\n" +
            JSON.stringify(summaries),
        );
        if (answer && requestID === generation) results.append(node("p", answer.message, "answer"));
      }
    } catch (err) {
      if (requestID === generation) status.textContent = err.message;
    } finally {
      if (requestID === generation) submit.disabled = false;
    }
  });
}
document.addEventListener("trip:workspace", draw);
document.addEventListener(
  "trip:journey-city",
  readable(async (e) => {
    const role = byId("journey-pick").value;
    if (role === "via" || role.startsWith("boundary")) pickCity?.(e.detail, role);
    else if (role) await pickEndpoint(e.detail, role);
  }),
);
document.addEventListener("trip:route-area", () => applyArea?.());
