import { api, byId, notice, readable, state } from "./state.js";

let page = 1;
const modelForm = byId("model-settings");
const modelKey = byId("model-key");
const modelStatus = byId("model-status");
const test = byId("test-model");
const remove = byId("delete-model");

function clearInvite() {
  byId("issued-invite").hidden = true;
  byId("issued-invite-code").value = "";
  byId("issued-invite-expiry").textContent = "";
}

function showModel(settings = {}) {
  byId("model").value = settings.model || "";
  byId("model-url").value = settings.base_url || "";
  modelKey.value = "";
  modelKey.placeholder = settings.has_api_key ? "已保存，留空可保留" : "";
  modelKey.required = !settings.has_api_key;
  test.disabled = remove.disabled = !settings.has_api_key;
  modelStatus.textContent = "";
}

export function resetAccountSettings(user) {
  page = 1;
  showModel();
  clearInvite();
  byId("admin-link").hidden = true;
  byId("admin-panel").hidden = true;
  byId("admin-users").replaceChildren();
  if (user) {
    void api("/account/model").then((settings) => {
      if (state.user === user) byId("admin-link").hidden = !settings.is_owner;
    }).catch(() => {});
  }
}

export async function loadModel() {
  const user = state.user;
  const settings = await api("/account/model");
  if (state.user !== user || state.page !== "settings") return;
  showModel(settings);
  byId("admin-link").hidden = !settings.is_owner;
}

modelForm.onsubmit = async (event) => {
  event.preventDefault();
  const save = modelForm.querySelector('button[type="submit"]');
  if (save.disabled) return;
  save.disabled = true;
  const user = state.user;
  try {
    const settings = await api("/account/model", {
      method: "PUT",
      body: { model: byId("model").value.trim(), base_url: byId("model-url").value.trim(), api_key: modelKey.value },
    });
    if (state.user === user) {
      showModel(settings);
      modelStatus.textContent = "模型配置已保存。";
    }
  } catch (error) {
    if (state.user === user) modelStatus.textContent = error.message;
  } finally {
    save.disabled = false;
  }
};

test.onclick = readable(async () => {
  modelStatus.textContent = "正在测试…";
  const user = state.user;
  try {
    await api("/account/model/test", { method: "POST" });
    if (state.user === user) modelStatus.textContent = "连接成功。";
  } catch (error) {
    if (state.user === user) modelStatus.textContent = error.message;
  }
});

remove.onclick = readable(async () => {
  const user = state.user;
  if (!window.confirm("清除已保存的模型配置？")) return;
  await api("/account/model", { method: "DELETE" });
  if (state.user === user) {
    showModel();
    modelStatus.textContent = "模型配置已清除。";
  }
});

export async function loadAdmin(requested = page) {
  const user = state.user;
  const status = byId("admin-status");
  const panel = byId("admin-panel");
  status.textContent = "正在加载…";
  try {
    const data = await api("/admin/users?page=" + requested);
    if (state.user !== user || state.page !== "admin") return;
    page = requested;
    const values = [
      ["注册账号", data.total],
      ["封禁账号", data.banned],
      ["模型调用", data.model_calls],
      ["异步任务", data.async_tasks],
    ];
    const stats = byId("admin-stats");
    stats.replaceChildren();
    for (const [title, count] of values) {
      const entry = document.createElement("div");
      const label = document.createElement("dt");
      const value = document.createElement("dd");
      label.textContent = title;
      value.textContent = count;
      entry.append(label, value);
      stats.append(entry);
    }
    const users = byId("admin-users");
    users.replaceChildren();
    for (const account of data.users || []) {
      const item = document.createElement("li");
      item.className = "row";
      const name = document.createElement("span");
      const isOwner = account.id === user.id;
      name.textContent = account.username + (isOwner ? "（当前站主）" : account.banned ? "（已封禁）" : "");
      item.append(name);
      if (!isOwner) {
        const action = document.createElement("button");
        action.textContent = account.banned ? "恢复账号" : "封禁账号";
        action.onclick = readable(async () => {
          if (!account.banned && !window.confirm("封禁 " + account.username + " 并结束其登录会话？")) return;
          await api("/admin/users/" + account.id, { method: "PATCH", body: { banned: !account.banned } });
          if (state.user === user && state.page === "admin") {
            await loadAdmin(page);
            notice(account.banned ? "账号已恢复。" : "账号已封禁。", false);
          }
        });
        item.append(action);
      }
      users.append(item);
    }
    byId("admin-prev").disabled = page <= 1;
    byId("admin-next").disabled = page * 50 >= data.total;
    panel.hidden = false;
    status.textContent = "";
  } catch (error) {
    if (state.user !== user || state.page !== "admin") return;
    panel.hidden = true;
    clearInvite();
    if (error.status === 403) byId("admin-link").hidden = true;
    status.textContent = error.status === 403 ? "仅站主可以管理账号。" : error.message;
  }
}

byId("issue-invite").onclick = readable(async () => {
  const user = state.user;
  const invite = await api("/admin/invites", { method: "POST" });
  if (state.user !== user || state.page !== "admin") return;
  byId("issued-invite-code").value = invite.code;
  const expires = new Date(invite.expires_at).toLocaleTimeString("zh-CN", { hour12: false });
  byId("issued-invite-expiry").textContent = expires + " 到期，可注册一次";
  byId("issued-invite").hidden = false;
});

byId("copy-invite").onclick = readable(async () => {
  const field = byId("issued-invite-code");
  try {
    await navigator.clipboard.writeText(field.value);
    notice("邀请码已复制。", false);
  } catch {
    field.focus();
    field.select();
    notice("请手动复制选中的邀请码。", false);
  }
});

document.addEventListener("trip:navigate", () => {
  if (state.page !== "admin") clearInvite();
});
byId("admin-prev").onclick = readable(() => loadAdmin(Math.max(1, page - 1)));
byId("admin-next").onclick = readable(() => loadAdmin(page + 1));
