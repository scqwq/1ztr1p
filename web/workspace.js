import { accountStorage, api, byId, node, notice, readable, requireUser, state } from "./state.js";

export const work = { id: "new", record: null, proposal: null, cities: [], version: 0 };
const records = new Map();
const threads = new Map();
let cityBase = "",
  page = 0,
  more = false,
  loadVersion = 0,
  busy = false;
let quotaTimer;
const noneID = "00000000-0000-0000-0000-000000000000";
export const blank = () => ({ title: "", origin: "", visits: [], hour_value: 40 });
export const content = () => work.record?.workspace || blank();
export const cityName = (id) => work.cities.find((c) => c.id === id)?.name || id || "";
export function cityID(name) {
  name = name.trim();
  if (!name) return "";
  const city = work.cities.find((c) => c.name === name || c.name + "市" === name || c.id === name);
  if (!city) throw new Error("请选择目录中的城市：" + name);
  return city.id;
}
export function action(text, callback, primary = false) {
  const b = node("button", text, primary ? "primary" : "");
  b.type = "button";
  b.onclick = readable(callback);
  return b;
}
export function field(parent, title, input) {
  const label = node("label", title);
  label.append(input);
  parent.append(label);
  return input;
}
export function input(type, value = "") {
  const el = node("input");
  el.type = type;
  el.value = value;
  if (type === "datetime-local") el.step = "60";
  return el;
}
function endpoint(id = work.id) {
  return "/agent/workspaces/" + encodeURIComponent(id);
}
function changed() {
  document.dispatchEvent(new Event("trip:workspace"));
}
export function resetWorkspace() {
  loadVersion++;
  work.version++;
  work.record = work.proposal = null;
  work.id = "new";
  busy = false;
  records.clear();
  threads.clear();
  page = 0;
  more = false;
  work.cities = [];
  cityBase = "";
  byId("trip-editor").close();
  byId("scoped-question").value = "";
  render();
}
async function catalog() {
  if (cityBase === state.base || !state.base) return;
  const base = state.base,
    items = await api("/app/journey-cities");
  if (base !== state.base) return;
  work.cities = items;
  cityBase = base;
  byId("city-catalog").replaceChildren(...items.map((c) => new Option(c.name, c.name)));
}
async function list(next = false) {
  const p = next ? page + 1 : 1,
    owner = state.user;
  const result = await api("/agent/journeys?page_size=50&page=" + p);
  if (!owner || owner !== state.user) return;
  for (const row of result.journeys || []) records.set(row.id, row);
  page = p;
  more = p < result.pagination.total_pages;
}
export async function openWorkspace() {
  if (!state.user) {
    render();
    return;
  }
  const owner = state.user;
  await Promise.all([catalog(), list()]);
  if (state.user !== owner) return;
  const id = work.record || work.id === "general" ? work.id : accountStorage("active-trip", "new");
  if (id !== "general" && !work.record) await select(id);
  else render();
}
export async function select(id) {
  const seq = ++loadVersion,
    owner = state.user;
  if (id !== work.id) {
    state.area = [];
    document.dispatchEvent(new Event("trip:clear-map"));
  }
  byId("scoped-question").value = "";
  work.version++;
  work.id = id;
  work.record = work.proposal = null;
  busy = false;
  accountStorage("active-trip", "", id);
  render();
  if (id === "general" && owner) document.dispatchEvent(new Event("trip:open-history"));
  if (id === "general" || !owner) return;
  try {
    const data = await api(endpoint(id));
    if (seq !== loadVersion || owner !== state.user) return;
    work.record = data.record;
    work.proposal = data.proposal;
    if (id !== "new") records.set(id, data.record);
    render();
  } catch (err) {
    if (seq !== loadVersion || owner !== state.user) return;
    if (err.status === 404 && id !== "new") {
      records.delete(id);
      return select("new");
    }
    throw err;
  }
}
function render() {
  for (const el of document.querySelectorAll("[data-trip]")) {
    const chat = el.id === "chat-trip";
    const options = [new Option(chat ? "创建新行程" : "请选择行程", "new")];
    if (chat) options.push(new Option("普通对话", "general"));
    for (const r of records.values()) options.push(new Option(r.workspace?.title || r.title, r.id));
    if (more) options.push(new Option("加载更多行程…", "more"));
    el.replaceChildren(...options);
    el.value = !chat && work.id === "general" ? "new" : work.id;
  }
  const general = work.id === "general";
  byId("general-history").hidden = byId("general-chat").hidden = !general;
  byId("scoped-chat").hidden = general;
  const log = byId("scoped-messages");
  log.replaceChildren();
  for (const m of threads.get(work.id) || []) {
    const item = node("div", null, "message");
    item.append(node("strong", m.role === "user" ? "你" : "简旅"), node("p", m.content));
    log.append(item);
  }
  byId("scoped-form").querySelector("button").disabled = busy;
  const list = byId("saved-list");
  list.replaceChildren();
  for (const r of records.values()) {
    const w = r.workspace,
      row = node("article", null, "saved-row");
    row.append(
      node("h2", w.title),
      node(
        "p",
        [cityName(w.origin), ...(w.visits || []).map((v) => cityName(v.city))].filter(Boolean).join(" → ") ||
          "待添加城市",
      ),
    );
    const firstDate =
      w.depart_at?.replace("T", " ") || Object.values(w.routes || {}).find((p) => p.date)?.date;
    const missing = !w.origin
      ? "待设起点"
      : !w.visits?.length
        ? "待添加城市"
        : w.visits.some((v) => !w.tickets?.[v.id])
          ? "待选交通"
          : w.visits.some((v) => !v.days?.length)
            ? "待安排城市游玩"
            : w.return && !w.tickets?.return
              ? "待选返程"
              : "";
    if (firstDate || missing) row.append(node("p", [firstDate, missing].filter(Boolean).join(" · ")));
    const heading = node("div", null, "row");
    heading.append(
      row.querySelector("h2"),
      action("编辑", async () => {
        await select(r.id);
        await editTrip();
      }),
    );
    row.prepend(heading);
    const links = node("div", null, "actions");
    for (const [label, page] of [
      ["路线规划", "map"],
      ["城市内规划", "plans"],
      ["对话", "chat"],
    ])
      links.append(
        action(label, async () => {
          await select(r.id);
          location.hash = page;
        }),
      );

    row.append(links);
    list.append(row);
  }
  byId("empty-trips").textContent = state.user
    ? "还没有行程，可以手动创建，也可以让助手帮你安排。"
    : "登录后可查看已保存的行程。";
  byId("empty-trips").hidden = records.size > 0;
  byId("more-journeys").hidden = !more;
  renderReview();
  changed();
}
for (const el of document.querySelectorAll("[data-trip]"))
  el.onchange = readable(async () => {
    if (!requireUser()) return;
    if (el.value === "more") {
      await list(true);
      render();
      return;
    }
    await select(el.value);
  });
byId("more-journeys").onclick = readable(async () => {
  await list(true);
  render();
});
byId("create-trip").onclick = readable(async () => {
  if (requireUser()) {
    await catalog();
    await select("new");
    editTrip();
  }
});
byId("start-chat").onclick = readable(async () => {
  if (state.user) await select("new");
});
export async function saveWorkspace(w) {
  if (!requireUser() || !work.record) throw new Error("请先载入行程。");
  const version = work.version;
  let r;
  try {
    r = await api(endpoint(), { method: "PUT", body: { revision: work.record.revision, workspace: w } });
  } catch (err) {
    if (err.status === 409 && version === work.version) {
      await select(work.id);
      byId("trip-editor").close();
      notice("已载入最新行程，请重新核对修改。");
    }
    throw err;
  }
  if (version !== work.version) return;
  accept(r);
}
function accept(r) {
  work.version++;
  work.id = r.id;
  work.record = r;
  work.proposal = null;
  if (r.next_agent_write_at) accountStorage("agent-write-until", 0, Date.parse(r.next_agent_write_at));
  records.set(r.id, r);
  accountStorage("active-trip", "", r.id);
  render();
  notice(["行程已保存。", ...conflicts(r.workspace)].join(" "));
}
let editing;
export async function editTrip() {
  if (!requireUser()) return;
  if (!work.record) await select("new");
  editing = structuredClone(content());
  byId("editor-title").textContent = work.id === "new" ? "创建行程" : "编辑行程";
  byId("trip-name").value = editing.title;
  byId("trip-origin").value = cityName(editing.origin);
  byId("trip-depart").value = editing.depart_at || "";
  byId("trip-return").checked = !!editing.return;
  byId("return-fields").hidden = !editing.return;
  byId("return-type").value = editing.return_by || "depart";
  byId("return-time").value = editing.return_at || "";
  byId("editor-error").textContent = "";
  const list = byId("edit-visits");
  list.replaceChildren();
  for (const v of editing.visits || []) visitRow(v);
  if (!list.children.length) visitRow({});
  byId("trip-editor").showModal();
}
export async function pickEndpoint(id, role) {
  if (!requireUser()) return;
  await editTrip();
  if (role === "origin") byId("trip-origin").value = cityName(id);
  if (role === "visit") {
    const empty = [...byId("edit-visits").querySelectorAll("input")].find((el) => !el.value.trim());
    if (empty) empty.value = cityName(id);
    else visitRow({ city: id });
  }
}
function visitRow(v) {
  const row = node("div", null, "actions"),
    c = input("text", cityName(v.city));
  c.setAttribute("list", "city-catalog");
  c.setAttribute("aria-label", "停留城市");
  c.placeholder = "搜索城市";
  row.dataset.id = v.id || crypto.randomUUID();
  row.append(
    c,
    action("移除", () => row.remove()),
  );
  byId("edit-visits").append(row);
}
byId("add-visit").onclick = () => visitRow({});
byId("close-editor").onclick = () => byId("trip-editor").close();
byId("trip-return").onchange = (e) => {
  byId("return-fields").hidden = !e.target.checked;
};
byId("trip-form").onsubmit = async (e) => {
  e.preventDefault();
  const submit = e.submitter;
  submit.disabled = true;
  try {
    const visits = Array.from(byId("edit-visits").children)
      .filter((row) => row.querySelector("input").value.trim())
      .map((row) => {
        const existing = editing.visits?.find((v) => v.id === row.dataset.id);
        const city = cityID(row.querySelector("input").value);
        return { ...(existing?.city === city ? existing : {}), id: row.dataset.id, city };
      });
    await saveWorkspace({
      ...editing,
      title: byId("trip-name").value,
      origin: cityID(byId("trip-origin").value),
      depart_at: byId("trip-depart").value,
      visits,
      return: byId("trip-return").checked,
      return_at: byId("return-time").value,
      return_by: byId("return-type").value,
    });
    byId("trip-editor").close();
  } catch (err) {
    byId("editor-error").textContent = err.message;
  } finally {
    submit.disabled = false;
  }
};
export async function assist(mode, message, visitID = "", fields = {}, isCurrent = () => true) {
  if (!requireUser()) return;
  if (busy) throw new Error("助手正在处理上一条请求。");
  const seq = work.version,
    id = work.id,
    thread = threads.get(id) || [],
    history = mode === "chat" ? thread.slice(-8) : [];
  busy = true;
  byId("scoped-form").querySelector("button").disabled = true;
  notice(mode === "all" ? "正在查询各段票源…" : "助手正在规划…");
  try {
    const data = await api(endpoint() + "/assist", {
      method: "POST",
      body: { ...fields, mode, message, visit_id: visitID, history, revision: work.record?.revision },
    });
    if (seq !== work.version || !isCurrent()) return;
    if (mode === "chat") {
      thread.push({ role: "user", content: message }, { role: "assistant", content: data.message });
      threads.set(id, thread);
    }
    if (data.proposal) work.proposal = data.proposal;
    notice();
    if (mode === "chat") render();
    else renderReview();
    return data;
  } finally {
    if (seq === work.version) {
      busy = false;
      byId("scoped-form").querySelector("button").disabled = false;
    }
  }
}
byId("scoped-form").onsubmit = readable(async (e) => {
  e.preventDefault();
  const q = byId("scoped-question"),
    value = q.value.trim();
  if (value && (await assist("chat", value))) q.value = "";
});
export function conflicts(w) {
  const warnings = [];
  let earliest = w.depart_at;
  const wall = (value) => new Date(new Date(value).getTime() + 8 * 3600000).toISOString().slice(0, 16);
  function check(key, latest) {
    const legs = w.tickets?.[key]?.legs;
    if (!legs?.length) return;
    if ((earliest && wall(legs[0].departs) < earliest) || (latest && wall(legs.at(-1).arrives) > latest))
      warnings.push("已选 " + legs.map((l) => l.id).join(" → ") + " 与当前时间要求冲突，请重新选票。");
  }
  for (const visit of w.visits || []) {
    check(visit.id, visit.arrive);
    earliest = visit.leave;
    for (const d of visit.days || [])
      if (
        (visit.arrive && d.date < visit.arrive.slice(0, 10)) ||
        (visit.leave && d.date > visit.leave.slice(0, 10))
      )
        warnings.push(cityName(visit.city) + " " + d.date + " 的安排超出停留日期。");
  }
  if (w.return) {
    if (w.return_by === "depart") earliest = w.return_at;
    check("return", w.return_by === "arrive" ? w.return_at : "");
  }
  return warnings;
}
function summary(w) {
  const fields = new Map([
    ["行程名称", w.title],
    ["出发城市", cityName(w.origin)],
    ["最早出发", w.depart_at],
    [
      "返程",
      w.return ? (w.return_by === "arrive" ? "最晚到家 " : "最早启程 ") + (w.return_at || "待定") : "",
    ],
    ["每小时估值", w.hour_value + " 元"],
    ["停留顺序", (w.visits || []).map((v) => cityName(v.city)).join(" → ")],
  ]);
  for (const [i, v] of (w.visits || []).entries()) {
    const prefix = i + 1 + ". " + cityName(v.city) + " · ";
    for (const [label, value] of [
      ["抵达", v.arrive],
      ["离开", v.leave],
      ["预算", v.budget],
      ["偏好", v.interests],
      ["住宿名称或区域", v.hotel],
      ["游玩节奏", { normal: "适中", slow: "轻松", fast: "紧凑" }[v.pace]],
      ["最早出门", v.earliest_out],
      ["偏好晚起", v.late_start ? "是" : ""],
      ["入住时间", v.check_in],
      ["退房截止", v.check_out],
      ["住宿总费（元）", v.hotel_cost],
      ["市内交通费（元）", v.local_cost],
      ["到站至住宿（分钟）", v.arrival_minutes],
      ["住宿至离站（分钟）", v.access_minutes],
      ["退房取行李（分钟）", v.checkout_minutes],
      ["候车或安检（分钟）", v.boarding_minutes],
      ["住宿位置", v.hotel_point ? [v.hotel_point.lng, v.hotel_point.lat].join(", ") : ""],
    ])
      fields.set(prefix + label, value);
    for (const d of v.days || [])
      fields.set(
        prefix + d.date,
        [
          d.plan,
          ...(d.stops || []).map((p) =>
            [
              p.start,
              p.end,
              p.name,
              p.cost ? "¥" + p.cost : "",
              p.closed ? "闭馆" : "",
              p.open,
              p.close,
              p.lng && p.lat ? "(" + p.lng + ", " + p.lat + ")" : "",
            ]
              .filter(Boolean)
              .join(" "),
          ),
        ].join("\n"),
      );
  }
  for (const [key, route] of Object.entries(w.routes || {})) {
    if (route.via)
      fields.set(
        "指定中转 · " + (key === "return" ? "返程" : cityName(w.visits?.find((v) => v.id === key)?.city)),
        cityName(route.via),
      );
  }
  for (const [key, o] of Object.entries(w.tickets || {}))
    fields.set(
      "已选交通 " + (key === "return" ? "返程" : cityName(w.visits?.find((v) => v.id === key)?.city)),
      o.legs.map((l) => l.id).join(" → "),
    );
  return fields;
}
export function renderReview() {
  clearTimeout(quotaTimer);
  const p = work.proposal,
    show = p && ["chat", "plans", "map"].includes(state.page);
  byId("review").hidden = !show;
  if (!show) return;
  const isNew = p.before.id === noneID,
    before = isNew ? new Map() : summary(p.before.workspace),
    after = summary(p.after);
  byId("review-title").textContent = isNew ? "核对新行程" : "核对修改";
  const list = byId("changes");
  list.replaceChildren();
  for (const key of new Set([...before.keys(), ...after.keys()])) {
    const old = String(before.get(key) || ""),
      next = String(after.get(key) || "");
    if (old === next) continue;
    const row = node("div", null, "change");
    row.append(node("strong", key));
    if (old) row.append(node("del", old));
    row.append(node("span", next || "移除"));
    list.append(row);
  }
  byId("approve").disabled = !list.children.length;
  if (!list.children.length) list.append(node("p", "与已保存行程相同。"));
  for (const warning of conflicts(p.after)) list.append(node("p", warning));
  byId("approve").textContent = isNew ? "添加行程" : "确认修改";
  const until = accountStorage("agent-write-until", 0),
    wait = until - Date.now();
  byId("review-status").textContent =
    wait > 0
      ? "建议已保留，可在 " + new Date(until).toLocaleTimeString("zh-CN", { hour12: false }) + " 后确认。"
      : "";
  if (wait > 0) {
    byId("approve").disabled = true;
    quotaTimer = setTimeout(renderReview, wait + 100);
  }
}
byId("approve").onclick = async () => {
  const seq = work.version,
    p = work.proposal;
  if (!p) return;
  byId("approve").disabled = true;
  try {
    const r = await api(endpoint() + "/confirm", { method: "POST", body: { token: p.token } });
    if (seq === work.version) {
      if (work.id === "new") {
        threads.set(r.id, threads.get("new") || []);
        threads.delete("new");
      }
      accept(r);
    }
  } catch (err) {
    if (seq !== work.version) return;
    if (err.status === 429 && err.retryAfter)
      accountStorage("agent-write-until", 0, Date.now() + err.retryAfter * 1000);
    if (err.status === 409) await readable(() => select(work.id))();
    byId("review-status").textContent = err.message;
    notice(err.message);
  } finally {
    if (seq === work.version) renderReview();
  }
};
byId("discard").onclick = readable(async () => {
  const seq = work.version;
  await api(endpoint() + "/cancel", { method: "POST", body: { token: work.proposal.token } });
  if (seq === work.version) {
    work.proposal = null;
    renderReview();
  }
});
