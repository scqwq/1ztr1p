import { node } from "./state.js";

// Render a small Markdown subset using text nodes only. Never interpret model HTML.
function inline(parent, text) {
  let start = 0;
  for (const m of text.matchAll(
    /\*\*([^*\n]+)\*\*|\x60([^\x60\n]+)\x60|\[([^\]\n]+)\]\((https?:\/\/[^\s)]+)\)/g,
  )) {
    parent.append(text.slice(start, m.index));
    const child = node(m[1] ? "strong" : m[2] ? "code" : "a", m[1] || m[2] || m[3]);
    if (m[4]) {
      child.href = m[4];
      child.rel = "noopener noreferrer";
      child.target = "_blank";
    }
    parent.append(child);
    start = m.index + m[0].length;
  }
  parent.append(text.slice(start));
}
const cells = (line) =>
  line
    .trim()
    .replace(/^\||\|$/g, "")
    .split("|")
    .map((x) => x.trim());
export function markdown(target, source) {
  const lines = source.replaceAll("\r", "").split("\n"),
    out = document.createDocumentFragment();
  let list;
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    const bullet = line.match(/^\s*([-*+]|\d+[.)])\s+(.+)/);
    if (bullet) {
      const tag = /\d/.test(bullet[1]) ? "ol" : "ul";
      if (list?.localName !== tag) {
        list = node(tag);
        out.append(list);
      }
      const li = node("li");
      inline(li, bullet[2]);
      list.append(li);
      continue;
    }
    list = null;
    if (!line.trim()) continue;
    if (line.startsWith("\x60\x60\x60")) {
      const code = [];
      while (++i < lines.length && !lines[i].startsWith("\x60\x60\x60")) code.push(lines[i]);
      const pre = node("pre");
      pre.append(node("code", code.join("\n")));
      out.append(pre);
      continue;
    }
    if (
      line.includes("|") &&
      lines[i + 1]?.includes("|") &&
      cells(lines[i + 1]).every((x) => /^:?-{3,}:?$/.test(x))
    ) {
      const table = node("table");
      function row(line, tag) {
        const tr = node("tr");
        for (const val of cells(line)) {
          const c = node(tag);
          inline(c, val);
          tr.append(c);
        }
        table.append(tr);
      }
      row(line, "th");
      i++;
      while (lines[i + 1]?.includes("|")) row(lines[++i], "td");
      out.append(table);
      continue;
    }
    const title = line.match(/^#{1,6}\s+(.+)/);
    const el = node(title ? "h3" : "p");
    inline(el, title?.[1] || line);
    out.append(el);
  }
  target.replaceChildren(out);
}
export function message(role, text) {
  const user = role === "user",
    row = node("div", null, user ? "message own" : "message"),
    body = node("div", null, "answer");
  if (user) body.textContent = text;
  else markdown(body, text || "");
  row.append(body);
  return row;
}
