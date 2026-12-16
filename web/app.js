import { accountStorage, api, byId, integrated, notice, readable, state } from "./state.js";
import { clearChat, refreshHistory, restoreChat } from "./chat.js";
import { clearPlans, renderNotifications, refreshPlans } from "./plans.js";
import { openMap, resetMap } from "./maps.js";
import { openWorkspace, renderReview, resetWorkspace } from "./workspace.js";
import "./journeys.js";
import "./overview.js";
import "./shell.js";
import "./city-planner.js";
import { loadAdmin, loadModel, resetAccountSettings } from "./account.js";

const dialog = byId("connection");
let taskRefresh;

function setUser(user, token = "") {
  notice();
  clearChat();
  state.general = false;
  state.user = null;
  byId("legacy-plans").close();
  byId("filter-query").value = "";
  byId("filters").firstElementChild.click();
  resetMap();
  state.area = [];
  byId("plan-form").reset();
  clearPlans();
  resetWorkspace();
  state.user = user;
  state.token = token;
  state.mapKey = "";
  byId("map-key").value = "";
  const account = byId("account");
  account.textContent = user ? user.username.slice(0, 1).toUpperCase() : "登录";
  account.title = user?.username || "登录";
  account.setAttribute("aria-label", user ? "用户菜单" : "登录");
  account.classList.toggle("avatar", !!user);
  byId("account-menu").hidden = true;
  byId("bell").classList.remove("unread");
  byId("profile-name").textContent = user?.username || "";
  const preferences = accountStorage("settings", {});
  state.settings = { jev: preferences.jev ?? true, notify: preferences.notify ?? true };
  resetAccountSettings(user);
  restoreChat();
  if (user) renderNotifications();
  clearInterval(taskRefresh);
  if (user)
    taskRefresh = setInterval(() => {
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
  await loadModel();
  byId("jev").checked = state.settings.jev;
  byId("jev").disabled = !options.jev;
  byId("jev-status").hidden = options.jev;
  byId("notify").checked = state.settings.notify;
}

async function navigate() {
  const requested = location.hash.slice(1);
  const page = ["home", "chat", "plans", "map", "overview", "profile", "settings", "admin"].includes(requested)
    ? requested
    : "home";
  const main = document.querySelector("main");
  const old = document.querySelector("[data-page]:not([hidden])");
  if (old) old.dataset.scroll = main.scrollTop;
  state.page = page;
  if (page === "admin") {
    byId("page-title").textContent = "站点管理";
    document.title = "简旅 · 站点管理";
  }
  if (page !== "plans") byId("legacy-plans").close();
  document.dispatchEvent(new Event("trip:navigate"));
  for (const section of document.querySelectorAll("[data-page]"))
    section.hidden = section.dataset.page !== page;
  for (const link of document.querySelectorAll("nav a")) {
    if (link.hash === "#" + page) {
      link.setAttribute("aria-current", "page");
      byId("page-title").textContent = link.title;
      document.title = "简旅 · " + link.title;
    } else link.removeAttribute("aria-current");
  }
  main.scrollTop = Number(document.querySelector("[data-page]:not([hidden])").dataset.scroll || 0);
  renderReview();
  if (page === "map") void readable(openMap)();
  await openWorkspace();
  if (state.page !== page) return;
  if (!state.user) {
    if (["profile", "settings", "admin"].includes(page)) showLogin();
    return;
  }
  if (page === "chat" && state.general) await refreshHistory();

  if (page === "plans") await refreshPlans();
  if (page === "settings") await loadSettings();
  if (page === "admin") await loadAdmin();
  if (page === "profile") {
    renderNotifications();
    await refreshPlans(true);
  }
}

byId("base-field").hidden = integrated;
if (integrated) byId("base").value = location.origin;
byId("account").onclick = () => {
  if (state.user) byId("account-menu").hidden = !byId("account-menu").hidden;
  else showLogin();
};
document.addEventListener("trip:login", showLogin);
document.addEventListener("trip:expired", () => {
  setUser(null);
  showLogin();
});
byId("close").onclick = () => {
  if (!byId("close").disabled) dialog.close();
};
dialog.addEventListener("close", () => {
  byId("password").value = "";
  if (!state.user && ["profile", "settings", "admin"].includes(state.page)) location.hash = "home";
});
dialog.addEventListener("cancel", (event) => {
  if (byId("close").disabled) event.preventDefault();
});

byId("auth").onsubmit = async (event) => {
  event.preventDefault();
  const fields = Array.from(dialog.querySelectorAll("button,input"));
  fields.forEach((item) => {
    item.disabled = true;
  });
  byId("auth-status").textContent = "正在连接…";
  try {
    if (!integrated) state.base = backendAddress();
    const action = byId("auth").querySelector("button").value === "register" ? "register" : "login";
    const response = await api("/auth/" + action, {
      method: "POST",
      webSession: true,
      body: { username: byId("username").value.trim(), password: byId("password").value },
    });
    const draft = byId("question").value,
      request = byId("scoped-question").value,
      general = state.general;
    setUser(response.user, response.token);
    state.general = general;
    dialog.close();
    await readable(navigate)();
    byId("question").value = draft;
    byId("scoped-question").value = request;
  } catch (error) {
    byId("auth-status").textContent = error.message;
  } finally {
    fields.forEach((item) => {
      item.disabled = false;
    });
  }
};

byId("logout").onclick = readable(async () => {
  await api("/auth/logout", { method: "POST", webSession: true });
  setUser(null);
  location.hash = "home";
});

byId("settings").onsubmit = (event) => {
  event.preventDefault();
  state.settings = { jev: byId("jev").checked, notify: byId("notify").checked };
  state.mapKey = byId("map-key").value.trim();
  accountStorage("settings", null, state.settings);
  notice("设置已保存。", false);
};

window.addEventListener("hashchange", readable(navigate));
if (integrated) {
  try {
    setUser(await api("/auth/session"));
  } catch (error) {
    if (error.status !== 401) notice(error.message);
  }
}
await readable(navigate)();
