import assert from "node:assert/strict";
import test from "node:test";
import { cityRouteScene, stopGap, stopNotesLabel } from "../city-route-data.js";

const jan7 = "2027-01-07", jan8 = "2027-01-08";
const stop = (key, lng = 121.6, lat = 38.9) => ({ key, name: key, lng, lat });

test("route order stays within each day and breaks at an unlocated stop", () => {
  const days = [
    { date: jan7, stops: [stop("A", 121.61), stop("B", 121.62), stop("unknown", 0, 0), stop("C", 121.63)] },
    { date: jan8, stops: [stop("D", 121.64), stop("E", 121.65)] },
  ];
  const all = cityRouteScene(days, [], "all");
  assert.equal(all.unknown, 1);
  assert.deepEqual(all.lines.map((line) => line.coordinates.map(([lng]) => lng)), [[121.61, 121.62], [121.64, 121.65]]);
  assert.deepEqual(all.points.map(({ key, number }) => [key, number]), [["A", 1], ["B", 2], ["C", 4], ["D", 1], ["E", 2]]);
  assert.notEqual(all.lines[0].color, all.lines[1].color);
  assert.equal(cityRouteScene(days, [], jan8).lines[0].color, all.lines[1].color);
});

test("hotel pins include both sides of a move without adding activity legs", () => {
  const first = { from: "2027-01-06", to: jan7, hotel: "First", lodging_mode: "place", hotel_point: { lng: 121.61, lat: 38.9 } };
  const second = { from: jan7, to: jan8, hotel: "Second", lodging_mode: "manual", hotel_point: { lng: 121.67, lat: 38.9 } };
  const missing = { from: jan7, to: jan8, hotel: "Unknown", lodging_mode: "area", hotel_point: { lng: 121.69, lat: 39 } };
  const days = [{ date: jan7, stops: [stop("A")] }];
  const moving = cityRouteScene(days, [first, second, missing], jan7);
  assert.deepEqual(moving.points.map(({ name, kind }) => [name, kind]), [["A", "activity"], ["First", "lodging"], ["Second", "lodging"]]);
  assert.deepEqual(moving.lines, []);
  assert.equal(moving.missingLodging, true);
  assert.deepEqual(cityRouteScene(days, [first, second], jan8).points.map(({ name }) => name), ["Second"]);
});

test("schedule gaps only describe the time reserved between two known stops", () => {
  assert.equal(stopGap({ end: "13:00" }, { start: "14:00" }), 60);
  assert.equal(stopGap({ end: "14:00" }, { start: "13:00" }), 0);
  assert.equal(stopGap(undefined, { start: "13:00" }), 0);
});

test("old bare ticket reminders display an action while normal notes keep their wording", () => {
  const name = "黄鹤楼";
  assert.equal(stopNotesLabel({ name, notes: "黄鹤楼门票/预约规则与开放时间" }),
    "请出发前自行核对黄鹤楼的门票、预约规则与开放时间。");
  assert.equal(stopNotesLabel({ name, notes: "预约规则已核对。" }), "预约规则已核对。");
});
