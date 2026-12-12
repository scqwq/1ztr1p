export const byId = id => document.getElementById(id);
export const integrated = location.pathname.startsWith("/web/");
export const state = {
  user: null, base: integrated ? location.origin : "", token: "", mapKey: "",
  settings: { model: "", jev: true, notify: true }, area: [], page: "home"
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

export function notice(message = "") {
  const item = byId("notice");
  item.textContent = message;
  item.hidden = !message;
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

export function fetchAPI(path, { method = "GET", body, signal, map = false, webSession = false } = {}) {
  if (!state.base) throw new Error("请先连接简旅后端。");
  const headers = { "X-1zTrip-Client": "1zTrip Web" };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (state.token) headers.Authorization = "Bearer " + state.token;
  if (webSession && integrated) headers["X-1zTrip-Session"] = "cookie";
  if (map && state.mapKey) headers["X-1zTrip-Map-Key"] = state.mapKey;
  return fetch(state.base + path, {
    method, headers, signal, credentials: "same-origin", redirect: "error",
    body: body === undefined ? undefined : JSON.stringify(body)
  });
}

export async function responseError(response) {
  const info = await response.json().catch(() => null);
  const error = new Error(info?.errmsg || "请求失败（" + response.status + "）");
  error.status = response.status;
  error.retryAfter = Number(response.headers.get('Retry-After')) || 0;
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
    try { await action(...args); }
    catch (error) { notice(error.status === 401 ? "登录已失效，请重新登录。" : error.message); }
  };
}
