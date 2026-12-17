import assert from "node:assert/strict";
import test from "node:test";
import {
  explicitFields,
  routeValues,
  changedFields,
  describeConditions,
  describeWindows,
  stayLabel,
  routeBounds,
  routeSegments,
} from "../route-conditions.js";

test("route constraints inherit the trip and survive a missing or weaker return time", () => {
  const trip = {
    origin: "beijing", depart_at: "2027-01-10T09:00", return: true, return_by: "depart",
    visits: [{ id: "a", city: "shanghai", arrive: "2027-01-10T14:00", leave: "2027-01-12T18:00" }],
  };
  const [outbound, back] = routeSegments(trip);
  assert.deepEqual(routeBounds(outbound, { earliest: "2027-01-10T08:00", latest: "2027-01-10T15:00" }),
    { earliest: "2027-01-10T09:00", latest: "2027-01-10T14:00" });
  assert.equal(back.earliest, "2027-01-12T18:00");
  assert.equal(routeSegments({ ...trip, return_at: "2027-01-12T19:00" }).at(-1).earliest, "2027-01-12T19:00");
  const last = routeSegments({ ...trip, return_by: "arrive", return_at: "2027-01-13T08:00" }).at(-1);
  assert.deepEqual(routeBounds(last, {}), { earliest: "2027-01-12T18:00", latest: "2027-01-13T08:00" });
});

test("unchecked choices remain explicit while untouched defaults remain editable", () => {
  assert.deepEqual([...explicitFields({ transfer: false, order: "value", max_transfers: 1 }, 40)], []);
  const stored = { date: "2026-12-16", transfer: false, explicit_fields: ["transfer", "luggage", "order"] };
  assert.deepEqual([...explicitFields(stored, 40)], ["transfer", "luggage", "order"]);
  assert.ok(explicitFields({ transfer: true, via: "xuzhou", budget_fen: 50000 }, 40).has("via"));
});

test("applying a search maps mode, date, boundaries and preferences without editing source", () => {
  const applied = {
    mode: "transfer",
    dates: ["2026-12-17"],
    preferred_via: "xuzhou",
    hour_value: 40,
    order: "price",
    max_transfers: 2,
    budget_fen: 80000,
    preferred_seats: ["硬卧"],
    earliest: "2026-12-17T07:00",
    latest: "2026-12-18T14:00",
    boundaries: ["nanjing", "hefei"],
  };
  const prefs = routeValues(applied, "2026-12-17T06:00", "2026-12-18T14:00");
  assert.equal(prefs.earliest, "2026-12-17T07:00");
  assert.equal(prefs.latest, "");
  assert.equal(prefs.via, "");
  assert.equal(prefs.date, "2026-12-17");
  assert.deepEqual(changedFields(prefs, prefs), []);
  const prior = { ...prefs, transfer: false, preferred_via: "", boundaries: [], preferred_seats: [] };
  assert.deepEqual(changedFields(prior, prefs).sort(), ["area", "seats", "transfer", "via"]);
  assert.equal(prior.transfer, false);
  assert.match(
    describeConditions(prefs, (id) => (id === "xuzhou" ? "徐州" : id)),
    /优先经 徐州.*上限 ¥800.*优先硬卧/,
  );
});

test("clearing prior constraints and switching to direct round trips zero and false", () => {
  const direct = routeValues({ mode: "direct", dates: ["2026-12-18"] });
  for (const k of ["luggage", "transfer", "prefer_direct", "prefer_air_rail", "avoid_early"])
    assert.equal(direct[k], false);
  assert.equal(direct.max_transfers, 0);
  assert.equal(direct.budget_fen, 0);
  assert.deepEqual(direct.seats, []);
  assert.deepEqual(direct.boundaries, []);
  assert.deepEqual(direct.area, []);
  assert.equal(direct.hour_value, 0);
});

test("overnight search keeps the stay and ordered clock bounds when applied", () => {
  const first = {
    depart_from: "18:00",
    depart_to: "23:59",
    arrive_from: "06:00",
    arrive_to: "09:59",
    overnight: true,
    seats: ["卧铺"],
  };
  const a = routeValues({
    mode: "transfer",
    via: "beijing",
    dates: ["2026-12-26"],
    transport: "rail",
    extended_stay: true,
    seats: ["卧铺"],
    min_wait: 240,
    max_wait: 720,
    leg_windows: [first, { ...first, depart_from: "16:00" }],
  });
  assert.equal(a.max_transfers, 1);
  assert.equal(a.extended_stay, true);
  assert.equal(stayLabel(240, 720), "4–12 小时");
  assert.match(
    describeConditions(a, () => "北京"),
    /北京停留 4–12 小时/,
  );
  assert.match(describeWindows(a)[1], /16:00–23:59，次日到 06:00–09:59/);
  assert.deepEqual(changedFields(a, routeValues({ ...a, mode: "transfer", dates: [a.date] })), []);
  assert.ok(explicitFields(a, 40).has("leg_windows"));
  assert.equal(
    routeValues({ mode: "transfer", dates: [a.date], leg_windows: [], max_transfers: 2 }).max_transfers,
    2,
  );
});
