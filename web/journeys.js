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
      let line = "换乘间隔 " + duration(c.wait_minutes) + "，预留 " + c.buffer_minutes + " 分钟";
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
  if (state.page !== "map") return;
  const stops = w.visits || [],
    path = [w.origin, ...stops.map((v) => v.city), ...(w.return ? [w.origin] : [])]
      .map((id) => work.cities.find((c) => c.id === id))
      .filter(Boolean);
  function updateMap() {
    setJourneyMap({ cities: work.cities, path, area: state.area, role: byId("journey-pick").value });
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
  const via = field(form, "中转城市", input("text", cityName(prefs.via)));
  via.setAttribute("list", "city-catalog");
  via.placeholder = "自动选择";
  const transfer = field(form, "接受换乘", input("checkbox"));
  transfer.parentNode.className = "check";
  transfer.checked = !!prefs.transfer;
  let area = prefs.area || [];
  const areaStatus = node("div", null, "actions");
  form.append(areaStatus);
  function showArea() {
    areaStatus.replaceChildren();
    if (area.length)
      areaStatus.append(
        node("span", "已限定换乘范围"),
        action("移除选区", () => {
          area = [];
          showArea();
          invalidate();
        }),
      );
  }
  showArea();
  pickCity = (id) => {
    via.value = cityName(id);
    transfer.checked = true;
    invalidate();
  };
  applyArea = () => {
    area = structuredClone(state.area);
    transfer.checked = true;
    showArea();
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
  const readPrefs = () => ({
    date: day.value,
    transport: transport.value,
    order: order.value,
    transfer: transfer.checked,
    via: transfer.checked ? cityID(via.value) : "",
    area: transfer.checked ? area : [],
    notes: notes.value,
  });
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
      function show(o) {
        const d = details(o);
        d.append(
          action("选用并保存", async () => {
            const next = withPrefs();
            next.tickets = { ...w.tickets, [leg.key]: { ...o, queried_at: r.queried_at } };
            await saveWorkspace(next);
          }),
        );
        results.append(d);
      }
      options.forEach(show);
      if (prefs.via && r.direct?.length) {
        const aside = node("details");
        aside.append(node("summary", "查看直达备选"));
        r.direct.slice(0, 10).forEach((o) => aside.append(details(o)));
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
    if (role === "via") pickCity?.(e.detail);
    else if (role) await pickEndpoint(e.detail, role);
  }),
);
document.addEventListener("trip:route-area", () => applyArea?.());
