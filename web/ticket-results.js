// Each result object belongs to one segment and one authenticated search.
const cachedPages = new WeakMap();

function categoryOf(legs) {
  if (!Array.isArray(legs) || !legs.length || legs.some((l) => !["rail", "flight"].includes(l.mode)))
    return null;
  const mode = legs[0].mode;
  if (legs.length === 1) return mode;
  return legs.every((l) => l.mode === mode) ? mode + "_transfer" : "air_rail";
}

export async function loadOfferPage(result, category, page, api, signal) {
  let cache = cachedPages.get(result);
  if (!cache) {
    cache = new Map();
    cachedPages.set(result, cache);
  }
  const key = category + ":" + page;
  if (cache.has(key)) return cache.get(key);
  const data = await api("/agent/journeys/search/page", {
    method: "POST",
    body: { snapshot: result.snapshot, category, page },
    signal,
  });
  signal.throwIfAborted();
  if (
    data.category !== category ||
    data.page !== page ||
    data.total !== result.counts[category] ||
    !Array.isArray(data.options) ||
    data.options.length !== Math.min(10, data.total - (page - 1) * 10) ||
    data.options.some((offer) => categoryOf(offer.legs) !== category)
  ) {
    throw new Error("方案与所选分类或页码不符");
  }
  cache.set(key, data.options);
  return data.options;
}

export function money(fen) {
  return Number.isSafeInteger(fen) && fen >= 0 ? "¥" + (fen / 100).toLocaleString("zh-CN") : "票价待核实";
}

// Only itemize verified amounts. Never derive missing fares from the ranking cost.
export function fareBreakdown(offer) {
  if (offer.legs.length < 2) return "";
  const amounts = [];
  for (const [index, leg] of offer.legs.entries()) {
    amounts.push(leg.fare_fen);
    const connection = offer.connections?.[index];
    if (connection?.fare_fen) amounts.push(connection.fare_fen);
  }
  if (!amounts.every((n) => Number.isSafeInteger(n) && n > 0)) return "";
  if (amounts.reduce((sum, n) => sum + n, 0) !== offer.fare_fen) return "";
  return amounts.map(money).join(" + ");
}

export function flightCharges(leg) {
  if (leg.mode !== "flight") return null;
  const { base_fare_fen: base, tax_fen: tax, fuel_fee_fen: fuel } = leg;
  if (
    ![base, tax, fuel].every((n) => Number.isSafeInteger(n) && n >= 0) ||
    base + tax + fuel !== leg.fare_fen
  )
    return null;
  return [
    ["票面价", base],
    ["基建及税费", tax],
    ["燃油费", fuel],
  ];
}
