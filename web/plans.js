import {
  accountStorage,
  api,
  byId,
  listButton,
  node,
  notice,
  readable,
  requireUser,
  state,
} from "./state.js";
import { renderRouteMap } from "./maps.js";

const statuses = { pending: "排队中", running: "规划中", succeeded: "已完成", failed: "未完成" };
let tasks = [];
let taskPage = 0;
let currentTask = "";
let detailMap;
let detailVersion = 0;
let notifications = [];

function clearDetail() {
  detailVersion++;
  detailMap?.remove();
  detailMap = undefined;
  byId("task-detail").replaceChildren();
}

export function clearPlans() {
  tasks = [];
  taskPage = 0;
  notifications = [];
  byId("tasks").replaceChildren();
  byId("more-tasks").hidden = true;
  byId("notifications").replaceChildren();
  byId("unread").textContent = "";
  showDraft();
}

function showDraft() {
  currentTask = "";
  clearDetail();
  byId("task-title").textContent = "创建计划";
  byId("task-detail").hidden = true;
  byId("new-plan").hidden = true;
  byId("plan-form").hidden = false;
  switchForm();
}

export function openTripDraft({ destination, start = "", end = "" }) {
  showDraft();
  byId("plan-type").value = "trip";
  byId("destination").value = destination;
  byId("start-date").value = start;
  byId("end-date").value = end;
  switchForm();
  location.hash = "plans";
  byId("legacy-plans").showModal();
}

function switchForm() {
  const ticket = byId("plan-type").value === "ticket";
  byId("origin-fields").hidden = !ticket;
  byId("ticket-fields").hidden = !ticket;
  byId("end-field").hidden = ticket;
  byId("trip-fields").hidden = ticket;
  byId("origin").required = ticket;
  byId("start-date").required = ticket;
  byId("destination").placeholder = ticket ? "杭州东" : "杭州";
  byId("clear-plan-area").hidden = !state.area.length;
}

function setList() {
  const list = byId("tasks");
  list.replaceChildren();
  for (const task of tasks) {
    listButton(
      list,
      (task.title || "旅行计划") + " · " + statuses[task.status],
      readable(() => openTask(task.async_id)),
      task.async_id === currentTask,
    );
  }
}

function updateNotifications(data) {
  if (!state.settings.notify) return;
  const records = new Map(accountStorage("notifications", []).map((item) => [item.id, item]));
  for (const task of data) {
    if (!["succeeded", "failed"].includes(task.status) || records.has(task.async_id)) continue;
    records.set(task.async_id, {
      id: task.async_id,
      title: task.title || "旅行计划",
      status: task.status,
      read: false,
    });
  }
  notifications = Array.from(records.values()).slice(0, 100);
  accountStorage("notifications", [], notifications);
  renderNotifications();
}

export function renderNotifications() {
  notifications = accountStorage("notifications", []);
  const unread = notifications.filter((message) => !message.read).length;
  byId("bell").classList.toggle("unread", !!unread);
  byId("unread").textContent = unread ? "(" + unread + ")" : "";
  const list = byId("notifications");
  list.replaceChildren();
  if (!notifications.length) list.append(node("li", "暂无任务消息"));
  for (const message of notifications) {
    listButton(
      list,
      (message.read ? "" : "未读 · ") + message.title + " · " + statuses[message.status],
      readable(async () => {
        message.read = true;
        accountStorage("notifications", [], notifications);
        renderNotifications();
        location.hash = "plans";
        await openTask(message.id);
      }),
    );
  }
}

export async function refreshPlans(background = false, next = false) {
  if (!state.user) return;
  const owner = state.user;
  const page = next ? taskPage + 1 : 1;
  const data = await api("/async/tasks?page_size=20&page=" + page);
  if (owner !== state.user) return;
  const list = data.tasks ?? [];
  updateNotifications(list);
  if (next || !background || taskPage <= 1) {
    taskPage = page;
    tasks = (next ? tasks : []).concat(list);
    setList();
    byId("more-tasks").hidden = data.pagination.total_pages <= page;
  }
  if (background && currentTask && state.page === "plans" && !detailMap) {
    const selected = tasks.find((task) => task.async_id === currentTask);
    if (
      (selected && ["pending", "running"].includes(selected.status)) ||
      byId("task-detail").dataset.running === "true"
    ) {
      await openTask(currentTask);
    }
  }
}

async function openTask(id) {
  currentTask = id;
  const version = ++detailVersion;
  const task = await api("/async/" + encodeURIComponent(id));
  if (version !== detailVersion || id !== currentTask) return;
  renderTask(task);
  updateNotifications([task]);
  setList();
}

function renderTask(task) {
  clearDetail();
  byId("task-title").textContent = task.title || "旅行计划";
  const detail = byId("task-detail");
  detail.hidden = false;
  byId("new-plan").hidden = false;
  byId("plan-form").hidden = true;
  const running = ["pending", "running"].includes(task.status);
  detail.dataset.running = String(running);
  detail.append(node("p", statuses[task.status]));

  if (running) {
    const phases = node("ol", null, "phase-list");
    const phasesOnly = (task.graph?.phase_nodes ?? []).filter((phase) => phase.type === "phase");
    for (const phase of phasesOnly) phases.append(node("li", phase.label + " · " + statuses[phase.status]));
    detail.append(phases);
    if (task.current_summary) detail.append(node("p", task.current_summary));
    return;
  }
  if (task.status === "failed") {
    detail.append(node("p", task.error?.errmsg || "规划未能完成，请重试。"));
    return;
  }
  if (task.result) detail.append(node("p", task.result, "answer"));
  for (const option of task.ticket_choices?.choices ?? []) {
    const section = node("details");
    section.append(
      node(
        "summary",
        [option.train_number, option.dest + " 至 " + option.arrival, option.price]
          .filter(Boolean)
          .join(" · "),
      ),
    );
    if (option.time)
      section.append(node("p", [option.time, option.duration, option.seat].filter(Boolean).join(" · ")));
    for (const leg of option.segments ?? []) {
      section.append(
        node(
          "p",
          [leg.from + " 至 " + leg.to, leg.train_number, leg.time, leg.price].filter(Boolean).join(" · "),
        ),
      );
    }
    if (option.risk) section.append(node("p", option.risk));
    detail.append(section);
  }
  for (const option of task.trip_choices?.choices ?? []) {
    const entry = node("details");
    entry.append(node("summary", option.title || option.name || "备选行程"));
    if (option.summary) entry.append(node("p", option.summary));
    detail.append(entry);
  }
  const days = task.trip_route?.days ?? [];
  if (days.length) {
    const container = node("div");
    container.id = "result-map";
    detail.append(container);
    const version = detailVersion;
    renderRouteMap(container, days)
      .then((instance) => {
        if (version !== detailVersion) instance?.remove();
        else detailMap = instance;
      })
      .catch(() => {
        container.replaceWith(node("p", "路线地图暂时无法加载。"));
      });
  }
  for (const day of days) {
    detail.append(node("h3", [day.date, day.theme].filter(Boolean).join(" · ")));
    const stops = node("ol");
    for (const stop of day.stops ?? []) {
      stops.append(node("li", [stop.name, stop.start_time, stop.description].filter(Boolean).join(" · ")));
    }
    detail.append(stops);
  }
}

function formValues(ticket) {
  const value = (id) => byId(id).value.trim();
  const dest = value("destination");
  const notes = value("plan-notes");
  if (ticket) {
    return {
      dest: value("origin"),
      arrival: dest,
      travel_date: value("start-date"),
      notes,
      accept_transfer: byId("transfer").checked,
      seat_types: value("seat"),
      preference: value("ticket-preference"),
      latest_arrival: value("latest-arrival"),
      max_budget_cny: value("budget") || undefined,
      transfer_area: state.area.length ? state.area : undefined,
    };
  }
  return {
    dest,
    start_date: value("start-date"),
    end_date: value("end-date"),
    preferences: value("preferences")
      .split(/[、,，]/)
      .map((item) => item.trim())
      .filter(Boolean),
    notes,
  };
}

byId("plan-form").onsubmit = readable(async (event) => {
  event.preventDefault();
  if (!requireUser()) return;
  const submit = event.submitter;
  if (submit?.disabled) return;
  if (submit) submit.disabled = true;
  const ticket = byId("plan-type").value === "ticket";
  try {
    const task = await api(ticket ? "/agent/tickets/async" : "/agent/trips/async", {
      method: "POST",
      body: formValues(ticket),
      map: ticket,
    });
    await openTask(task.async_id);
    await refreshPlans();
  } finally {
    if (submit) submit.disabled = false;
  }
});

byId("plan-type").onchange = switchForm;
byId("refresh-plans").onclick = readable(() => refreshPlans());
byId("more-tasks").onclick = readable(() => refreshPlans(false, true));
byId("new-plan").onclick = showDraft;
byId("clear-plan-area").onclick = () => {
  state.area = [];
  switchForm();
};
document.addEventListener("trip:apply-area", () => {
  byId("plan-type").value = "ticket";
  showDraft();
  location.hash = "plans";
  byId("legacy-plans").showModal();
});
byId("read-all").onclick = () => {
  for (const message of notifications) message.read = true;
  accountStorage("notifications", [], notifications);
  renderNotifications();
};
