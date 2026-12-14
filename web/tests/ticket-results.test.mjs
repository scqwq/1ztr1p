import assert from "node:assert/strict";
import test from "node:test";
import { fareBreakdown, flightCharges, loadOfferPage, money } from "../ticket-results.js";

const offer = (...modes) => ({ legs: modes.map((mode) => ({ mode })) });
const groups = {
  rail: offer("rail"),
  flight: offer("flight"),
  rail_transfer: offer("rail", "rail", "rail"),
  flight_transfer: offer("flight", "flight"),
  air_rail: offer("rail", "flight", "rail"),
};
const search = () => ({
  snapshot: "test",
  counts: Object.fromEntries(Object.keys(groups).map((key) => [key, 1])),
});

test("category pages are isolated by search and reused on return", async () => {
  const result = search();
  const signal = new AbortController().signal;
  let calls = 0;
  const api = async (path, { body }) => {
    assert.equal(path, "/agent/journeys/search/page");
    calls++;
    return { ...body, total: 1, options: [groups[body.category]] };
  };
  for (const [key, expected] of Object.entries(groups)) {
    assert.deepEqual(await loadOfferPage(result, key, 1, api, signal), [expected]);
  }
  await loadOfferPage(result, "rail", 1, api, signal);
  await loadOfferPage(search(), "rail", 1, api, signal);
  assert.equal(calls, 6);
});

test("failed, stale and mismatched pages never enter the cache", async () => {
  const result = search();
  const request = new AbortController();
  const page = { category: "rail", page: 1, total: 1, options: [groups.rail] };
  const load = (api) => loadOfferPage(result, "rail", 1, api, request.signal);
  await assert.rejects(
    load(async () => {
      throw new Error("429");
    }),
    /429/,
  );
  for (const wrong of [{ page: 2 }, { category: "flight" }, { options: [groups.flight] }, { options: [] }]) {
    await assert.rejects(load(async () => ({ ...page, ...wrong })));
  }
  await assert.rejects(
    load(async () => {
      request.abort();
      return page;
    }),
    { name: "AbortError" },
  );
  let retried = false;
  await loadOfferPage(
    result,
    "rail",
    1,
    async () => {
      retried = true;
      return page;
    },
    new AbortController().signal,
  );
  assert.ok(retried);
});

test("a quoted zero is distinct from an unknown or inconsistent flight charge", () => {
  const flight = { mode: "flight", fare_fen: 45000, base_fare_fen: 40000, tax_fen: 5000, fuel_fee_fen: 0 };
  assert.deepEqual(
    flightCharges(flight).map(([, amount]) => amount),
    [40000, 5000, 0],
  );
  assert.equal(flightCharges({ ...flight, mode: "rail" }), null);
  assert.equal(flightCharges({ mode: "flight", fare_fen: 45000 }), null);
  assert.equal(flightCharges({ ...flight, tax_fen: 5001 }), null);
});

test("mixed fares use the tax-inclusive flight and the quoted train seat, without ranking cost", () => {
  const mixed = {
    legs: [
      { mode: "flight", fare_fen: 46000, base_fare_fen: 26000, tax_fen: 5000, fuel_fee_fen: 15000 },
      { mode: "rail", fare_fen: 8100 },
    ],
    connections: [{ travel_minutes: 139, fare_fen: 0 }],
    fare_fen: 54100,
    cost_fen: 107300,
  };
  assert.equal(money(mixed.fare_fen), "¥541");
  assert.equal(fareBreakdown(mixed), "¥460 + ¥81");
  assert.equal(fareBreakdown({ ...mixed, fare_fen: 107300 }), "");
  assert.equal(fareBreakdown({ ...mixed, legs: [mixed.legs[0], {}] }), "");
  assert.equal(fareBreakdown({ legs: [mixed.legs[0]], fare_fen: 46000 }), "");
});

test("three-leg prices preserve order and include quoted transfers once", () => {
  const trip = {
    legs: [{ fare_fen: 5050 }, { fare_fen: 20500 }, { fare_fen: 12000 }],
    connections: [{ fare_fen: 0 }, { fare_fen: 1800 }],
    fare_fen: 39350,
  };
  assert.equal(fareBreakdown(trip), "¥50.5 + ¥205 + ¥18 + ¥120");
  assert.equal(money(undefined), "票价待核实");
});
