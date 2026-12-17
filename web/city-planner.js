import { markdown } from "./markdown.js";
import { ask, byId, node, readable, state } from "./state.js";
import {
  action,
  assist,
  cityName,
  content,
  editTrip,
  field,
  input,
  saveWorkspace,
  work,
  conflicts,
  renderReview,
} from "./workspace.js";
import { renderRouteMap } from "./maps.js";
import { lodgingFields } from "./lodging.js";

const cityFieldLabels = {
  hotel: "住宿", budget: "本城预算", interests: "游玩偏好", pace: "游玩节奏",
  earliest_out: "最早出门", late_start: "偏好晚起", hotel_cost: "住宿总费", local_cost: "市内交通费",
};

function appliedConditions(visit, initial, locked = []) {
  const values = {
    hotel: visit.hotel, budget: visit.budget ? "¥" + visit.budget : "不限",
    interests: visit.interests, pace: { slow: "轻松", normal: "适中", fast: "紧凑" }[visit.pace],
    earliest_out: visit.earliest_out, late_start: visit.late_start ? "是" : "否",
    hotel_cost: visit.hotel_cost ? "¥" + visit.hotel_cost : "待核实",
    local_cost: visit.local_cost ? "¥" + visit.local_cost : "待核实",
  };
  return Object.entries(cityFieldLabels)
    .filter(([key]) => locked.includes(key) || (visit[key] || "") !== (initial[key] || ""))
    .map(([key, label]) => label + " " + (values[key] || "未指定"));
}

let selected = "",
  map,
  generation = 0;
let drawn = -1;
document.addEventListener("trip:focus", ({ detail }) => {
  if (detail.page === "plans" && detail.id && detail.id !== selected) {
    selected = detail.id;
    drawn = -1;
  }
});
function draw() {
  drawn = work.version;
  byId("city-choice").replaceChildren();
  const seq = ++generation,
    root = byId("city-work"),
    w = content();
  map?.remove();
  map = undefined;
  document.querySelector("main").append(byId("review"));
  root.replaceChildren();
  const pane = node("div", null, "panel"),
    review = node("div");
  review.id = "plans-review";
  root.append(pane);
  pane.append(review);
  renderReview();
  if (state.page !== "plans") return;
  if (!w.visits?.length || work.id === "new") {
    root.classList.add("single");
    pane.classList.add("empty");
    pane.append(
      node("h2", "每日安排"),
      node("p", "添加停留城市后，就可以安排住宿和游玩。"),
      action(work.id === "new" ? "创建行程" : "编辑行程", editTrip, true),
    );
    return;
  }
  root.classList.remove("single");
  const choose = node("select");
  w.visits.forEach((v, i) => choose.append(new Option(i + 1 + ". " + cityName(v.city), v.id)));
  if (!w.visits.some((v) => v.id === selected)) selected = w.visits[0].id;
  choose.value = selected;
  choose.onchange = () => {
    selected = choose.value;
    draw();
  };
  field(byId("city-choice"), "停留城市", choose);
  const v = w.visits.find((v) => v.id === selected),
    form = node("form"),
    grid = node("div", null, "fields");
  pane.append(form);
  for (const warning of conflicts(w)) pane.prepend(node("p", warning, "warning"));
  const basic = node("details"),
    preferences = node("details");
  basic.append(node("summary", "到离时间、住宿与预算"), grid);
  preferences.append(node("summary", "游玩偏好与节奏"));
  form.append(basic, preferences);
  basic.open = !v.days?.length;
  const arrive = field(grid, "抵达时间", input("datetime-local", v.arrive));
  const leave = field(grid, "离开时间", input("datetime-local", v.leave));
  const budget = field(grid, "本城预算（元）", input("number", v.budget || ""));
  budget.min = "0";
  let picking = false;
  const lodging = lodgingFields(v, lodgingChanged, (status) => {
    if (!map) {
      status.textContent = "地图暂不可用，可以填写详细地址。";
      status.hidden = false;
      return;
    }
    picking = true;
    status.textContent = "点击地图上的住宿位置。";
    status.hidden = false;
    canvas.classList.add("picking");
    canvas.scrollIntoView({ block: "center" });
  });
  basic.append(lodging.element);
  const interests = field(preferences, "游玩偏好", input("text", v.interests));
  interests.placeholder = "例如美食、博物馆、少走路";
  const pace = node("select");
  for (const [value, text] of [
    ["", "按偏好安排"],
    ["slow", "轻松"],
    ["normal", "适中"],
    ["fast", "紧凑"],
  ])
    pace.add(new Option(text, value));
  pace.value = v.pace || "";
  const rhythm = node("div", null, "fields");
  preferences.append(rhythm);
  field(rhythm, "游玩节奏", pace);
  const earliest = field(rhythm, "最早出门", input("time", v.earliest_out));
  const late = field(preferences, "偏好晚起", input("checkbox"));
  late.checked = !!v.late_start;
  late.parentNode.className = "check";
  const extra = node("details"),
    fields = node("div", null, "fields");
  extra.append(node("summary", "住宿、接驳与费用"), fields);
  form.append(extra);
  const timing = {};
  for (const [key, label, defaultValue] of [
    ["check_in", "入住时间"],
    ["check_out", "退房截止"],
    ["hotel_cost", "住宿总费（元）"],
    ["local_cost", "市内交通费（元）"],
    ["arrival_minutes", "到站至住宿（分钟）"],
    ["access_minutes", "住宿至离站（分钟）"],
    ["checkout_minutes", "退房取行李（分钟）", "20"],
    ["boarding_minutes", "候车或安检（分钟）", "火车 45，飞机 120"],
  ]) {
    const control = input(key.startsWith("check_") ? "time" : "number", v[key] || "");
    if (control.type === "number") {
      control.min = 0;
      control.placeholder = defaultValue || "待核实";
    }
    timing[key] = field(fields, label, control);
  }
  const explicit = new Set(v.explicit_fields || Object.keys(cityFieldLabels).filter((key) => v[key]));
  for (const [key, control] of Object.entries({
    budget, interests, pace, earliest_out: earliest, late_start: late, hotel_cost: timing.hotel_cost, local_cost: timing.local_cost,
  })) {
    control.addEventListener("input", () => {
      if (control.type === "checkbox" || control.value !== "") explicit.add(key);
      else explicit.delete(key);
    });
  }
  let previousLodging = JSON.stringify(lodging.read());
  function lodgingChanged() {
    const next = JSON.stringify(lodging.read());
    if (previousLodging !== next) {
      previousLodging = next;
      if (lodging.read().hotel) explicit.add("hotel");
      else explicit.delete("hotel");
      for (const key of ["hotel_cost", "arrival_minutes", "access_minutes", "check_in", "check_out"]) {
        if (timing[key].value === String(v[key] || "")) {
          timing[key].value = "";
          explicit.delete(key);
        }
      }
    }
    if (!lodging.picking()) {
      picking = false;
      canvas.classList.remove("picking");
    }
    redraw();
  }
  const index = w.visits.indexOf(v);
  const inbound = w.tickets?.[v.id]?.legs?.at(-1);
  const outbound = w.tickets?.[w.visits[index + 1]?.id || "return"]?.legs?.[0];
  const format = (t) => new Date(t).toLocaleString("zh-CN", { timeZone: "Asia/Shanghai", hour12: false });
  if (inbound || outbound)
    form.prepend(
      node(
        "p",
        [
          inbound && "抵达 " + inbound.to.name + " " + format(inbound.arrives),
          outbound && "离开 " + outbound.from.name + " " + format(outbound.departs),
        ]
          .filter(Boolean)
          .join(" · "),
      ),
    );
  const assistant = node("div", null, "city-assistant");
  const request = field(assistant, "你希望怎么安排？", node("textarea"));
  request.placeholder = "例如：带老人，下午少走路，优先室内景点";
  request.rows = 2;
  request.maxLength = 4000;
  const respect = field(assistant, "按照表单已选条件规划", input("checkbox"));
  respect.parentNode.className = "check";
  const aiControls = node("div", null, "actions");
  assistant.append(aiControls);
  const response = node("div", null, "answer");
  response.setAttribute("aria-live", "polite");
  assistant.append(response);
  form.append(assistant, node("h2", "每日安排"));
  const days = node("div");
  form.append(days);
  const canvas = node("div", null, "preview-map");
  root.append(canvas);
  let mapSeq = 0,
    previousPoints;
  function redraw() {
    const daysData = [...days.children].map((row) => row.readDay());
    const stay = lodging.read();
    if (stay.hotel_point) daysData.push({ stops: [{ ...stay.hotel_point, name: stay.hotel }] });
    if (!daysData.some((d) => d.stops?.some((p) => p.lng || p.lat))) {
      const city = work.cities.find((c) => c.id === v.city);
      if (city) daysData.push({ stops: [city] });
    }
    const points = JSON.stringify(
      daysData
        .map((day) => day.stops.filter((p) => p.lat || p.lng).map(({ name, lng, lat }) => [name, lng, lat]))
        .filter((day) => day.length),
    );
    if (points === previousPoints) return;
    previousPoints = points;
    const token = ++mapSeq;
    const el = node("div", null, "map-inner");
    canvas.replaceChildren(el);
    map?.remove();
    map = undefined;
    renderRouteMap(el, daysData)
      .then((instance) => {
        if (seq !== generation || token !== mapSeq) instance?.remove();
        else {
          map = instance;
          map?.on("click", ({ lngLat }) => {
            if (!picking) return;
            picking = false;
            canvas.classList.remove("picking");
            lodging.pick(lngLat);
          });
        }
      })
      .catch(() => {
        if (token === mapSeq) previousPoints = undefined;
        el.replaceWith(node("p", "城市地图暂时不可用。", "warning"));
      });
  }
  function addDay(d = {}) {
    const row = node("div", null, "day-editor");
    const date = field(row, "日期", input("date", d.date));
    date.required = true;
    const plan = field(row, "安排", node("textarea"));
    plan.rows = 2;
    plan.value = d.plan || "";
    const head = node("div", null, "row"),
      stops = node("div", null, "stops");
    const remove = action("移除这天", async () => {
      if (await ask("移除当天安排及活动？")) {
        row.remove();
        redraw();
      }
    });
    remove.className = "danger text";
    head.append(date.parentNode, remove);
    row.prepend(head);
    row.append(stops);
    function addStop(p = {}) {
      const item = node("div", null, "stop");
      const name = field(item, "活动或地点", input("text", p.name));
      name.required = true;
      const time = node("div", null, "fields");
      item.append(time);
      const start = field(time, "开始", input("time", p.start));
      const end = field(time, "结束", input("time", p.end));
      const meta = node("div", null, "row"),
        duration = node("span");
      const locate = action("地图定位", () => {
        if (!map) return;
        map.jumpTo({ center: [Number(lng.value), Number(lat.value)], zoom: 15 });
        if (matchMedia("(max-width:767px)").matches) canvas.scrollIntoView({ block: "center" });
      });
      const del = action("移除", async () => {
        if (await ask("移除这项活动？")) {
          item.remove();
          redraw();
        }
      });
      del.className = "danger text";
      locate.className = "text";
      meta.append(duration, locate, del);
      const geo = node("details"),
        fields = node("div", null, "fields");
      geo.append(node("summary", "位置与费用"), fields);
      const lng = field(fields, "经度", input("number", p.lng || "")),
        lat = field(fields, "纬度", input("number", p.lat || ""));
      const cost = field(fields, "费用（元）", input("number", p.cost || ""));
      cost.min = 0;
      lng.step = lat.step = "any";
      lng.min = -180;
      lng.max = 180;
      lat.min = -90;
      lat.max = 90;
      function validate() {
        const diff = (end.valueAsNumber - start.valueAsNumber) / 60000;
        duration.textContent = Number.isFinite(diff) ? (diff > 0 ? diff + " 分钟" : "时间冲突") : "时间待定";
        duration.className = diff <= 0 ? "warning" : "muted";
        locate.hidden = !(lng.value && lat.value);
        lng.required = !!lat.value;
        lat.required = !!lng.value;
      }
      item.oninput = validate;
      for (const f of [lng, lat, name])
        f.onchange = () => {
          if (lng.validity.valid && lat.validity.valid) redraw();
        };
      validate();
      item.append(geo, meta);
      stops.append(item);
      item.read = () => ({
        ...p,
        name: name.value.trim(),
        start: start.value,
        end: end.value,
        lng: Number(lng.value),
        lat: Number(lat.value),
        cost: Number(cost.value),
      });
      return name;
    }
    for (const p of d.stops || []) addStop(p);
    row.append(action("添加活动", () => addStop().focus()));
    days.append(row);
    row.readDay = () => ({
      ...d,
      date: date.value,
      plan: plan.value.trim(),
      stops: [...stops.children].map((i) => i.read()),
    });
    if (!d.date) date.focus();
  }
  (v.days || []).forEach(addDay);
  redraw();
  const controls = node("div", null, "actions");
  form.append(controls);
  const collect = () => ({
    ...v,
    arrive: arrive.value,
    leave: leave.value,
    budget: Number(budget.value),
    ...lodging.read(),
    interests: interests.value.trim(),
    pace: pace.value,
    earliest_out: earliest.value,
    late_start: late.checked,
    explicit_fields: [...explicit],
    ...Object.fromEntries(
      Object.entries(timing).map(([key, el]) => [key, el.type === "number" ? Number(el.value) : el.value]),
    ),
    days: [...days.children].map((row) => row.readDay()),
  });
  const submit = node("button", "保存安排");
  controls.append(
    action("添加一天", () => addDay()),
    submit,
  );
  const plan = action(
      "AI 自动规划",
      async () => {
        if (!form.reportValidity()) return;
        const initial = collect();
        plan.disabled = true;
        response.textContent = "正在核对时间和路线…";
        const result = await assist(
          "city",
          request.value.trim(),
          v.id,
          { visit: initial, respect_form: respect.checked },
          () => seq === generation && selected === v.id,
        ).finally(() => {
          response.textContent = "";
          plan.disabled = false;
        });
        if (!result || seq !== generation) return;
        const review = result.review;
        markdown(response, result.message || "");
        if (result.city_applied) {
          const applied = appliedConditions(result.city_applied, initial, result.city_locked);
          if (applied.length) response.prepend(node("p", "本次条件 · " + applied.join(" · ")));
        }
        const checks = [
          review?.latest_checkout
            ? "最晚开始退房 " +
              review.latest_checkout.replace("T", " ") +
              (review.estimated ? "（估算）" : "")
            : "",
          review?.known_cost ? "已知费用 ¥" + review.known_cost : "",
          ...(review?.issues || []).map((i) => [i.date, i.message].filter(Boolean).join(" ")),
          ...(review?.warnings || []),
        ]
          .filter(Boolean)
          .join("\n");
        if (checks)
          response.append(
            node(
              "p",
              checks,
              review?.issues?.length || review?.warnings?.length
                ? "warning review-checks"
                : "muted review-checks",
            ),
          );
        response.scrollIntoView({ block: "nearest" });
      },
      true,
    );
  aiControls.append(plan);
  pane.append(review);
  form.onsubmit = readable(async (event) => {
    event.preventDefault();
    submit.disabled = true;
    try {
      const next = structuredClone(w);
      next.visits = next.visits.map((stop) => (stop.id === v.id ? collect() : stop));
      await saveWorkspace(next);
    } finally {
      submit.disabled = false;
    }
  });
}
document.addEventListener("trip:workspace", () => {
  if (drawn === work.version) return;
  if (state.page === "plans") draw();
  else {
    if (byId("city-work").contains(byId("review"))) document.querySelector("main").append(byId("review"));
    generation++;
    map?.remove();
    map = undefined;
    byId("city-work").replaceChildren();
    byId("city-choice").replaceChildren();
  }
});
