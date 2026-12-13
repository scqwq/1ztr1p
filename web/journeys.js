import { ask, api, byId, node, press, readable, state } from "./state.js";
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
    (o.legs.length > 1 ? "中转 " + (o.legs.length - 1) + " 次" : "直达")
  );
}
function details(o) {
  const panel = node("details", null, "offer");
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
  if (o.reasons?.length) panel.append(node("p", "折算负担：" + o.reasons.join("，")));
  if (o.cost_fen && o.cost_fen !== o.fare_fen)
    panel.append(node("p", "综合成本折合 ¥" + (o.cost_fen / 100).toFixed(2)));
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
function draw() {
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
          .join("\n"),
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
      transport = value;
      for (const button of modes.children) press(button, button === b);
      invalidate();
    });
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
    invalidate();
    if (matchMedia("(max-width:767px)").matches) byId("view-map").click();
    else boundaryInputs[0].focus();
  });
  const removeBoundary = action("移除选区", () => {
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
    changeGroup.open = true;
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
  const budget = field(
    conditions,
    "总票价上限（元）",
    input("number", prefs.budget_fen ? prefs.budget_fen / 100 : ""),
  );
  budget.min = 0;
  budget.step = "0.01";
  const seats = field(conditions, "可选席别或舱位", input("text", (prefs.seats || []).join("、")));
  seats.placeholder = "二等座、经济舱";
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
  const notes = field(form, "其他要求", input("text", prefs.notes));
  const door = field(form, "结合住宿位置分析接驳", input("checkbox"));
  door.parentNode.className = "check";
  door.parentNode.hidden = true;
  notes.parentNode.hidden = true;
  enable.onchange = () => {
    notes.parentNode.hidden = door.parentNode.hidden = !enable.checked;
  };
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
    areaControls,
    maxChanges.parentNode,
    minWait.parentNode,
    maxWait.parentNode,
  );
  group("时间与预算", budget.parentNode, hour.parentNode, flags.avoid_early.parentNode);
  group("席别与行李", seats.parentNode, flags.luggage.parentNode);
  group("更多偏好", flags.prefer_direct.parentNode, enable.parentNode, notes.parentNode, door.parentNode);

  grid.className = "order";
  function summarize() {
    const labels = [
      transfer.checked ? (via.value ? "经 " + via.value : "最多中转 " + maxChanges.value + " 次") : "仅直达",
      transfer.checked && mapArea.length && "限定选区",
      budget.value && "≤ ¥" + budget.value,
      seats.value,
      flags.luggage.checked && "大件行李",
      flags.avoid_early.checked && "避开早班",
      flags.prefer_direct.checked && "偏好直达",
      enable.checked && "AI 分析",
    ];
    tags.replaceChildren(...labels.filter(Boolean).map((t) => node("span", t, "tag")));
    for (const el of [via, maxChanges, minWait, maxWait]) el.parentNode.hidden = !transfer.checked;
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
    return {
      date: day.value,
      transport,
      order: order.value,
      transfer: transfer.checked,
      via: transfer.checked ? cityID(via.value) : "",
      boundaries,
      area: transfer.checked && !boundaries.length ? freeArea : [],
      notes: notes.value,
      budget_fen: Math.round(Number(budget.value) * 100),
      seats: seats.value
        .split(/[,，、]/)
        .map((s) => s.trim())
        .filter(Boolean),
      max_transfers: transfer.checked ? Number(maxChanges.value) : 0,
      min_wait: transfer.checked ? Number(minWait.value) : 0,
      max_wait: transfer.checked ? Number(maxWait.value) : 0,
      ...Object.fromEntries(Object.entries(flags).map(([key, el]) => [key, el.checked])),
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
        const summary = response.itinerary;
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
          section.append(node("h3", cityName(segment.a) + " → " + cityName(segment.b)));
          if (part.error) section.append(node("p", part.error));
          else {
            const choices = part.result.options || [];
            if (!choices.length) section.append(node("p", "暂无可用班次"));
            if (part.result.warnings?.length) section.append(node("p", part.result.warnings.join("。")));
            for (const offer of choices.slice(0, 3)) section.append(details(offer));
          }
          section.append(
            action("打开此段", () => {
              selected = part.id;
              draw();
            }),
          );
          results.append(section);
        }
      }),
    );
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
  function invalidate() {
    summarize();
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
    status.scrollIntoView({ block: "nearest" });
    try {
      let answer;
      if (enable.checked) {
        answer = await assist(
          "route",
          notes.value,
          "",
          { segment_id: leg.key, preferences: prefs, hour_value: Number(hour.value), door: door.checked },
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
            earliest,
            latest,
          },
        }));
      if (requestID !== generation) return;
      if (r.replanned) results.append(node("p", "已扩大中转城市搜索范围。"));
      if (answer?.message) results.append(node("p", answer.message, "answer"));
      if (r.applied) {
        const a = r.applied;
        const constraints = [
          a.earliest && "最早出发 " + a.earliest.replace("T", " "),
          a.latest && "最晚抵达 " + a.latest.replace("T", " "),
          a.budget_fen && "上限 ¥" + a.budget_fen / 100,
          a.seats?.join("、"),
          a.via && "经 " + cityName(a.via),
          a.mode === "direct" ? "仅直达" : "最多中转 " + (a.max_transfers || 1) + " 次",
          a.luggage && "携带行李",
          a.avoid_early && "避开早班",
          a.prefer_direct && "偏好直达",
        ].filter(Boolean);
        results.append(node("p", "本次条件：" + constraints.join(" · ")));
      }
      for (const issue of r.check?.issues || [])
        if (issue.code !== "no_offer") results.append(node("p", issue.message));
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
      if ((r.applied?.via || prefs.via || prefs.boundaries.length || prefs.area.length) && r.direct?.length) {
        const aside = node("details");
        aside.append(node("summary", "查看直达备选"));
        r.direct.slice(0, 10).forEach((o) => show(o, aside));
        results.append(aside);
      }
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
