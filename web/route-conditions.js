// Preserve manual choices even when their values equal defaults (including false).
export function explicitFields(prefs, hourValue) {
  if (Array.isArray(prefs.explicit_fields)) return new Set(prefs.explicit_fields);
  const selected = new Set();
  for (const key of [
    "date",
    "transport",
    "transfer",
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
    via: r.via || "",
    preferred_via: r.preferred_via || "",
    boundaries: r.boundaries || [],
    area: r.area || [],
    max_transfers: transfer ? r.max_transfers || 1 : 0,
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

export function describeConditions(p, city) {
  const format = (stamp) => stamp.replace("T", " ");
  return [
    p.date,
    { rail: "火车", flight: "飞机" }[p.transport] || "火车和飞机",
    p.transfer ? "最多中转 " + p.max_transfers + " 次" : "仅直达",
    p.via && "经 " + city(p.via),
    p.preferred_via && "优先经 " + city(p.preferred_via),
    p.prefer_air_rail && "优先空铁联运",
    p.boundaries.length ? "选区 " + p.boundaries.map(city).join("、") : p.area.length && "限定选区",
    p.earliest && "最早出发 " + format(p.earliest),
    p.latest && "最晚抵达 " + format(p.latest),
    p.min_wait && "至少换乘 " + p.min_wait + " 分钟",
    p.max_wait && "换乘不超过 " + p.max_wait + " 分钟",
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
