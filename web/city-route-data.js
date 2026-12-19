const routeColors = ["#326b96", "#a45123", "#34765b", "#83568e", "#a23b50", "#756313", "#187b85", "#6457a0"];

export function hasRoutePoint(point) {
  return point && Number.isFinite(point.lng) && Number.isFinite(point.lat) &&
    Math.abs(point.lng) <= 180 && Math.abs(point.lat) <= 90 && (point.lng !== 0 || point.lat !== 0);
}

export function routeDateLabel(date) {
  if (!date) return "日期待定";
  const [, month, day] = date.split("-").map(Number);
  return month + "月" + day + "日";
}

export function stopTimeLabel(stop) {
  if (stop.start && stop.end) return stop.start + "–" + stop.end;
  if (stop.start) return stop.start + " 起";
  if (stop.end) return stop.end + " 前";
  return "时间待定";
}

export function stopGap(previous, next) {
  const clock = (value) => {
    if (!/^\d\d:\d\d$/.test(value || "")) return NaN;
    const [h, m] = value.split(":").map(Number);
    return h * 60 + m;
  };
  return Math.max(0, clock(next.start) - clock(previous?.end)) || 0;
}

export function stopNotesLabel(stop) {
  const notes = stop.notes?.trim() || "";
  const label = notes.startsWith(stop.name) ? notes.slice(stop.name.length).trim() : notes;
  if (/^(?:的)?\s*门票\s*[/／、]\s*预约(?:的)?规则\s*[与及和、]\s*开放时间(?:待核实)?[。.]?$/.test(label)) {
    return "请出发前自行核对" + stop.name + "的门票、预约规则与开放时间。";
  }
  return notes;
}

export function cityRouteScene(days, lodgings, date) {
  const dates = [...new Set(days.map((day) => day.date).filter(Boolean))].sort();
  const colors = new Map(dates.map((day, index) => [day, routeColors[index] ||
    `hsl(${(index * 137.508) % 360}, 52%, 37%)`]));
  const points = [], lines = [], shownDays = new Set();
  let unknown = 0;
  for (const day of days) {
    if (date !== "all" && day.date !== date) continue;
    const color = colors.get(day.date) || routeColors[0];
    let previous;
    for (const [index, stop] of (day.stops || []).entries()) {
      if (!hasRoutePoint(stop)) {
        unknown++;
        previous = undefined;
        continue;
      }
      const { key, name, lng, lat, start, end } = stop;
      points.push({ key, name, lng, lat, start, end, color, date: day.date, number: index + 1, kind: "activity" });
      if (day.date) shownDays.add(day.date);
      if (previous && (previous.lng !== stop.lng || previous.lat !== stop.lat)) {
        lines.push({ color, coordinates: [[previous.lng, previous.lat], [stop.lng, stop.lat]] });
      }
      previous = stop;
    }
  }
  const hotels = new Set();
  let missingLodging = false;
  for (const stay of lodgings) {
    if (date !== "all" && ((stay.from && date < stay.from) || (stay.to && date > stay.to))) continue;
    if (!["place", "manual"].includes(stay.lodging_mode) || !hasRoutePoint(stay.hotel_point)) {
      if (stay.hotel || stay.hotel_address) missingLodging = true;
      continue;
    }
    const { lng, lat } = stay.hotel_point;
    const name = stay.hotel || stay.hotel_address || "住宿";
    const identity = JSON.stringify([lng, lat, name]);
    if (hotels.has(identity)) continue;
    hotels.add(identity);
    points.push({ key: "lodging:" + identity, name, lng, lat, kind: "lodging" });
  }
  return { points, lines, unknown, missingLodging, legend: dates.filter((day) => shownDays.has(day)).map((day) => [day, colors.get(day)]) };
}
