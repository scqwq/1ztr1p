import assert from "node:assert/strict";
import test from "node:test";
import { explicitFields, routeValues, changedFields, describeConditions } from "../route-conditions.js";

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
