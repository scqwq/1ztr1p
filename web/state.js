export const byId = (id) => document.getElementById(id);
export const integrated = location.pathname.startsWith("/web/");
export const state = {
  user: null,
  base: integrated ? location.origin : "",
  token: "",
  mapKey: "",
  settings: { jev: true, notify: true },
  area: [],
  general: false,
  page: "home",
};

export function node(tag, text, className) {
  const item = document.createElement(tag);
  if (text != null) item.textContent = text;
  if (className) item.className = className;
  return item;
}

export function listButton(list, label, action, selected = false) {
  const row = node("li");
  const button = node("button", label);
  button.type = "button";
  if (selected) button.setAttribute("aria-current", "true");
  button.onclick = action;
  row.append(button);
  list.append(row);
  return button;
}

let noticeTimer;
export function notice(message = "", persistent = true) {
  clearTimeout(noticeTimer);
  const item = byId("notice");
  const container = byId("legacy-plans").open ? byId("legacy-plans") : document.querySelector("main");
  if (item.parentElement !== container) container.prepend(item);
  item.querySelector("span").textContent = message;
  item.hidden = !message;
  if (message && !persistent) noticeTimer = setTimeout(() => notice(), 4500);
}
byId("dismiss").onclick = () => notice();
export function icon(name) {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("class", "icon");
  svg.setAttribute("aria-hidden", "true");
  const use = document.createElementNS(svg.namespaceURI, "use");
  use.setAttribute("href", "images/icons.svg#" + name);
  svg.append(use);
  return svg;
}
export function press(button, value) {
  button.setAttribute("aria-pressed", String(value));
}
export function iconLabel(button, name, title) {
  button.replaceChildren(icon(name));
  button.title = title;
  button.setAttribute("aria-label", title);
}
export function accountStorage(key, fallback, value) {
  if (!state.user) return fallback;
  const name = "1ztrip:" + state.base + ":" + state.user.id + ":" + key;
  try {
    if (value === undefined) return JSON.parse(localStorage.getItem(name)) ?? fallback;
    localStorage.setItem(name, JSON.stringify(value));
  } catch {
    return fallback;
  }
}

export function requireUser() {
  if (state.user) return true;
  document.dispatchEvent(new Event("trip:login"));
  return false;
}

export function fetchAPI(path, { method = "GET", body, signal, map = false, webSession = false, base = state.base } = {}) {
  if (!base) throw new Error("请先连接简旅后端。");
  const headers = { "X-1zTrip-Client": "1zTrip Web" };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (base === state.base && state.token) headers.Authorization = "Bearer " + state.token;
  if (webSession && integrated) headers["X-1zTrip-Session"] = "cookie";
  if (map && state.mapKey) headers["X-1zTrip-Map-Key"] = state.mapKey;
  return fetch(base + path, {
    method,
    headers,
    signal,
    credentials: "same-origin",
    redirect: "error",
    body: body === undefined ? undefined : JSON.stringify(body),
  });
}

export async function responseError(response) {
  const info = await response.json().catch(() => null);
  const error = new Error(info?.errmsg || "请求失败（" + response.status + "）");
  error.status = response.status;
  error.data = info?.data;
  error.retryAfter = Number(response.headers.get("Retry-After")) || 0;
  return error;
}

export async function api(path, options) {
  const response = await fetchAPI(path, options);
  if (!response.ok) {
    if (response.status === 401 && state.user) document.dispatchEvent(new Event("trip:expired"));
    throw await responseError(response);
  }
  const payload = await response.json();
  if (payload.errcode) throw new Error(payload.errmsg);
  return payload.data;
}

export function readable(action) {
  return async (...args) => {
    const control = args[0]?.currentTarget;
    const button = control instanceof HTMLButtonElement ? control : null;
    if (button?.hasAttribute("aria-busy")) return;
    button?.setAttribute("aria-busy", "true");
    try {
      await action(...args);
    } catch (error) {
      notice(error.status === 401 ? "登录已失效，请重新登录。" : error.message);
    } finally {
      button?.removeAttribute("aria-busy");
    }
  };
}

// Resolve only after the dialog closes so Escape and Cancel follow the same path.
export function ask(text, initial, options = {}) {
  const dialog = node("dialog"),
    form = node("form"),
    title = node("h2", options.title || (initial === undefined ? "确认操作" : text));
  dialog.setAttribute("aria-label", title.textContent);
  form.method = "dialog";
  form.append(title);
  const input = node("input");
  if (initial === undefined) form.append(node("p", text, "dialog-message"));
  else {
    input.value = initial;
    input.setAttribute("aria-label", text);
    form.append(input);
  }
  const controls = node("div", null, "footer"),
    cancel = node("button", options.cancel || "取消"),
    ok = node(
      "button",
      options.confirm || (initial === undefined ? "确认" : "保存"),
      options.confirmStyle ?? (initial === undefined ? "danger" : "primary"),
    );
  cancel.type = "button";
  cancel.autofocus = !!options.cancelFirst;
  if (options.cancelFirst) cancel.className = "primary";
  cancel.onclick = () => dialog.close();
  ok.value = "ok";
  controls.append(cancel, ok);
  form.append(controls);
  dialog.append(form);
  document.body.append(dialog);
  return new Promise((resolve) => {
    dialog.onclose = () => {
      dialog.remove();
      resolve(dialog.returnValue === "ok" ? (initial === undefined ? true : input.value.trim()) : null);
    };
    dialog.showModal();
    if (initial !== undefined) input.select();
  });
}
