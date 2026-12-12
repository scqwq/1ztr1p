import { byId, node, readable, state } from "./state.js";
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
} from "./workspace.js";
import { renderRouteMap } from "./maps.js";

let selected = "",
  map,
  generation = 0;
function draw() {
  const seq = ++generation,
    root = byId("city-work"),
    w = content();
  map?.remove();
  map = undefined;
  root.replaceChildren();
  if (state.page !== "plans") return;
  if (!w.visits?.length || work.id === "new") {
    root.append(node("p", "先选择行程中的停留城市，再安排每天的住宿和游玩。"), action("编辑行程", editTrip));
    return;
  }
  const choose = node("select");
  w.visits.forEach((v, i) => choose.append(new Option(i + 1 + ". " + cityName(v.city), v.id)));
  if (!w.visits.some((v) => v.id === selected)) selected = w.visits[0].id;
  choose.value = selected;
  choose.onchange = () => {
    selected = choose.value;
    draw();
  };
  field(root, "停留城市", choose);
  const v = w.visits.find((v) => v.id === selected),
    form = node("form"),
    grid = node("div", null, "fields");
  root.append(form);
  form.append(grid);
  const arrive = field(grid, "抵达时间", input("datetime-local", v.arrive));
  const leave = field(grid, "离开时间", input("datetime-local", v.leave));
  const budget = field(grid, "本城预算（元）", input("number", v.budget || ""));
  budget.min = "0";
  const hotel = field(grid, "住宿名称或区域", input("text", v.hotel));
  hotel.placeholder = "如西湖附近或酒店名";
  const interests = field(form, "游玩偏好", input("text", v.interests));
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
  form.append(rhythm);
  field(rhythm, "游玩节奏", pace);
  const earliest = field(rhythm, "最早出门（硬限制）", input("time", v.earliest_out));
  const late = field(form, "偏好晚起", input("checkbox"));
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
  form.append(node("h2", "每日安排"));
  const days = node("div");
  form.append(days);
  function addDay(d = {}) {
    const row = node("div", null, "day-editor");
    const date = field(row, "日期", input("date", d.date));
    date.required = true;
    const plan = field(row, "安排", node("textarea"));
    plan.rows = 3;
    plan.value = d.plan || "";
    row.append(action("移除这天", () => row.remove()));
    days.append(row);
    row.readDay = () => ({ ...d, date: date.value, plan: plan.value.trim() });
  }
  (v.days || []).forEach(addDay);
  const controls = node("div", null, "actions");
  form.append(controls);
  const collect = () => ({
    ...v,
    arrive: arrive.value,
    leave: leave.value,
    budget: Number(budget.value),
    hotel: hotel.value.trim(),
    interests: interests.value.trim(),
    pace: pace.value,
    earliest_out: earliest.value,
    late_start: late.checked,
    hotel_point: hotel.value.trim() === v.hotel ? v.hotel_point : undefined,
    ...Object.fromEntries(
      Object.entries(timing).map(([key, el]) => [key, el.type === "number" ? Number(el.value) : el.value]),
    ),
    days: [...days.children].map((row) => row.readDay()),
  });
  const submit = node("button", "保存", "primary");
  controls.append(
    action("添加一天", () => addDay()),
    submit,
  );
  const response = node("p", null, "answer");
  controls.append(
    action("让助手规划", async () => {
      if (!form.reportValidity()) return;
      const result = await assist(
        "city",
        "按当前停留的约束规划每日路线。核对住宿、退房取行李和到离站时间，必要时只调整冲突部分。",
        v.id,
        { visit: collect() },
        () => seq === generation && selected === v.id,
      );
      if (!result || seq !== generation) return;
      const review = result.review;
      response.textContent = [
        result.replanned ? "已局部重规划一次。" : "",
        result.message,
        review?.latest_checkout
          ? "最晚开始退房 " + review.latest_checkout.replace("T", " ") + (review.estimated ? "（估算）" : "")
          : "",
        review?.known_cost ? "已知费用 ¥" + review.known_cost : "",
        ...(review?.issues || []).map((i) => [i.date, i.message].filter(Boolean).join(" ")),
        ...(review?.warnings || []),
      ]
        .filter(Boolean)
        .join("\n");
    }),
  );
  form.append(response);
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
  if (v.days?.some((d) => d.stops?.length)) {
    const canvas = node("div", null, "city-map");
    root.append(canvas);
    renderRouteMap(canvas, v.days)
      .then((instance) => {
        if (seq !== generation) instance?.remove();
        else map = instance;
      })
      .catch(() => {
        canvas.replaceWith(node("p", "路线地图暂时不可用。"));
      });
  }
}
document.addEventListener("trip:workspace", draw);
