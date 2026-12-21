import { renderHome } from "./home.js";
import { message as chatMessage } from "./markdown.js";
import { refreshHistory } from "./chat.js";
import { routeSegments } from "./route-conditions.js";
import { visitLodgings } from "./visit-lodging.js";

import {
  ask,
  accountStorage,
  api,
  byId,
  press,
  node,
  notice,
  readable,
  requireUser,
  state,
} from "./state.js";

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
  await Promise.all([catalog(), !page || state.page === "home" ? list() : undefined]);
  if (state.user !== owner) return;
  const id = accountStorage("active-trip", "new");
  if (!work.record) await select(id === "general" ? "new" : id);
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
  byId("assist-status").textContent = "";
  work.version++;
  work.id = id;
  work.record = work.proposal = null;
  busy = false;
  accountStorage("active-trip", "", id);
  render();
  if (!owner) return;
  try {
    const data = await api(endpoint(id));
    if (seq !== loadVersion || owner !== state.user) return;
    work.version++;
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

let historyOpen = !matchMedia("(max-width:767px)").matches;
function showMode(general) {
  state.general = general;
  byId("general-history").hidden = !general || !historyOpen;
  byId("general-chat").hidden = !general;
  byId("toggle-history").hidden = !general;
  byId("scoped-chat").hidden = general;
  byId("new-thread").hidden = general || work.id === "new";
  press(byId("general-mode"), general);
  press(byId("trip-mode"), !general);
  renderReview();
}
byId("toggle-history").onclick = () => {
  historyOpen = byId("general-history").hidden;
  byId("general-history").hidden = !historyOpen;
};
byId("general-mode").onclick = readable(async () => {
  showMode(true);
  if (state.user) await refreshHistory();
});
byId("trip-mode").onclick = () => showMode(false);
byId("new-thread").onclick = readable(async () => {
  if (requireUser()) await select("new");
});
function render() {
  const el = byId("current-trip");
  const options = [new Option("新行程", "new")];
  for (const r of records.values()) options.push(new Option(r.workspace?.title || r.title, r.id));
  if (more) options.push(new Option("加载更多行程…", "more"));
  el.replaceChildren(...options);
  el.value = work.id;
  el.hidden = !state.user;
  showMode(!!state.general);
  const log = byId("scoped-messages");
  log.replaceChildren(...(threads.get(work.id) || []).map((m) => chatMessage(m.role, m.content)));
  byId("scoped-form").querySelector("button").disabled = busy;
  renderHome(records, more);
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
    if (el.value === "new" && state.page !== "chat") {
      el.value = work.id;
      await editTrip(true);
      return;
    }
    if (state.page === "chat") showMode(false);
    await select(el.value);
  });
byId("more-journeys").onclick = readable(async () => {
  await list(true);
  render();
});
byId("create-trip").onclick = readable(async () => {
  if (requireUser()) {
    await catalog();
    await editTrip(true);
  }
});
byId("start-chat").onclick = readable(async () => {
  showMode(false);
  if (state.user) await select("new");
  location.hash = "chat";
});
export async function saveWorkspace(w, target = work, citySave, beforeRender) {
  if (!requireUser() || !target.record) throw new Error("请先载入行程。");
  const version = work.version;
  let r;
  try {
    r = await api(endpoint(target.id), {
      method: "PUT",
      body: { revision: target.record.revision, workspace: w, city_save: citySave },
    });
  } catch (err) {
    if (err.status === 409 && version === work.version) {
      await select(work.id);
      byId("trip-editor").close();
      notice("已载入最新行程，请重新核对修改。");
    }
    throw err;
  }
  if (version !== work.version) return;
  accept(r, citySave?.allow_conflicts ? "已保存草稿，请调整时间或预算冲突。" : undefined, beforeRender);
  return r;
}
function accept(r, message, beforeRender) {
  work.version++;
  busy = false;
  byId("assist-status").textContent = "";
  if (work.id !== r.id) {
    state.area = [];
    document.dispatchEvent(new Event("trip:clear-map"));
  }
  work.id = r.id;
  work.record = r;
  work.proposal = null;
  if (r.next_agent_write_at) accountStorage("agent-write-until", 0, Date.parse(r.next_agent_write_at));
  const previous = [...records];
  records.clear();
  records.set(r.id, r);
  for (const [key, row] of previous) if (key !== r.id) records.set(key, row);
  accountStorage("active-trip", "", r.id);
  const feedback = beforeRender?.(r);
  render();
  const warnings = conflicts(r.workspace);
  notice([message || feedback || "行程已保存。", ...warnings].join(" "), !!warnings.length);
}
let editing, editTarget;
export async function editTrip(create = false) {
  if (!requireUser()) return;
  const version = work.version;
  const id = create === true ? "new" : work.id;
  const record = (id === work.id && work.record) || (await api(endpoint(id))).record;
  if (version !== work.version) return;
  editTarget = { id, record, version };
  editing = structuredClone(record.workspace);
  byId("editor-title").textContent = id === "new" ? "创建行程" : "编辑行程";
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
  byId("trip-editor").querySelector(".editor-fields").scrollTop = 0;
}
export async function pickEndpoint(id, role) {
  if (!requireUser()) return;
  await editTrip();
  if (role === "origin") byId("trip-origin").value = cityName(id);
  if (role === "visit") {
    const empty = [...byId("edit-visits").querySelectorAll("input[type=text]")].find(
      (el) => !el.value.trim(),
    );
    if (empty) empty.value = cityName(id);
    else visitRow({ city: id });
  }
}
function visitRow(v) {
  const row = node("div", null, "visit"),
    c = input("text", cityName(v.city));
  c.setAttribute("list", "city-catalog");
  c.setAttribute("aria-label", "停留城市");
  c.placeholder = "搜索城市";
  row.dataset.id = v.id || crypto.randomUUID();
  const remove = action("移除", async () => {
    if (!v.id || (await ask("移除此城市及其安排？保存行程后生效。"))) row.remove();
  });
  remove.className = "danger text";

  const arrive = input("datetime-local", v.arrive),
    leave = input("datetime-local", v.leave);
  row.append(c, remove);
  const times = node("div", null, "fields");
  field(times, "抵达时间", arrive);
  field(times, "离开时间", leave);
  row.append(times);
  row.read = () => {
    const city = cityID(c.value);
    return {
      ...(v.city === city ? v : {}),
      id: row.dataset.id,
      city,
      arrive: arrive.value,
      leave: leave.value,
    };
  };
  byId("edit-visits").append(row);
}
byId("add-visit").onclick = () => {
  visitRow({});
  byId("edit-visits").lastElementChild.querySelector("input").focus();
};
byId("close-editor").onclick = () => byId("trip-editor").close();
byId("trip-return").onchange = (e) => {
  byId("return-fields").hidden = !e.target.checked;
};
byId("trip-form").onsubmit = async (e) => {
  e.preventDefault();
  const submit = e.submitter || byId("trip-form").querySelector(".primary");
  if (submit.disabled) return;
  submit.disabled = true;
  try {
    const visits = Array.from(byId("edit-visits").children)
      .filter((row) => row.querySelector("input").value.trim())
      .map((row) => row.read());
    if (editTarget.version !== work.version) throw new Error("行程已有变化，请关闭后重新编辑。");
    await saveWorkspace(
      {
        ...editing,
        title: byId("trip-name").value,
        origin: cityID(byId("trip-origin").value),
        depart_at: byId("trip-depart").value,
        visits,
        return: byId("trip-return").checked,
        return_at: byId("return-time").value,
        return_by: byId("return-type").value,
      },
      editTarget,
    );
    byId("trip-editor").close();
  } catch (err) {
    byId("editor-error").textContent = err.message;
  } finally {
    submit.disabled = false;
  }
};
export async function assist(mode, message, visitID = "", fields = {}, isCurrent = () => true) {
  if (!requireUser()) return;
  if (!work.record) throw new Error("行程尚未载入，请稍后重试。");
  if (busy) throw new Error("助手正在处理上一条请求。");
  const seq = work.version,
    id = work.id,
    thread = threads.get(id) || [],
    history = mode === "chat" ? thread.slice(-8) : [];
  busy = true;
  byId("scoped-form").querySelector("button").disabled = true;
  let pending;
  if (mode === "chat") {
    byId("assist-status").textContent = "正在规划…";
    pending = chatMessage("user", message);
    byId("scoped-messages").append(pending);
    pending.scrollIntoView({ block: "nearest" });
  }
  try {
    const data = await api(endpoint() + "/assist", {
      method: "POST",
      body: { ...fields, mode, message, visit_id: visitID, history, revision: work.record?.revision },
    });
    if (seq !== work.version) return;
    if (!isCurrent()) {
      if (mode === "city" && data.proposal) {
        work.proposal = null;
        renderReview();
        document.dispatchEvent(new Event("trip:proposal"));
        try {
          await api(endpoint(id) + "/cancel", { method: "POST", body: { token: data.proposal.token } });
        } catch (err) {
          if (err.status !== 409) throw err;
        }
      }
      return;
    }
    if (mode === "chat") {
      thread.push({ role: "user", content: message }, { role: "assistant", content: data.message });
      threads.set(id, thread);
    }
    if (data.proposal) work.proposal = data.proposal;
    if (mode === "chat") {
      render();
      const viewport = byId("scoped-messages").parentElement;
      viewport.scrollTop = viewport.scrollHeight;
    } else renderReview();
    return data;
  } finally {
    pending?.remove();
    if (seq === work.version) {
      busy = false;
      byId("assist-status").textContent = "";
      byId("scoped-form").querySelector("button").disabled = false;
    }
  }
}
byId("scoped-form").onsubmit = readable(async (e) => {
  e.preventDefault();
  const q = byId("scoped-question"),
    value = q.value.trim();
  if (!value || busy || !requireUser()) return;
  const version = work.version;
  q.value = "";
  q.oninput();
  try {
    await assist("chat", value);
  } catch (error) {
    if (version === work.version && !q.value) {
      q.value = value;
      q.oninput();
    }
    throw error;
  }
});
export function conflicts(w) {
  const warnings = [];
  const wall = (value) => new Date(new Date(value).getTime() + 8 * 3600000).toISOString().slice(0, 16);
  for (const { key, earliest, latest } of routeSegments(w)) {
    const legs = w.tickets?.[key]?.legs;
    if (!legs?.length) continue;
    if ((earliest && wall(legs[0].departs) < earliest) || (latest && wall(legs.at(-1).arrives) > latest))
      warnings.push("已选 " + legs.map((l) => l.id).join(" → ") + " 与当前时间要求冲突，请重新选票。");
  }
  for (const visit of w.visits || []) {
    for (const day of visit.days || []) {
      let end = "";
      for (const stop of day.stops || []) {
        if (stop.start && ((stop.end && stop.end <= stop.start) || stop.start < end))
          warnings.push(day.date + " " + stop.name + " 的时间有冲突，请调整。");
        if (stop.end) end = stop.end;
      }
    }
    for (const d of visit.days || [])
      if (
        (visit.arrive && d.date < visit.arrive.slice(0, 10)) ||
        (visit.leave && d.date > visit.leave.slice(0, 10))
      )
        warnings.push(cityName(visit.city) + " " + d.date + " 的安排超出停留日期。");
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
      ["游玩节奏", { normal: "适中", slow: "轻松", fast: "紧凑" }[v.pace]],
      ["最早出门", v.earliest_out],
      ["偏好晚起", v.late_start ? "是" : ""],
      ["市内交通费（元）", v.local_cost],
      ["到站至住宿（分钟）", v.arrival_minutes],
      ["住宿至离站（分钟）", v.access_minutes],
      ["退房取行李（分钟）", v.checkout_minutes],
      ["候车或安检（分钟）", v.boarding_minutes],
    ])
      fields.set(prefix + label, value);
    for (const [index, stay] of visitLodgings(v).entries()) {
      fields.set(prefix + "住宿 " + (index + 1), [stay.hotel, stay.hotel_address,
        [stay.from, stay.to].filter(Boolean).join(" 至 "), stay.check_in && "入住 " + stay.check_in,
        stay.check_out && "退房 " + stay.check_out, stay.cost && "¥" + stay.cost,
        stay.transfer_minutes && "换宿接驳 " + stay.transfer_minutes + " 分钟",
        stay.hotel_point && !stay.hotel_address && stay.hotel_point.lng + ", " + stay.hotel_point.lat].filter(Boolean).join(" · "));
    }
    for (const bag of v.baggage || []) {
      const stay = visitLodgings(v).find((s) => s.id === bag.lodging_id);
      const choice = { carry: "随身携带", store: "寄存后取回", undecided: "待决定" }[bag.mode];
      fields.set(prefix + bag.date + " 行李", [choice, stay?.hotel || bag.location || bag.address,
        bag.drop_at && "寄存 " + bag.drop_at, bag.pickup_at && "取回 " + bag.pickup_at,
        bag.drop_minutes && "寄存 " + bag.drop_minutes + " 分钟", bag.pickup_minutes && "取回 " + bag.pickup_minutes + " 分钟"].filter(Boolean).join(" · "));
    }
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
              p.address,
              p.notes,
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
    slot = byId(state.page + "-review"),
    show = p && slot && !(state.page === "chat" && state.general);
  (slot || document.querySelector("main")).append(byId("review"));
  byId("review").hidden = !show;
  if (!show) return;
  const isNew = p.before.id === noneID,
    before = isNew ? new Map() : summary(p.before.workspace),
    after = summary(p.after);
  byId("review-title").textContent = isNew ? "核对新行程" : "核对修改";
  const list = byId("changes");
  const details = byId("city-review-details");
  if (state.page === "plans") {
    if (list.parentElement !== details) {
      details.open = false;
      details.append(list);
    }
    details.hidden = false;
  } else if (list.parentElement === details) {
    details.before(list);
    details.hidden = true;
  }
  list.replaceChildren();
  for (const key of new Set([...before.keys(), ...after.keys()])) {
    const old = String(before.get(key) || ""),
      next = String(after.get(key) || "");
    if (old === next) continue;
    const row = node("div", null, "change");
    row.append(node("small", !old ? "新增" : !next ? "移除" : "修改", "tag"), node("strong", key));
    if (old) row.append(node("del", old));
    if (next) row.append(node("span", next));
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
  const proposal = work.proposal;
  if (!proposal || !(await ask("放弃这份未保存的建议？")) || work.proposal !== proposal) return;
  const seq = work.version;
  await api(endpoint() + "/cancel", { method: "POST", body: { token: proposal.token } });
  if (seq === work.version) {
    work.proposal = null;
    renderReview();
    document.dispatchEvent(new Event("trip:proposal"));
  }
});
