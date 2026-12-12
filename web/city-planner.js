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
        "请按这个城市的时间、预算、偏好和现有安排规划每日路线，给出待确认修改。当前表单：" +
          JSON.stringify(collect()),
        v.id,
      );
      if (result) response.textContent = result.message;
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
