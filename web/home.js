import { byId, node, icon, listButton, press, readable, state } from "./state.js";
import { action, cityName, editTrip, select, work } from "./workspace.js";
const chinaDate = new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Shanghai" });
export function dates(w) {
  const visits = w.visits || [];
  const times = [
    w.depart_at,
    w.return && w.return_at,
    ...visits.flatMap((v) => [v.arrive, v.leave, ...(v.days || []).map((d) => d.date)]),
    ...Object.values(w.routes || {}).map((r) => r.date),
    ...Object.values(w.tickets || {}).flatMap((o) =>
      o.legs.flatMap((l) => [l.departs, l.arrives].map((t) => chinaDate.format(new Date(t)))),
    ),
  ]
    .filter(Boolean)
    .map((value) => value.slice(0, 10))
    .sort();
  const first = times[0],
    last = times.at(-1);
  const today = chinaDate.format(new Date());
  const missing = !w.origin
    ? "待设起点"
    : !visits.length
      ? "待添加城市"
      : visits.some((v) => !w.tickets?.[v.id])
        ? "待选交通"
        : visits.some((v) => !v.days?.length)
          ? "待安排游玩"
          : w.return && !w.tickets?.return
            ? "待选返程"
            : "";
  const status = last < today ? "已结束" : first > today ? "即将出发" : first <= today ? "行程中" : "规划中";
  const days = (Date.parse(last) - Date.parse(first)) / 86400000 + 1;
  const range = !first ? "日期待定" : first + (first !== last ? " 至 " + last : "");
  const completeEnd = w.return
    ? w.return_at || w.tickets?.return
    : visits.at(-1)?.leave || visits.at(-1)?.days?.length;
  return {
    missing,
    status: !completeEnd && status === "已结束" ? "规划中" : status,
    range: range + (days && completeEnd ? " · " + days + " 天" : ""),
  };
}
let filter = "",
  rows = [];
const query = byId("filter-query");
query.oninput = cards;
for (const tab of byId("filters").children)
  tab.onclick = () => {
    for (const t of tab.parentElement.children) press(t, t === tab);
    filter = tab === tab.parentElement.firstElementChild ? "" : tab.textContent;
    cards();
  };
async function go(id, page) {
  if (id !== work.id || !work.record) await select(id);
  if (id !== work.id || !work.record) return;
  if (page === "chat") state.general = false;
  location.hash = page;
}
export function renderHome(records, more) {
  rows = [...records.values()].filter((r) => r.workspace);
  const recent = byId("recent-list");
  recent.replaceChildren();
  byId("recent").hidden = !rows.length;
  for (const r of rows.slice(0, 12)) {
    const b = listButton(
      recent,
      r.workspace.title,
      readable(() => go(r.id, "overview")),
      r.id === work.id,
    );
    b.title = r.workspace.title;
  }
  byId("more-journeys").hidden = !more;
  cards();
}
function cards() {
  const list = byId("saved-list");
  list.replaceChildren();
  for (const r of rows) {
    const w = r.workspace,
      visits = w.visits || [],
      cities = [cityName(w.origin), ...visits.map((v) => cityName(v.city))].filter(Boolean).join(" → ");
    if (!(w.title + " " + cities).toLowerCase().includes(query.value.trim().toLowerCase())) continue;
    const { range, status, missing } = dates(w);
    if (filter && filter !== status && !(filter === "规划中" && missing && status !== "已结束")) continue;
    const item = node("article", null, "trip-card"),
      pic = node("img");
    pic.src = "images/" + (cities.includes("杭州") ? "west_lake_hangzhou" : "beijing_tianjin_train") + ".jpg";
    pic.alt = "";
    pic.loading = "lazy";
    const heading = node("div", null, "row"),
      popup = node("details", null, "popup"),
      trigger = node("summary", null, "icon-btn");
    trigger.title = "更多操作";
    trigger.setAttribute("aria-label", "更多操作");
    trigger.append(icon("more"));
    const menu = node("div", null, "menu");
    menu.append(
      action("编辑行程", async () => {
        await select(r.id);
        if (work.id === r.id) await editTrip();
      }),
    );
    for (const [name, page] of [
      ["路线规划", "map"],
      ["城市内规划", "plans"],
      ["行程助手", "chat"],
    ])
      menu.append(action(name, () => go(r.id, page)));
    popup.append(trigger, menu);
    heading.append(node("h3", w.title), popup);
    const foot = node("div", null, "row");
    const statusText = missing && status !== "已结束" ? [status, missing].join(" · ") : status;
    const open = action(status === "已结束" ? "查看行程" : "继续规划", () => go(r.id, "overview"));
    open.className = "text";
    open.append(icon("arrow-right"));
    foot.append(node("small", statusText, "tag"), open);
    item.append(pic, heading, node("p", cities || "目的地待定"), node("small", range), foot);
    list.append(item);
  }
  const empty = byId("empty-trips"),
    button = byId("empty-action");
  empty.hidden = !!list.children.length;
  empty.querySelector("p").textContent = rows.length
    ? "没有匹配的行程"
    : state.user
      ? "还没有行程"
      : "登录后可查看已保存的行程";
  button.textContent = rows.length ? "清除筛选" : state.user ? "创建第一个行程" : "登录";
  button.onclick = () => {
    if (rows.length) {
      query.value = "";
      byId("filters").firstElementChild.click();
    } else byId(state.user ? "create-trip" : "account").click();
  };
  byId("filters").parentElement.hidden = !rows.length;
}
