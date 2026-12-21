import { markdown } from "./markdown.js";
import { ask, byId, node, press, readable, state } from "./state.js";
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
import { createCityRouteMap } from "./maps.js";
import { cityStayEditor } from "./city-stay.js";
import { cityRouteScene, hasRoutePoint, routeDateLabel, stopGap, stopNotesLabel, stopTimeLabel } from "./city-route-data.js";
import { visitLodgings } from "./visit-lodging.js";

const cityFieldLabels = {
  hotel: "住宿", budget: "本城预算", interests: "游玩偏好", pace: "游玩节奏",
  earliest_out: "最早出门", late_start: "偏好晚起", hotel_cost: "住宿总费", local_cost: "市内交通费",
};

function appliedConditions(visit, initial, locked = []) {
  const values = {
    hotel: visit.hotel, budget: visit.budget ? "¥" + visit.budget : "不限",
    interests: visit.interests, pace: { slow: "轻松", normal: "适中", fast: "紧凑" }[visit.pace],
    earliest_out: visit.earliest_out, late_start: visit.late_start ? "是" : "否",
    hotel_cost: visit.hotel_cost ? "¥" + visit.hotel_cost : "未填写",
    local_cost: visit.local_cost ? "¥" + visit.local_cost : "未填写",
  };
  return Object.entries(cityFieldLabels)
    .filter(([key]) => locked.includes(key) || (visit[key] || "") !== (initial[key] || ""))
    .map(([key, label]) => label + " " + (values[key] || "未指定"));
}

function issueText(issue) {
  return [issue.date, issue.message].filter(Boolean).join(" ");
}

function stopAttention(stop, notes) {
  const checks = [];
  if (!notes.includes("门票、预约规则与开放时间")) {
    if (!(stop.cost > 0)) checks.push("费用、预约要求");
    if (!stop.closed && !(stop.open && stop.close)) checks.push("开放时间");
  }
  if (!hasRoutePoint(stop)) checks.push("地点位置");
  if (!checks.length) return "";
  const items = checks.length > 1 ? checks.slice(0, -1).join("、") + "与" + checks.at(-1) : checks[0];
  return "请出发前自行核对" + stop.name + "的" + items + "。";
}

let selected = "",
  map,
  generation = 0;
let drawn = -1;
let focusRequest;
let dateScope = "";
let routeDate;
let refreshProposal;
let rememberDraft;
let scheduleOpen = true;
const drafts = new Map();
const narrow = matchMedia("(max-width: 767px)");
document.addEventListener("trip:proposal", () => {
  if (state.page === "plans") refreshProposal?.();
});
document.addEventListener("trip:focus", ({ detail }) => {
  if (detail.page === "plans" && detail.id) {
    selected = detail.id;
    focusRequest = detail;
    drawn = -1;
  }
});
function draw() {
  rememberDraft?.();
  rememberDraft = undefined;
  drawn = work.version;
  byId("city-choice").replaceChildren();
  const seq = ++generation,
    root = byId("city-work"),
    w = content();
  map?.remove();
  map = undefined;
  refreshProposal = undefined;
  document.querySelector("main").append(byId("review"));
  root.replaceChildren();
  const pane = node("div", null, "panel city-plan-panel"),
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
  root.classList.remove("city-map-only");
  const choose = node("select");
  w.visits.forEach((v, i) => choose.append(new Option(i + 1 + ". " + cityName(v.city), v.id)));
  if (!w.visits.some((v) => v.id === selected)) selected = w.visits[0].id;
  choose.value = selected;
  choose.onchange = () => {
    selected = choose.value;
    draw();
  };
  field(byId("city-choice"), "停留城市", choose);
  let savedVisit = w.visits.find((visit) => visit.id === selected);
  const scope = JSON.stringify([state.base, state.user?.id, work.id, savedVisit.id]);
  const cached = drafts.get(scope);
  if (cached && cached.base !== JSON.stringify(savedVisit)) drafts.delete(scope);
  const draft = drafts.get(scope);
  const v = draft?.visit || savedVisit,
    form = node("form"),
    grid = node("div", null, "fields");
  if (scope !== dateScope) {
    routeDate = undefined;
    scheduleOpen = true;
    dateScope = scope;
  }
  pane.append(form);
  for (const warning of conflicts(w)) pane.prepend(node("p", warning, "warning"));
  const basic = node("details"),
    preferences = node("details");
  basic.append(node("summary", "停留时间"), grid);
  preferences.append(node("summary", "游玩偏好与节奏"));
  form.append(basic);
  basic.open = !v.days?.length;
  const arrive = field(grid, "抵达时间", input("datetime-local", v.arrive));
  const leave = field(grid, "离开时间", input("datetime-local", v.leave));
  const index = w.visits.indexOf(savedVisit);
  const inbound = w.tickets?.[v.id]?.legs?.at(-1);
  const outbound = w.tickets?.[w.visits[index + 1]?.id || "return"]?.legs?.[0];
  let picking;
  const explicit = new Set(v.explicit_fields || Object.keys(cityFieldLabels).filter((key) => v[key]));
  if (v.explicit_fields == null) {
    for (const key of ["lodgings", "baggage", "arrival_minutes", "access_minutes", "boarding_minutes"])
      if (Array.isArray(v[key]) ? v[key].length : v[key]) explicit.add(key);
  }
  if (v.lodgings == null && explicit.has("hotel")) explicit.add("lodgings");
  const lodging = cityStayEditor(v, inbound, outbound, () => arrive.value.slice(0, 10), (key) => {
    explicit.add(key);
    redraw();
  }, (status, choose) => {
    if (!map) {
      status.textContent = "地图暂不可用，可以填写详细地址。";
      status.hidden = false;
      return;
    }
    picking = choose;
    status.textContent = "点击地图上的住宿位置。";
    status.hidden = false;
    canvas.classList.add("picking");
    if (narrow.matches) setMapOnly(true);
    canvas.scrollIntoView({ block: "nearest" });
  });
  form.append(lodging.timeline, lodging.baggage, lodging.costs, preferences);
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
  for (const [key, control] of Object.entries({
    interests, pace, earliest_out: earliest, late_start: late,
  })) {
    control.addEventListener("input", () => {
      if (control.type === "checkbox" || control.value !== "") explicit.add(key);
      else explicit.delete(key);
    });
  }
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
  const schedule = node("section", null, "city-schedule");
  const scheduleHeader = node("div", null, "city-schedule-header");
  const scheduleBody = node("div");
  scheduleBody.id = "city-schedule-body";
  const itineraryTitle = action("每日安排", () => setScheduleOpen(scheduleBody.hidden));
  itineraryTitle.className = "text city-schedule-toggle";
  itineraryTitle.setAttribute("aria-controls", scheduleBody.id);
  const scheduleTitle = node("h2");
  scheduleTitle.append(itineraryTitle);
  const itineraryDates = node("select");
  itineraryDates.setAttribute("aria-label", "每日安排日期");
  scheduleHeader.append(scheduleTitle, itineraryDates);
  schedule.append(scheduleHeader, scheduleBody);
  const modes = node("div", null, "switch city-plan-modes");
  const previewButton = action("AI 预览", () => setPreview(true));
  const editButton = action("手动安排", () => setPreview(false));
  modes.setAttribute("role", "group");
  modes.setAttribute("aria-label", "安排版本");
  modes.append(previewButton, editButton);
  const days = node("div", null, "city-edit-days");
  const draftDays = node("div", null, "city-draft-days");
  scheduleBody.append(modes, days, draftDays);
  form.prepend(schedule);
  form.append(assistant);

  const toolbar = node("div", null, "city-route-toolbar");
  const mobile = node("div", null, "switch city-route-mobile");
  const showList = action("行程", () => setMapOnly(false));
  const showMap = action("地图", () => setMapOnly(true));
  mobile.setAttribute("role", "group");
  mobile.setAttribute("aria-label", "城市内规划视图");
  mobile.append(showList, showMap);
  const dates = node("select");
  dates.setAttribute("aria-label", "地图日期");
  toolbar.append(mobile, dates);
  root.prepend(toolbar);
  const mapPanel = node("aside", null, "city-route-map");
  mapPanel.setAttribute("aria-label", "行程地图");
  const canvas = node("div", null, "preview-map");
  const mapInner = node("div", null, "map-inner");
  const legend = node("ul", null, "city-route-legend");
  const mapNote = node("p", null, "city-route-note");
  canvas.append(mapInner);
  mapPanel.append(canvas, legend, mapNote);
  root.append(mapPanel);
  const city = work.cities.find((c) => c.id === v.city);
  let scene, lastScene, activeStop = "", previewVisit, showPreview = false, stopNumber = 0;
  let pendingStops = new Map();
  const editStops = new Map();
  const manualSettings = [basic, lodging.timeline, lodging.baggage, lodging.costs, preferences];
  const controls = node("div", null, "actions");
  schedule.after(controls);
  let saving = false;

  function setScheduleOpen(value) {
    scheduleOpen = value;
    scheduleBody.hidden = !value;
    itineraryTitle.setAttribute("aria-expanded", String(value));
  }
  setScheduleOpen(scheduleOpen);

  function setMapOnly(value) {
    root.classList.toggle("city-map-only", value);
    press(showList, !value);
    press(showMap, value);
    if (value) requestAnimationFrame(() => map?.resize());
  }
  setMapOnly(false);
  function pickPoint(point) {
    if (!picking) return false;
    const choose = picking;
    picking = undefined;
    canvas.classList.remove("picking");
    choose(point);
    if (narrow.matches) setMapOnly(false);
    return true;
  }
  function focusStop(key, fromMap = false) {
    const item = (showPreview ? pendingStops : editStops).get(key);
    if (!item?.isConnected) return;
    activeStop = key;
    for (const previous of root.querySelectorAll(".city-stop[aria-current]")) previous.removeAttribute("aria-current");
    item.setAttribute("aria-current", "true");
    map?.select(key, !fromMap);
    if (fromMap) {
      if (narrow.matches) setMapOnly(false);
      setScheduleOpen(true);
      item.open = true;
      const summary = item.querySelector("summary");
      summary.focus({ preventScroll: true });
      summary.scrollIntoView({ block: "nearest" });
    }
  }
  function currentDate(allDates) {
    if (!allDates.includes(routeDate)) routeDate = "all";
    return routeDate;
  }
  function redraw() {
    const rows = [...(showPreview ? draftDays : days).children].filter((row) => row.readRoute);
    const daysData = rows.map((row) => row.readRoute());
    const allDates = [...new Set(daysData.map((day) => day.date).filter(Boolean))].sort();
    const date = currentDate(allDates);
    for (const select of [itineraryDates, dates]) {
      if (select.options.length !== allDates.length + 1 || allDates.some((day, i) => select.options[i + 1]?.value !== day)) {
        select.replaceChildren(new Option("全部", "all"), ...allDates.map((day) => new Option(routeDateLabel(day), day)));
      }
      select.hidden = !allDates.length;
      select.value = date;
    }
    rows.forEach((row, i) => { row.hidden = date !== "all" && !!daysData[i].date && daysData[i].date !== date; });
    scene = cityRouteScene(daysData, showPreview ? visitLodgings(previewVisit) : lodging.read().lodgings, date);
    scene.legend = date === "all" && scene.legend.length > 1 ? scene.legend : [];
    const sceneKey = JSON.stringify(scene);
    if (sceneKey === lastScene) return;
    lastScene = sceneKey;
    legend.replaceChildren(...scene.legend.map(([day, color]) => {
      const item = node("li"), dot = node("span");
      dot.style.backgroundColor = color;
      item.append(dot, routeDateLabel(day));
      return item;
    }));
    legend.hidden = !scene.legend.length;
    mapNote.textContent = [scene.lines.length && "箭头表示行程顺序", scene.unknown && "请确认 " + scene.unknown + " 处活动的位置",
      scene.missingLodging && "请确认住宿位置"].filter(Boolean).join(" · ");
    if (map) map.update(scene);
  }
  itineraryDates.onchange = dates.onchange = ({ currentTarget }) => {
    routeDate = currentTarget.value;
    redraw();
  };

  function setPreview(value) {
    showPreview = value && !!previewVisit;
    activeStop = "";
    for (const item of root.querySelectorAll(".city-stop[aria-current]")) item.removeAttribute("aria-current");
    picking = undefined;
    canvas.classList.remove("picking");
    map?.select("");
    modes.hidden = !previewVisit;
    press(previewButton, showPreview);
    press(editButton, !showPreview);
    for (const node of [...manualSettings, days, controls]) node.hidden = showPreview;
    draftDays.hidden = !showPreview;
    redraw();
  }
  function syncPreview(open = true) {
    const proposal = work.proposal;
    const next = proposal?.after?.visits?.find((visit) => visit.id === v.id);
    const before = proposal?.before?.workspace?.visits?.find((visit) => visit.id === v.id);
    const changed = next && JSON.stringify(next) !== JSON.stringify(before) ? next : undefined;
    if (changed === previewVisit) return;
    previewVisit = changed;
    pendingStops = new Map();
    draftDays.replaceChildren();
    if (previewVisit) renderDraft(previewVisit.days || []);
    setPreview(open && !!previewVisit);
  }

  function stopSummary(stop) {
    const summary = node("summary");
    summary.append(node("span", stopTimeLabel(stop), "city-stop-time"), node("strong", stop.name || "新活动"));
    return summary;
  }
  function mapButton(container, key, point) {
    const locate = action("在地图查看", () => {
      if (narrow.matches) setMapOnly(true);
      requestAnimationFrame(() => {
        if (!container.isConnected) return;
        map?.resize();
        focusStop(key);
        if (narrow.matches) canvas.scrollIntoView({ block: "nearest" });
      });
    });
    locate.className = "text";
    locate.hidden = !hasRoutePoint(point);
    container.append(locate);
    return locate;
  }
  function renderDraft(draft) {
    const ordered = [...draft].sort((a, b) => a.date.localeCompare(b.date));
    for (const [index, day] of ordered.entries()) {
      const row = node("section", null, "day-editor");
      row.append(node("h3", routeDateLabel(day.date)));
      if (day.plan) {
        const notes = node("details", null, "city-day-note");
        notes.append(node("summary", "当日说明"), node("p", day.plan));
        row.append(notes);
      }
      const timeline = node("div", null, "stops");
      const stops = (day.stops || []).map((stop, i) => ({ ...stop, key: "draft-" + index + "-" + i }));
      for (const [i, stop] of stops.entries()) {
        const item = node("details", null, "stop city-stop");
        const summary = stopSummary(stop);
        summary.onclick = () => focusStop(stop.key);
        const content = node("div", null, "city-stop-body");
        if (stop.address) content.append(node("p", stop.address));
        const notes = stopNotesLabel(stop);
        if (notes) content.append(node("p", notes));
        if (stop.closed || stop.open && stop.close)
          content.append(node("p", stop.closed ? "当天闭馆" : "开放 " + stop.open + "–" + stop.close));
        if (stop.cost > 0) content.append(node("p", "费用 ¥" + stop.cost));
        const gap = stopGap(stops[i - 1], stop);
        if (gap) content.append(node("p", "与上一站间隔 " + gap + " 分钟"));
        const attention = stopAttention(stop, notes);
        if (attention && attention !== notes) content.append(node("p", attention));
        mapButton(content, stop.key, stop);
        item.append(summary, content);
        pendingStops.set(stop.key, item);
        timeline.append(item);
      }
      if (!stops.length && !day.plan) row.append(node("p", "活动待安排"));
      row.append(timeline);
      row.readRoute = () => ({ date: day.date, stops });
      draftDays.append(row);
    }
    if (!ordered.length) draftDays.append(node("p", "方案暂未安排活动"));
  }
  function addDay(d = {}, savedDate = "") {
    const row = node("div", null, "day-editor");
    row.savedDate = savedDate;
    const date = field(row, "日期", input("date", d.date));
    date.required = true;
    const plan = field(row, "安排", node("textarea"));
    plan.rows = 2;
    plan.value = d.plan || "";
    const head = node("div", null, "row"),
      stops = node("div", null, "stops");
    const remove = action("移除这天", async () => {
      if (saving) return;
      const message = savedDate ? "移除这一天已保存的安排和活动？确认后立即保存。" : "移除当天安排及活动？";
      if (!(await ask(message)) || seq !== generation || saving) return;
      const removeRow = () => {
        if (routeDate === date.value) routeDate = "all";
        for (const item of stops.children) editStops.delete(item.routeKey);
        row.remove();
        redraw();
      };
      if (!savedDate) {
        removeRow();
        return;
      }
      const next = structuredClone(content());
      const visit = next.visits.find((stop) => stop.id === v.id);
      visit.days = (visit.days || []).filter((day) => day.date !== savedDate);
      await saveCity(next, (record) => {
        const saved = record.workspace.visits.find((stop) => stop.id === v.id);
        if (seq === generation) {
          savedVisit = saved;
          baseline.days = baseline.days.filter((day) => day.date !== savedDate);
          drawn = work.version;
          removeRow();
          syncPreview(false);
          return hasDraft() ? "已移除当天安排，其他更改尚未保存。" : "已移除当天安排。";
        }
        rememberDraft?.();
        rememberDraft = undefined;
        const pending = drafts.get(scope);
        if (pending) {
          pending.base = JSON.stringify(saved);
          pending.baseline.days = pending.baseline.days.filter((day) => day.date !== savedDate);
          pending.visit.days = pending.visit.days.filter((_, index) => pending.savedDates[index] !== savedDate);
          pending.savedDates = pending.savedDates.filter((day) => day !== savedDate);
        }
        return "已移除当天安排。";
      });
    });
    remove.className = "danger text";
    head.append(date.parentNode, remove);
    row.prepend(head);
    row.append(stops);
    function addStop(p = {}) {
      const item = node("details", null, "stop city-stop");
      const key = "edit-" + ++stopNumber;
      item.routeKey = key;
      editStops.set(key, item);
      const summary = stopSummary(p);
      summary.onclick = () => focusStop(key);
      const body = node("div", null, "city-stop-body");
      item.append(summary, body);
      const name = field(body, "活动或地点", input("text", p.name));
      name.required = true;
      const time = node("div", null, "fields");
      body.append(time);
      const start = field(time, "开始", input("time", p.start));
      const end = field(time, "结束", input("time", p.end));
      const meta = node("div", null, "actions");
      const locate = mapButton(meta, key, p);
      const del = action("移除", async () => {
        if (await ask("移除这项活动？")) {
          editStops.delete(key);
          const next = item.nextElementSibling;
          item.remove();
          next?.updateGap();
          redraw();
        }
      });
      del.className = "danger text";
      meta.append(del);
      const fields = node("div", null, "fields");
      const lng = field(fields, "经度", input("number", p.lng || "")),
        lat = field(fields, "纬度", input("number", p.lat || ""));
      const cost = field(fields, "费用（元）", input("number", p.cost || ""));
      const address = field(body, "地址", input("text", p.address));
      address.maxLength = 180;
      const notes = field(body, "活动说明", node("textarea"));
      notes.rows = 2;
      notes.maxLength = 600;
      notes.value = p.notes || "";
      const gapText = node("p");
      cost.min = 0;
      lng.step = lat.step = "any";
      lng.min = -180;
      lng.max = 180;
      lat.min = -90;
      lat.max = 90;
      const point = () => lng.value && lat.value && lng.validity.valid && lat.validity.valid
        ? { lng: Number(lng.value), lat: Number(lat.value) } : { lng: 0, lat: 0 };
      item.read = () => ({
        ...p,
        name: name.value.trim(),
        start: start.value,
        end: end.value,
        ...point(),
        cost: Number(cost.value),
        address: address.value.trim(),
        notes: notes.value.trim(),
      });
      function updateSummary() {
        lng.required = !!lat.value;
        lat.required = !!lng.value;
        locate.hidden = !hasRoutePoint(point());
        const stop = item.read();
        summary.firstChild.textContent = stopTimeLabel(stop);
        summary.lastChild.textContent = stop.name || "新活动";
      }
      item.updateGap = () => {
        const gap = stopGap(item.previousElementSibling?.read(), item.read());
        gapText.textContent = gap ? "与上一站间隔 " + gap + " 分钟" : "";
      };
      item.oninput = () => {
        updateSummary();
        item.updateGap();
        item.nextElementSibling?.updateGap();
      };
      item.onchange = redraw;
      item.addEventListener("invalid", () => { item.open = true; }, true);
      updateSummary();
      if (p.closed || p.open && p.close) body.append(node("p", p.closed ? "当天闭馆" : "开放 " + p.open + "–" + p.close));
      body.append(fields, gapText, meta);
      stops.append(item);
      item.updateGap();
      item.open = !p.name;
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
    row.readRoute = () => ({ date: date.value, stops: [...stops.children].map((item) => ({ ...item.read(), key: item.routeKey })) });
    date.addEventListener("change", () => {
      if (routeDate !== "all") routeDate = date.value || undefined;
      redraw();
    });
    row.addEventListener("invalid", () => {
      if (showPreview) setPreview(false);
      setScheduleOpen(true);
      if (row.hidden) {
        routeDate = date.value || "all";
        redraw();
      }
    }, true);
    if (!d.date) date.focus();
  }
  if (draft) v.days.forEach((day, index) => addDay(day, draft.savedDates[index]));
  else [...(v.days || [])].sort((a, b) => a.date.localeCompare(b.date)).forEach((day) => addDay(day, day.date));
  const targetedEdit = focusRequest?.id === v.id;
  if (targetedEdit) {
    const { section, date } = focusRequest;
    focusRequest = undefined;
    let target = preferences;
    if (section === "lodging") {
      target = lodging.openLodging(date);
    } else if (section === "costs") {
      target = lodging.costs;
    } else if (section === "day" && date) {
      routeDate = date;
      setScheduleOpen(true);
      target = [...days.children].find((row) => row.readDay().date === date) || schedule;
    }
    if (target.tagName === "DETAILS") target.open = true;
    requestAnimationFrame(() => {
      if (!target.isConnected) return;
      target.scrollIntoView({ block: "start" });
      target.querySelector("summary, input")?.focus({ preventScroll: true });
    });
  }
  setPreview(false);
  refreshProposal = syncPreview;
  syncPreview(!targetedEdit && !draft);
  createCityRouteMap(mapInner, city, (key) => focusStop(key, true), pickPoint).then((instance) => {
    if (seq !== generation) instance?.remove();
    else if (instance) {
      map = instance;
      map.update(scene);
      map.select(activeStop);
    }
  }).catch(() => {
    if (seq === generation) mapInner.replaceChildren(node("p", "城市地图暂不可用。", "warning"));
  });
  const collect = () => ({
    ...v,
    arrive: arrive.value,
    leave: leave.value,
    ...lodging.read(),
    interests: interests.value.trim(),
    pace: pace.value,
    earliest_out: earliest.value,
    late_start: late.checked,
    explicit_fields: [...explicit],
    days: [...days.children].map((row) => row.readDay()),
  });
  const baseline = draft?.baseline || collect();
  const hasDraft = (visit = collect()) => JSON.stringify(visit) !== JSON.stringify(baseline);
  rememberDraft = () => {
    const visit = collect();
    if (!hasDraft(visit)) drafts.delete(scope);
    else drafts.set(scope, { base: JSON.stringify(savedVisit), baseline, visit,
      savedDates: [...days.children].map((row) => row.savedDate) });
  };
  const submit = node("button", "保存安排");
  controls.append(
    action("添加一天", () => { setScheduleOpen(true); routeDate = "all"; addDay(); redraw(); }),
    submit,
  );
  const plan = action(
      "开始进行 AI 规划",
      async () => {
        if (saving || !form.reportValidity()) return;
        const initial = collect();
        const inputAtStart = JSON.stringify(initial);
        const question = request.value.trim(), respectForm = respect.checked;
        const unchanged = () => JSON.stringify(collect()) === inputAtStart && request.value.trim() === question && respect.checked === respectForm;
        plan.disabled = true;
        response.textContent = "正在核对时间和路线…";
        const result = await assist(
          "city",
          question,
          v.id,
          { visit: initial, respect_form: respectForm },
          () => seq === generation && unchanged(),
        ).finally(() => {
          response.textContent = "";
          plan.disabled = false;
        });
        if (seq !== generation) return;
        if (!result) {
          if (!unchanged()) response.textContent = "表单已修改，请重新开始规划。";
          return;
        }
        syncPreview();
        const review = result.review;
        lodging.applyReview(review);
        markdown(response, result.message || "");
        if (result.city_applied) {
          const applied = appliedConditions(result.city_applied, initial, result.city_locked);
          if (applied.length) response.prepend(node("p", "本次条件 · " + applied.join(" · ")));
        }
        const timings = [
          review?.latest_checkout
            ? "最晚开始退房 " +
              review.latest_checkout.replace("T", " ") +
              (review.estimated ? "（估算）" : "")
            : "",
          review?.known_cost ? "已知费用 ¥" + review.known_cost : "",
        ].filter(Boolean);
        if (timings.length) response.append(node("p", timings.join(" · "), "muted"));
        if (review?.issues?.length) response.append(node("p", review.issues.map(issueText).join("\n"), "warning review-checks"));
        if (review?.warnings?.length) {
          const details = node("details", null, "city-attention");
          const notes = node("ul");
          for (const warning of review.warnings) notes.append(node("li", warning));
          details.append(node("summary", "请注意"), notes);
          response.append(details);
        }
        (showPreview ? itineraryTitle : response).scrollIntoView({ block: "nearest" });
      },
      true,
    );
  aiControls.append(plan);
  pane.append(review);
  async function saveCity(next, beforeRender) {
    if (saving) return;
    saving = true;
    submit.disabled = true;
    const target = { id: work.id, record: work.record };
    const citySave = { visit_id: v.id };
    try {
      try {
        await saveWorkspace(next, target, citySave, beforeRender);
      } catch (err) {
        if (err.status !== 422 || !err.data?.issues?.length) throw err;
        if (seq !== generation || target.record !== work.record) return;
        const confirm = await ask(err.data.issues.map(issueText).join("\n"), undefined, {
          title: "安排有冲突",
          confirm: "仍然保存草稿",
          cancel: "返回调整",
          confirmStyle: "",
          cancelFirst: true,
        });
        if (confirm && seq === generation && target.record === work.record) {
          await saveWorkspace(next, target, { ...citySave, allow_conflicts: true }, beforeRender);
        }
      }
    } finally {
      saving = false;
      submit.disabled = false;
    }
  }
  form.onsubmit = readable(async (event) => {
    event.preventDefault();
    const next = structuredClone(content());
    next.visits = next.visits.map((stop) => (stop.id === v.id ? collect() : stop));
    await saveCity(next, () => {
      rememberDraft?.();
      rememberDraft = undefined;
      drafts.delete(scope);
    });
  });
}
document.addEventListener("trip:workspace", () => {
  if (!state.user) {
    rememberDraft = undefined;
    drafts.clear();
  }
  if (drawn === work.version) return;
  if (state.page === "plans") draw();
  else {
    rememberDraft?.();
    rememberDraft = undefined;
    if (byId("city-work").contains(byId("review"))) document.querySelector("main").append(byId("review"));
    generation++;
    map?.remove();
    map = undefined;
    refreshProposal = undefined;
    byId("city-work").replaceChildren();
    byId("city-choice").replaceChildren();
  }
});
