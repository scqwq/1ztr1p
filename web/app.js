import { accountStorage, api, byId, integrated, node, notice, readable, state } from "./state.js";
import { clearChat, refreshHistory, restoreChat } from "./chat.js";
import { clearPlans, renderNotifications, refreshPlans } from "./plans.js";
import { openMap, resetMap } from "./maps.js";
import { openWorkspace, renderReview, resetWorkspace, work } from "./workspace.js";
import "./journeys.js";
import "./city-planner.js";

const dialog = byId("connection");
let taskRefresh;

function setUser(user, token = "") {
  clearChat();
  if (state.user) {
    resetMap();
    state.area = [];
    byId("plan-form").reset();

  }
  clearPlans();
  resetWorkspace();
  state.user = user;
  state.token = token;
  state.mapKey = "";
  byId("map-key").value = "";
  byId("account").textContent = user ? "个人中心" : "登录";
  byId("profile-name").textContent = user?.username || "";
  state.settings = { model: "", jev: true, notify: true, ...accountStorage("settings", {}) };
  restoreChat();
  clearInterval(taskRefresh);
  if (user) taskRefresh = setInterval(() => {
    if (!document.hidden) readable(() => refreshPlans(true))();
  }, 25000);
}

function showLogin() {
  byId("auth-status").textContent = "";
  if (!dialog.open) dialog.showModal();
}

function backendAddress() {
  const url = new URL(byId("base").value.trim());
  const loopback = ["localhost", "127.0.0.1", "[::1]"].includes(url.hostname);
  if (url.protocol !== "https:" && !(loopback && url.protocol === "http:")) {
    throw new Error("远程后端请使用 HTTPS。");
  }
  if (url.username || url.password || url.search || url.hash || url.pathname !== "/") {
    throw new Error("请填写 Go 后端的基础地址。");
  }
  return url.origin;
}

async function loadSettings() {
  renderNotifications();
  const options = await api("/agent/v1/chat/options");
  const choices = byId("model");
  choices.replaceChildren(new Option("服务器默认", ""));
  for (const name of options.models ?? []) choices.append(new Option(name, name));
  choices.value = (options.models ?? []).includes(state.settings.model) ? state.settings.model : "";
  byId("jev").checked = state.settings.jev;
  byId("jev").disabled = !options.jev;
  byId("jev-status").hidden = options.jev;
  byId("notify").checked = state.settings.notify;
}

async function navigate() {
  const requested = location.hash.slice(1);
  const page = ["home", "chat", "plans", "map", "profile"].includes(requested) ? requested : "home";
  state.page = page;
  notice();
  for (const section of document.querySelectorAll("[data-page]")) section.hidden = section.dataset.page !== page;
  for (const link of document.querySelectorAll("nav a")) {
    if (link.hash === "#" + page) link.setAttribute("aria-current", "page");
    else link.removeAttribute("aria-current");
  }
  renderReview();
  if (page === "map") void readable(openMap)();
  if (page !== "profile") await openWorkspace();
  if (!state.user) {
    if (page === "profile") showLogin();
    return;
  }
  if (page === "chat" && work.id==="general") await refreshHistory();

  if (page === "plans") await refreshPlans();
  if (page === "profile") {
    await loadSettings();
    await refreshPlans(true);
  }
}

byId("base-field").hidden = integrated;
if (integrated) byId("base").value = location.origin;
byId("account").onclick = () => {
  if (state.user) location.hash = "profile";
  else showLogin();
};
document.addEventListener("trip:login", showLogin);
document.addEventListener("trip:expired", () => {
  setUser(null);
  showLogin();
});
byId("close").onclick = () => { if (!byId("close").disabled) dialog.close(); };
dialog.addEventListener("close", () => { byId("password").value = ""; });
dialog.addEventListener("cancel", event => { if (byId("close").disabled) event.preventDefault(); });

byId("auth").onsubmit = async event => {
  event.preventDefault();
  const fields = Array.from(dialog.querySelectorAll("button,input"));
  fields.forEach(item => { item.disabled = true; });
  byId("auth-status").textContent = "正在连接…";
  try {
    if (!integrated) state.base = backendAddress();
    const action = event.submitter?.value === "register" ? "register" : "login";
    const response = await api("/auth/" + action, {
      method: "POST", webSession: true,
      body: { username: byId("username").value.trim(), password: byId("password").value }
    });
    setUser(response.user, response.token);
    dialog.close();
    await readable(navigate)();
  } catch (error) {
    byId("auth-status").textContent = error.message;
  } finally {
    fields.forEach(item => { item.disabled = false; });
  }
};

byId("logout").onclick = readable(async () => {
  await api("/auth/logout", { method: "POST", webSession: true });
  setUser(null);
  location.hash = "home";
});

byId("settings").onsubmit = event => {
  event.preventDefault();
  state.settings = { model: byId("model").value, jev: byId("jev").checked, notify: byId("notify").checked };
  state.mapKey = byId("map-key").value.trim();
  accountStorage("settings", null, state.settings);
  notice("设置已保存。");
};

document.addEventListener("trip:open-history",readable(refreshHistory));
window.addEventListener("hashchange", readable(navigate));
if (integrated) {
  try { setUser(await api("/auth/session")); }
  catch (error) { if (error.status !== 401) notice(error.message); }
}
await readable(navigate)();
