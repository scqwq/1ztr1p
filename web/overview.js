import { byId, node, icon, press, state } from "./state.js";
import { action, cityName, conflicts, content, editTrip, work } from "./workspace.js";
import { dates } from "./home.js";
import { renderRouteMap } from "./maps.js";
import { visitLodgings } from "./visit-lodging.js";
let tab = 0,
  preview,
  version;
const wall = (t) =>
  t ? new Date(Date.parse(t) + 28800000).toISOString().slice(0, 16).replace("T", " ") : "";
const money = (n) => (n ? "¥" + n.toLocaleString("zh-CN") : "待补充");
function draw() {
  const root = byId("overview-work");
  if (version !== work.version) {
    root.replaceChildren();
    preview?.remove();
    preview = null;
    version = work.version;
  }
  if (state.page !== "overview" || root.childElementCount) return;
  const w = content(),
    visits = w.visits || [];
  if (!work.record || work.id === "new") {
    const empty = node("div", null, "empty");
    empty.append(
      icon("calendar"),
      node("p", "选择行程后可查看完整安排"),
      action("创建行程", () => byId("create-trip").click(), true),
    );
    root.append(empty);
    return;
  }
  const head = node("div", null, "row");
  head.append(node("h2", w.title), action("编辑行程", editTrip));
  root.append(head, node("p", dates(w).range, "muted"));
  const tabs = node("div", null, "tabs"),
    split = node("div", null, "split"),
    sheet = node("div", null, "panel"),
    canvas = node("div", null, "preview-map");
  root.append(tabs, split);
  split.append(sheet);
  const cities = [w.origin, ...visits.map((v) => v.city), ...(w.return ? [w.origin] : [])]
    .map((id) => work.cities.find((c) => c.id === id))
    .filter(Boolean);
  if (cities.length) {
    split.append(canvas);
    renderRouteMap(canvas, [{ stops: cities }])
      .then((map) => {
        if (canvas.isConnected) preview = map;
        else map?.remove();
      })
      .catch(() => canvas.replaceWith(node("p", "行程地图暂时无法加载。", "warning")));
  } else split.classList.add("single");
  function event(type, label, detail = "", page = "plans", id = "", section = "", date = "") {
    const row = node("div", null, "event"),
      body = node("div");
    const title = node("strong", label);
    body.append(title);
    if (detail) body.append(node("p", detail, "muted"));
    const edit = action("编辑", () => {
      document.dispatchEvent(new CustomEvent("trip:focus", { detail: { page, id, section, date } }));
      location.hash = page;
    });
    edit.className = "text";
    edit.setAttribute("aria-label", "编辑" + label);
    row.append(icon(type), body);
    if (page === "map" || section) row.append(edit);
    sheet.append(row);
  }
  function traffic(id, from, to) {
    const offer = w.tickets?.[id];
    const path = (cityName(from) || "起点待定") + " → " + cityName(to);
    const detail = offer
      ? offer.legs
          .map((l) => [l.id, l.from.name, wall(l.departs), "→", l.to.name, wall(l.arrives)].join(" "))
          .join("\n") +
        "\n" +
        money(offer.fare_fen / 100)
      : [w.routes?.[id]?.date, "交通待规划"].filter(Boolean).join(" · ");
    event("vehicle", path, detail, "map", id);
  }
  function show() {
    sheet.replaceChildren();
    [...tabs.children].forEach((b, i) => press(b, i === tab));
    for (const issue of conflicts(w)) sheet.append(node("p", issue, "warning"));
    if (!visits.length) {
      sheet.append(node("p", "请编辑行程，添加停留城市。"));
      return;
    }
    let known = 0;
    visits.forEach((v, i) => {
      const city = cityName(v.city),
        days = [...(v.days || [])].sort((a, b) => a.date.localeCompare(b.date));
      const lodgings = visitLodgings(v);
      const lodgingCost = lodgings.reduce((total, stay) => total + (stay.cost || 0), 0);
      if (tab <= 1) traffic(v.id, i ? visits[i - 1].city : w.origin, v.city);
      if (tab === 1) return;
      if (tab === 3) {
        const activities = days.flatMap((d) => d.stops || []).reduce((n, s) => n + (s.cost || 0), 0);
        const subtotal = lodgingCost + (v.local_cost || 0) + activities;
        known += subtotal;
        event(
          "money",
          city + " · 预算 " + money(v.budget),
          "住宿 " +
            money(lodgingCost) +
            " · 市内交通 " +
            money(v.local_cost) +
            " · 活动 " +
            money(activities),
          "plans",
          v.id,
          "costs",
        );
        if (v.budget && subtotal > v.budget)
          sheet.append(node("p", "已知费用超出本城预算 " + money(subtotal - v.budget), "warning"));
        return;
      }
      sheet.append(
        node(
          "h3",
          [
            city,
            v.arrive && "抵达 " + v.arrive.replace("T", " "),
            v.leave && "离开 " + v.leave.replace("T", " "),
          ]
            .filter(Boolean)
            .join(" · "),
        ),
      );
      const showStay = (stay) => event(
        "building", stay.hotel || "住宿待规划",
        [[stay.from, stay.to].filter(Boolean).join(" 至 "), stay.hotel_address, stay.cost && money(stay.cost)].filter(Boolean).join(" · "),
        "plans", v.id, "lodging", stay.id,
      );
      if (!lodgings.length) showStay({});
      if (tab === 2 || !days.length) lodgings.forEach(showStay);
      if (tab === 2) return;
      if (!days.length) event("calendar", "每日活动待规划", "", "plans", v.id, "preferences");
      const remaining = [...lodgings];
      for (const day of days) {
        while (remaining.length && (remaining[0].from || "") <= day.date) showStay(remaining.shift());
        sheet.append(node("h3", day.date));
        event("task", day.plan || (day.stops?.length ? "当日活动" : "活动待规划"), "", "plans", v.id,
          day.stops?.length ? "day" : "preferences", day.date);
        for (const s of day.stops || [])
          event(
            "location",
            [s.start, s.end].filter(Boolean).join(" – ") + "  " + s.name,
            [s.closed && "闭馆", s.cost && money(s.cost)].filter(Boolean).join(" · "),
            "plans",
            v.id,
          );
      }
      if (days.length) remaining.forEach(showStay);
    });
    if (w.return && tab <= 1) traffic("return", visits.at(-1).city, w.origin);
    if (tab === 3) {
      const fare = Object.values(w.tickets || {}).reduce((sum, o) => sum + o.fare_fen, 0) / 100;
      sheet.prepend(node("h3", "已知费用合计 " + money(known + fare)));
      event("vehicle", "已选城际交通", money(fare), "map");
    }
  }
  ["行程时间轴", "交通安排", "住宿安排", "预算明细"].forEach((title, i) =>
    tabs.append(
      action(title, () => {
        tab = i;
        show();
      }),
    ),
  );
  show();
}
document.addEventListener("trip:workspace", draw);
