import { node } from "./state.js";
import { action, field, input } from "./workspace.js";

const groups = [
  ["rail", "火车", ["二等座", "一等座", "商务座", "卧铺", "硬卧", "软卧", "硬座", "软座", "无座"]],
  ["flight", "飞机", ["经济舱", "超级经济舱", "公务舱", "头等舱"]],
  ["other", "其他", []],
];

export function seatPicker(title, initial = []) {
  const element = node("fieldset", null, "seat-options");
  const options = node("div");
  element.append(node("legend", title), options);
  const extra = node("details", null, "seat-extra");
  const row = node("div", null, "actions");
  extra.append(node("summary", "添加其他席别"), row);
  const custom = field(row, "席别名称", input("text"));
  custom.maxLength = 40;
  const known = new Map(groups.flatMap(([mode, , names]) => names.map((name) => [name, mode])));
  const selected = new Set(initial || []);
  let transport = "";
  function add() {
    const name = custom.value.trim();
    if (!name) return;
    selected.add(name);
    custom.value = "";
    extra.open = false;
    render();
    const checkbox = [...options.querySelectorAll("input")].find((el) => el.value === name);
    checkbox.focus();
    checkbox.dispatchEvent(new Event("input", { bubbles: true }));
  }
  row.append(action("添加", add));
  custom.addEventListener("keydown", (event) => {
    if (event.key !== "Enter" || event.isComposing) return;
    event.preventDefault();
    add();
  });
  // Editing the optional text box does not change the selection until Add is used.
  for (const event of ["input", "change"]) custom.addEventListener(event, (e) => e.stopPropagation());
  element.append(extra);
  function render() {
    options.replaceChildren();
    const names = new Set([...known.keys(), ...selected]);
    for (const [mode, label] of groups) {
      const values = [...names].filter((name) => (known.get(name) || "other") === mode &&
        (!transport || transport === mode || mode === "other" || selected.has(name)));
      if (!values.length) continue;
      const group = node("div", null, "seat-group");
      const checks = node("div", null, "seat-checks");
      group.append(node("strong", label), checks);
      for (const name of values) {
        const box = input("checkbox");
        box.value = name;
        box.checked = selected.has(name);
        field(checks, name, box).parentNode.className = "check";
        box.addEventListener("input", () => {
          if (box.checked) selected.add(name);
          else selected.delete(name);
        });
      }
      options.append(group);
    }
  }
  render();
  return {
    element,
    read: () => [...selected],
    set(values = []) {
      selected.clear();
      for (const name of values || []) selected.add(name);
      render();
    },
    setTransport(mode) {
      if (transport === mode) return;
      transport = mode;
      render();
    },
    discover(available) {
      let changed = false;
      for (const mode of ["rail", "flight"]) {
        for (const name of available[mode] || []) {
          if (known.has(name)) continue;
          known.set(name, mode);
          changed = true;
        }
      }
      if (changed) render();
    },
  };
}
