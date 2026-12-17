// Preserve manual choices even when their values equal defaults (including false).
export function explicitFields(prefs, hourValue) {
  if (Array.isArray(prefs.explicit_fields)) return new Set(prefs.explicit_fields);
  const selected = new Set();
  for (const key of [
    "date",
    "transport",
    "transfer",
    "extended_stay",
    "budget_fen",
    "min_wait",
    "max_wait",
    "earliest",
    "latest",
    "luggage",
    "prefer_direct",
    "avoid_early",
    "prefer_air_rail",
  ]) {
    if (prefs[key]) selected.add(key);
  }
  if (prefs.leg_windows?.length) selected.add("leg_windows");
  if (prefs.via || prefs.preferred_via) selected.add("via");
  if (prefs.seats?.length || prefs.preferred_seats?.length) selected.add("seats");
  if (prefs.area?.length || prefs.boundaries?.length) selected.add("area");
  if (prefs.order && prefs.order !== "value") selected.add("order");
  if (prefs.max_transfers > 1) selected.add("max_transfers");
  if (hourValue != null && hourValue !== 40) selected.add("hour_value");
  return selected;
}

export function routeValues(r, earliest, latest) {
  const transfer = r.mode === "transfer";
  return {
    date: r.dates[0],
    earliest: r.earliest && r.earliest !== earliest ? r.earliest : "",
    latest: r.latest && r.latest !== latest ? r.latest : "",
    transport: r.transport || "",
    order: r.order || "value",
    hour_value: r.hour_value ?? 0,
    budget_fen: r.budget_fen || 0,
    seats: r.seats || [],
    preferred_seats: r.preferred_seats || [],
    transfer,
    extended_stay: transfer && !!r.extended_stay,
    leg_windows: normalizeWindows(r.leg_windows),
    via: r.via || "",
    preferred_via: r.preferred_via || "",
    boundaries: r.boundaries || [],
    area: r.area || [],
    max_transfers: transfer
      ? r.leg_windows?.length > 1
        ? r.leg_windows.length - 1
        : r.max_transfers || 1
      : 0,
    min_wait: r.min_wait || 0,
    max_wait: r.max_wait || 0,
    luggage: !!r.luggage,
    avoid_early: !!r.avoid_early,
    prefer_direct: !!r.prefer_direct,
    prefer_air_rail: !!r.prefer_air_rail,
  };
}

export function changedFields(before, after) {
  const keys = new Set();
  for (const [key, value] of Object.entries(after)) {
    if (JSON.stringify(before[key]) === JSON.stringify(value)) continue;
    keys.add({ preferred_via: "via", preferred_seats: "seats", boundaries: "area" }[key] || key);
  }
  return [...keys];
}

export function normalizeWindows(windows = []) {
  return windows.map((w) => ({
    depart_from: w.depart_from || "",
    depart_to: w.depart_to || "",
    arrive_from: w.arrive_from || "",
    arrive_to: w.arrive_to || "",
    overnight: !!w.overnight,
    seats: w.seats || [],
  }));
}

export function describeWindows(p) {
  const range = (label, a, b) =>
    a && b ? label + " " + a + "–" + b : a ? label + "不早于 " + a : b ? label + "不晚于 " + b : "";
  return (p.leg_windows || []).map((w, i) => {
    const parts = [
      w.depart_from && w.depart_to
        ? w.depart_from + "–" + w.depart_to
        : range("出发", w.depart_from, w.depart_to),
      range(w.overnight ? "次日到" : "抵达", w.arrive_from, w.arrive_to),
      w.overnight && !w.arrive_from && !w.arrive_to && "次日到达",
      w.seats?.filter((s) => !p.seats?.includes(s)).join("、"),
    ].filter(Boolean);
    return "第" + (i + 1) + "程 · " + (parts.join("，") || "不限时段");
  });
}

export function stayLabel(min, max) {
  const label = (n) => (n % 60 === 0 ? n / 60 + " 小时" : n + " 分钟");
  if (!min) return "最长 " + label(max || 1440);
  if (min === max) return label(min);
  if (min % 60 === 0 && (!max || max % 60 === 0)) return min / 60 + "–" + (max || 1440) / 60 + " 小时";
  return label(min) + " 至 " + label(max || 1440);
}

export function describeConditions(p, city) {
  const format = (stamp) => stamp.replace("T", " ");
  return [
    p.date,
    { rail: "火车", flight: "飞机" }[p.transport] || "火车和飞机",
    !p.extended_stay && (p.transfer ? "最多中转 " + p.max_transfers + " 次" : "仅直达"),
    p.via &&
      (p.extended_stay ? city(p.via) + "停留 " + stayLabel(p.min_wait, p.max_wait) : "经 " + city(p.via)),
    p.preferred_via && "优先经 " + city(p.preferred_via),
    p.prefer_air_rail && "优先空铁联运",
    p.boundaries.length ? "选区 " + p.boundaries.map(city).join("、") : p.area.length && "限定选区",
    p.earliest && "最早出发 " + format(p.earliest),
    p.latest && "最晚抵达 " + format(p.latest),
    !p.extended_stay && p.min_wait && "至少换乘 " + p.min_wait + " 分钟",
    !p.extended_stay && p.max_wait && "换乘不超过 " + p.max_wait + " 分钟",
    p.budget_fen && "上限 ¥" + p.budget_fen / 100,
    p.seats.join("、"),
    p.preferred_seats.length && "优先" + p.preferred_seats.join("、"),
    p.luggage && "大件行李",
    p.prefer_direct && "偏好直达",
    p.avoid_early && "避开早班",
    { price: "价格优先", time: "时间优先" }[p.order] || "综合性价比 ¥" + p.hour_value + "/小时",
  ]
    .filter(Boolean)
    .join(" · ");
}
export function routeSegments(trip) {
  const stops = trip.visits || [];
  const segments = stops.map((visit, index) => ({
    key: visit.id,
    a: index ? stops[index - 1].city : trip.origin,
    b: visit.city,
    earliest: (index ? stops[index - 1].leave : trip.depart_at) || "",
    latest: visit.arrive || "",
  }));
  if (trip.return && stops.length) {
    const last = stops.at(-1);
    segments.push({
      key: "return", a: last.city, b: trip.origin,
      ...routeBounds(
        { earliest: last.leave },
        trip.return_by === "arrive" ? { latest: trip.return_at } : { earliest: trip.return_at },
      ),
    });
  }
  return segments;
}

export function routeBounds(segment, preferences) {
  return {
    earliest: [segment.earliest || "", preferences.earliest || ""].sort().at(-1),
    latest: [segment.latest, preferences.latest].filter(Boolean).sort()[0] || "",
  };
}
