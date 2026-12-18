import { ask, node } from "./state.js";
import { action, field, input } from "./workspace.js";
import { lodgingFields } from "./lodging.js";
import { visitLodgings } from "./visit-lodging.js";

const clock = new Intl.DateTimeFormat("zh-CN", {
  timeZone: "Asia/Shanghai", month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit", hourCycle: "h23",
});
const stamp = (value) => value ? clock.format(new Date(value)) : "";
const dayStamp = (value) => new Date(new Date(value).getTime() + 8 * 3600000).toISOString().slice(0, 10);
const timeOn = (value, day) => dayStamp(value) === day ? stamp(value).slice(-5) : stamp(value);

function numberField(container, label, value, placeholder, max) {
  const control = field(container, label, input("number", value || ""));
  control.min = 0;
  control.max = max;
  control.placeholder = placeholder;
  return control;
}

export function cityStayEditor(visit, inbound, outbound, fallbackDate, onChange, choosePoint) {
  const timeline = node("details", null, "stay-timeline");
  const path = node("ol", null, "timeline");
  timeline.append(node("summary", "住宿与接驳"), path);
  timeline.open = true;
  function stage(title, detail, tag = "li") {
    const item = node(tag, null, "timeline-step");
    item.append(node("strong", title));
    if (detail) item.append(node("p", detail));
    return item;
  }
  const arrival = stage("抵达", inbound && stamp(inbound.arrives) + " · " + inbound.to.name);
  const arrivalMinutes = numberField(arrival, "到站后的接驳（分钟）", visit.arrival_minutes, "待核实", 1440);
  path.append(arrival);

  const locationStage = stage("住宿");
  const lodgingList = node("div", null, "stay-list");
  locationStage.append(lodgingList);
  const addStay = action("添加住宿", () => {
    const last = stays.at(-1)?.read();
    addLodging({ from: last?.to || "" }, true);
    changed("lodgings");
  });
  locationStage.append(addStay);
  path.append(locationStage);

  const departure = stage("离站", outbound && stamp(outbound.departs).slice(0, 5) + " · " + outbound.from.name);
  const boardingDefault = outbound?.mode === "flight" ? 120 : 45;
  const accessMinutes = numberField(departure, "离站接驳（分钟）", visit.access_minutes, "待核实", 1440);
  const boardingMinutes = numberField(departure, "候车或安检（分钟）", visit.boarding_minutes,
    outbound ? String(boardingDefault) : "火车 45，飞机 120", 1440);
  const leaveHint = node("p", null, "timeline-time");
  departure.append(leaveHint);
  path.append(departure);
  const baggage = node("details", null, "baggage-editor");
  const baggageList = node("div");
  baggage.append(node("summary", "行李与寄存"), baggageList);
  const costs = node("details");
  const costFields = node("div", null, "fields");
  costs.append(node("summary", "预算与费用"), costFields);
  const budget = numberField(costFields, "本城预算（元）", visit.budget, "不限", 10000000);
  const local = numberField(costFields, "市内交通费（元）", visit.local_cost, "待核实", 10000000);
  const costsSummary = node("p", null, "timeline-time");
  costs.append(costsSummary);

  const stays = [];
  const baggageRows = [];
  let estimates = new Map();
  let review;
  const legacy = visitLodgings(visit);
  function changed(key) {
    estimates = new Map();
    review = undefined;
    refresh();
    onChange(key);
  }
  function addLodging(initial, open = false) {
    const id = initial.id || crypto.randomUUID();
    const fold = node("details", null, "stay-editor");
    const label = node("summary");
    const dates = node("div", null, "fields");
    const from = field(dates, "入住日期", input("date", initial.from));
    const to = field(dates, "退房日期", input("date", initial.to));
    const location = lodgingFields({ ...initial, city: visit.city }, () => changed("lodgings"),
      (status) => choosePoint(status, (point) => { if (fold.isConnected && location.picking()) location.pick(point); }), "地点");
    const policy = node("div", null, "fields");
    const checkIn = field(policy, "可入住时间", input("time", initial.check_in));
    const checkOut = field(policy, "退房截止", input("time", initial.check_out));
    const cost = numberField(policy, "本段住宿费（元）", initial.cost, "待核实", 10000000);
    const move = node("p", null, "timeline-time");
    const transfer = numberField(fold, "换宿接驳（分钟）", initial.transfer_minutes, "待核实", 1440);
    const row = {
      id, fold, label, from, to, move, transfer,
      read: () => ({ ...location.read(), id, from: from.value, to: to.value, check_in: checkIn.value,
        check_out: checkOut.value, cost: Number(cost.value), transfer_minutes: transfer.parentElement.hidden ? 0 : Number(transfer.value) }),
    };
    const remove = action("移除这段住宿", async () => {
      if (!(await ask("移除这段住宿？"))) return;
      stays.splice(stays.indexOf(row), 1);
      for (const bag of baggageRows) {
        if (bag.hotel.value === id) bag.hotel.value = "";
      }
      fold.remove();
      changed("lodgings");
    });
    remove.className = "text danger";
    fold.open = open;
    fold.append(label, move, transfer.parentElement, dates, location.element, policy, remove);
    fold.addEventListener("invalid", () => { timeline.open = fold.open = true; }, true);
    for (const el of [from, to, checkIn, checkOut, cost, transfer]) el.addEventListener("input", () => changed("lodgings"));
    lodgingList.append(fold);
    stays.push(row);
    refresh();
    if (open && initial.id == null) from.focus();
  }
  function addBaggage(initial = {}, focus = false) {
    const row = node("div", null, "baggage-day");
    const head = node("div", null, "fields");
    const date = field(head, "日期", input("date", initial.date || fallbackDate()));
    date.required = true;
    const mode = node("select");
    for (const [key, label] of [["undecided", "待决定"], ["carry", "随身携带"], ["store", "寄存后取回"]])
      mode.add(new Option(label, key));
    mode.value = initial.mode || "undecided";
    field(head, "行李安排", mode);
    const details = node("div");
    const hotel = field(details, "寄存地点", node("select"));
    const location = field(details, "地点或地址", input("text", initial.address || initial.location));
    location.maxLength = 180;
    const times = node("div", null, "fields");
    const dropAt = field(times, "寄存时间", input("time", initial.drop_at));
    const pickupAt = field(times, "取回时间", input("time", initial.pickup_at));
    const drop = numberField(times, "寄存用时（分钟）", initial.drop_minutes, "待定", 1440);
    const pickup = numberField(times, "取回用时（分钟）", initial.pickup_minutes, "待定", 1440);
    details.append(times);
    const draft = {
      hotel, date, mode, sync: (lodgings) => {
        const value = hotel.value;
        hotel.replaceChildren(new Option("其他地点或待定", ""), ...lodgings.map((s) => new Option(s.hotel || "未确定住宿", s.id)));
        if (lodgings.some((s) => s.id === value)) hotel.value = value;
        details.hidden = mode.value !== "store";
        location.parentElement.hidden = !!hotel.value;
      },
      read: () => ({ date: date.value, mode: mode.value, ...(mode.value === "store" ? {
        lodging_id: hotel.value, location: hotel.value ? "" : location.value.trim(),
        address: hotel.value ? "" : location.value.trim(),
        point: !hotel.value && location.value.trim() === (initial.address || initial.location || "") ? initial.point : undefined,
        drop_at: dropAt.value, pickup_at: pickupAt.value, drop_minutes: Number(drop.value), pickup_minutes: Number(pickup.value),
      } : {}) }),
    };
    const remove = action("移除这天的行李安排", () => {
      baggageRows.splice(baggageRows.indexOf(draft), 1);
      row.remove();
      changed("baggage");
    });
    remove.className = "text";
    row.append(head, details, remove);
    row.addEventListener("input", () => changed("baggage"));
    row.addEventListener("invalid", () => { baggage.open = true; }, true);
    baggageList.append(row);
    baggageRows.push(draft);
    draft.sync(stays.map((s) => s.read()));
    hotel.value = initial.lodging_id || "";
    draft.sync(stays.map((s) => s.read()));
    if (focus) date.focus();
  }
  const arrivalBaggage = node("p", null, "timeline-time");
  const departureBaggage = node("p", null, "timeline-time");
  arrival.append(arrivalBaggage);
  departure.insertBefore(departureBaggage, accessMinutes.parentElement);
  baggage.append(action("添加一天的行李安排", () => { addBaggage({}, true); changed("baggage"); }));
  for (const item of legacy) addLodging(item, legacy.length === 1);
  if (!legacy.length && visit.lodgings == null) addLodging({}, false);
  for (const item of visit.baggage || []) addBaggage(item);

  function refresh() {
    const lodgings = stays.map((s) => s.read());
    stays.forEach((row, i) => {
      const stay = lodgings[i];
      const title = stay.hotel || "未确定地点";
      row.label.textContent = [title, [stay.from, stay.to].filter(Boolean).join(" 至 ")].filter(Boolean).join(" · ");
      const prior = lodgings[i - 1];
      const connected = !!prior?.to && prior.to === stay.from;
      row.transfer.parentElement.hidden = !connected;
      const info = estimates.get(row.id);
      row.transfer.placeholder = info?.estimated ? "约 " + info.minutes : "待核实";
      row.move.textContent = connected && prior.hotel && stay.hotel ? prior.hotel + " → " + stay.hotel : "";
      row.from.required = row.to.required = stays.length > 1;
    });
    for (const row of baggageRows) row.sync(lodgings);
    const total = lodgings.reduce((amount, stay) => amount + stay.cost, 0);
    costsSummary.textContent = total ? "已知住宿费 ¥" + total : "";
    if (outbound) {
      const by = new Date(Date.parse(outbound.departs) - (Number(boardingMinutes.value) || boardingDefault) * 60000);
      const access = Number(accessMinutes.value) || review?.access_minutes;
      const day = dayStamp(outbound.departs);
      leaveHint.textContent = [access && timeOn(new Date(by.getTime() - access * 60000), day) + " 最晚开始接驳",
        timeOn(by, day) + " 最晚到站", timeOn(outbound.departs, day) + " 出发"].filter(Boolean).join(" → ");
    }
    const baggageText = (time, leaving) => {
      if (!time) return "";
      const day = dayStamp(time);
      const plan = baggageRows.map((r) => r.read()).find((b) => b.date === day);
      if (plan?.mode === "carry") return "行李随身携带";
      if (plan?.mode !== "store") return "";
      const place = lodgings.find((s) => s.id === plan.lodging_id)?.hotel || plan.location;
      const at = leaving ? plan.pickup_at : plan.drop_at;
      const earliest = leaving && review?.pickup_by ? "最晚 " + review.pickup_by.slice(11) + " 开始取回" : "";
      return [place ? "寄存于" + place : "寄存地点待定", at && (leaving ? "取回 " : "寄存 ") + at,
        !at && earliest].filter(Boolean).join(" · ");
    };
    arrivalBaggage.textContent = baggageText(inbound?.arrives, false);
    departureBaggage.textContent = baggageText(outbound?.departs, true);
  }
  refresh();
  for (const [key, el] of Object.entries({ budget, local_cost: local, arrival_minutes: arrivalMinutes, access_minutes: accessMinutes, boarding_minutes: boardingMinutes })) {
    el.addEventListener("input", () => changed(key));
  }
  return {
    timeline, baggage, costs, budget, local, arrivalMinutes, accessMinutes, boardingMinutes,
    applyReview(next) {
      review = next;
      estimates = new Map((next?.lodging_transfers || []).map((entry) => [entry.to_id, entry]));
      refresh();
    },
    openLodging(id) {
      timeline.open = true;
      const row = stays.find((s) => s.id === id) || stays[0];
      if (!row) return timeline;
      row.fold.open = true;
      return row.fold;
    },
    read() {
      const lodgings = stays.map((row) => row.read()).filter((s) => s.hotel || s.from || s.to || s.check_in || s.check_out || s.cost);
      lodgings.sort((a, b) => a.from.localeCompare(b.from));
      return { lodgings, baggage: baggageRows.map((row) => row.read()),
        arrival_minutes: Number(arrivalMinutes.value), access_minutes: Number(accessMinutes.value),
        boarding_minutes: Number(boardingMinutes.value), budget: Number(budget.value), local_cost: Number(local.value) };
    },
  };
}
