import { message, markdown } from "./markdown.js";
import {
  ask,
  accountStorage,
  api,
  byId,
  fetchAPI,
  listButton,
  node,
  notice,
  readable,
  requireUser,
  responseError,
  state,
} from "./state.js";

let conversation = "";
let checkpoints = {};
let pending = null;
let pendingReply = null;
let active = null;
let historyPage = 0;
let history = [];
let viewVersion = 0;
let messagePage = 0;

function saveCheckpoint() {
  if (!pending) return;
  checkpoints[pending.id || "new"] = { ...pending };
  checkpoints = Object.fromEntries(Object.entries(checkpoints).slice(-12));
  accountStorage("chat-progress", {}, checkpoints);
  accountStorage("chat-view", "", conversation);
}

function removeCheckpoint(item) {
  delete checkpoints[item.id || "new"];
  accountStorage("chat-progress", {}, checkpoints);
}

export function clearChat() {
  active?.controller.abort();
  active = null;
  pending = null;
  pendingReply = null;
  conversation = "";
  checkpoints = {};
  history = [];
  historyPage = 0;
  byId("more-history").hidden = true;
  viewVersion++;
  byId("messages").replaceChildren();
  byId("history").replaceChildren();
  byId("question").value = "";
  byId("more-messages").hidden = true;
  setTitle();
  updateControls();
}

export function restoreChat() {
  if (!state.user) return;
  checkpoints = accountStorage("chat-progress", {});
  const last = accountStorage("chat-view", "");
  if (checkpoints[last || "new"]) {
    conversation = last;
    pending = checkpoints[last || "new"];
    addMessage("user", pending.prompt);
    if (pending.reply) pendingReply = addMessage("assistant", pending.reply);
    setTitle();
    updateControls("发送「继续」恢复这轮对话。");
  }
}

function setTitle() {
  byId("chat-title").textContent =
    history.find((item) => item.conversation_id === conversation)?.title || "旅行助手";
  byId("thread-tools").hidden = !conversation;
  byId("rename-chat").hidden = !conversation;
  byId("delete-chat").hidden = !conversation;
}

export async function refreshHistory(next = false) {
  if (!state.user) return;
  const owner = state.user;
  const page = next ? historyPage + 1 : 1;
  const data = await api("/agent/conversations?page=" + page);
  if (state.user !== owner) return;
  historyPage = page;
  history = (next ? history : []).concat(data.conversations ?? []);
  const list = byId("history");
  list.replaceChildren();
  let last;
  const today = new Date(),
    yesterday = new Date();
  yesterday.setDate(today.getDate() - 1);
  for (const entry of history) {
    const date = new Date(entry.updated_at || entry.created_at).toDateString();
    const group =
      date === today.toDateString() ? "今天" : date === yesterday.toDateString() ? "昨天" : "更早";
    if (last !== group) list.append(node("li", group, "group-label"));
    last = group;
    listButton(
      list,
      entry.title || "新对话",
      readable(() => openConversation(entry.conversation_id)),
      entry.conversation_id === conversation,
    );
  }
  if (!history.length && !pending?.id) list.append(node("li", "暂无历史对话", "group-label"));
  if (pending?.id && !history.some((entry) => entry.conversation_id === pending.id)) {
    listButton(
      list,
      "未完成的对话",
      readable(() => openConversation(pending.id)),
      true,
    );
  }
  byId("more-history").hidden = data.pagination.total_pages <= page;
  setTitle();
}

function addMessage(role, text = "") {
  const entry = message(role, text),
    content = entry.firstChild;
  const log = byId("messages");
  log.append(entry);
  log.scrollTop = log.scrollHeight;
  return content;
}

async function openConversation(id) {
  if (active) return notice("请先停止当前生成。");
  const version = ++viewVersion;
  const data = await api("/agent/conversations/" + encodeURIComponent(id) + "?page_size=100");
  if (viewVersion !== version) return;
  conversation = id;
  pending = checkpoints[id] || null;
  pendingReply = null;
  accountStorage("chat-view", "", id);
  byId("messages").replaceChildren();
  const messages = (data.messages ?? []).filter((message) => ["user", "assistant"].includes(message.role));
  for (const message of messages) addMessage(message.role, message.content);
  messagePage = 1;
  byId("more-messages").hidden = (data.pagination?.total_pages ?? 0) <= messagePage;
  if (pending) {
    if (messages.at(-1)?.content !== pending.prompt && messages.at(-2)?.content !== pending.prompt)
      addMessage("user", pending.prompt);
    if (pending.reply && messages.at(-1)?.content !== pending.reply)
      pendingReply = addMessage("assistant", pending.reply);
  }
  updateControls(pending ? "发送「继续」恢复这轮对话。" : "");
  await refreshHistory();
}

async function readEvents(response, onEvent) {
  if (!response.body) throw new Error("浏览器无法读取回复流。");
  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  let buffered = "";
  let data = [];
  try {
    for (;;) {
      const { done, value } = await reader.read();
      buffered += decoder.decode(value, { stream: !done });
      let newline;
      while ((newline = buffered.indexOf("\n")) >= 0) {
        const line = buffered.slice(0, newline).replace(/\r$/, "");
        buffered = buffered.slice(newline + 1);
        if (line.startsWith("data:")) data.push(line.slice(5).replace(/^ /, ""));
        if (line === "" && data.length) {
          if (onEvent(data.join("\n"))) return;
          data = [];
        }
      }
      if (done) throw new Error("回复未完整接收。");
    }
  } finally {
    await reader.cancel().catch(() => {});
    reader.releaseLock();
  }
}

function updateControls(message = "") {
  byId("stream-status").textContent = message;
  byId("send").disabled = Boolean(active);
  byId("stop").hidden = !active;
  byId("stop").disabled = !active?.item.streamId || Boolean(active?.stopRequested);
}

function requestBody(item, resume) {
  if (resume) return { stream: true, stream_resume_id: item.streamId, stream_offset: 0 };
  const content = item.reply
    ? "请继续处理原请求。\n原请求：" + item.prompt + "\n上次已生成：" + item.reply
    : item.prompt;
  return {
    model: "default",
    stream: true,
    messages: [{ role: "user", content }],
    conversation_id: item.id || undefined,
    web_jev: item.settings.jev,
    web_model: item.settings.model || undefined,
  };
}

async function streamReply(item, resume = false) {
  const run = { controller: new AbortController(), item, stopRequested: false };
  active = run;
  updateControls("正在生成…");
  const reply = pendingReply || addMessage("assistant", item.reply);
  pendingReply = reply;
  let message = "";
  try {
    const response = await fetchAPI("/agent/v1/chat/completions", {
      method: "POST",
      signal: run.controller.signal,
      body: requestBody(item, resume),
    });
    if (!response.ok) throw await responseError(response);
    if (active !== run) return;
    const oldID = item.id;
    item.id = response.headers.get("X-Conversation-Id") || item.id;
    item.streamId = response.headers.get("X-Stream-Id") || item.streamId;
    if (item.id) conversation = item.id;
    if (oldID !== item.id) delete checkpoints[oldID || "new"];
    if (resume) item.reply = "";
    saveCheckpoint();
    updateControls("正在生成…");
    await readEvents(response, (data) => {
      if (active !== run) return true;
      if (data === "[DONE]") return true;
      const payload = JSON.parse(data);
      if (payload.errcode) {
        const error = new Error(payload.errmsg || "生成中断。");
        error.streamFailed = true;
        throw error;
      }
      const text = payload.choices?.[0]?.delta?.content;
      if (typeof text === "string") {
        if (!run.hasText) {
          item.reply = "";
          run.hasText = true;
        }
        item.reply += text;
        reply.textContent = item.reply;
        byId("messages").scrollTop = byId("messages").scrollHeight;
        saveCheckpoint();
      }
      return false;
    });
    if (active !== run) return;
    markdown(reply, item.reply);
    byId("messages").scrollTop = byId("messages").scrollHeight;
    removeCheckpoint(item);
    pending = null;
    pendingReply = null;
    await readable(refreshHistory)();
  } catch (error) {
    if (active !== run) return;
    if (run.stopRequested) {
      item.streamId = "";
      message = "已停止。发送「继续」可接着处理。";
    } else if (resume && (error.status === 404 || error.streamFailed)) {
      item.streamId = "";
      saveCheckpoint();
      reply.parentElement.remove();
      pendingReply = null;
      active = null;
      return streamReply(item);
    } else {
      if (error.streamFailed) item.streamId = "";
      message = (error.status === 401 ? "登录已失效。" : "回复中断。") + "发送「继续」可尝试恢复。";
    }
    if (!reply.textContent) {
      reply.parentElement.remove();
      pendingReply = null;
    }
    saveCheckpoint();
    if (error.status === 401) document.dispatchEvent(new Event("trip:expired"));
  } finally {
    if (active === run) {
      active = null;
      updateControls(message);
      setTitle();
    }
  }
}

byId("chat-form").onsubmit = readable(async (event) => {
  event.preventDefault();
  if (active || !requireUser()) return;
  const input = byId("question");
  const text = input.value.trim();
  if (!text) return;
  input.value = "";
  notice();
  if (pending && /^(继续|接着来|继续生成)[。！!\s]*$/.test(text)) {
    await streamReply(pending, Boolean(pending.streamId));
    return;
  }
  if (pending) {
    input.value = text;
    return updateControls("发送「继续」恢复这轮，或新建对话。");
  }
  pending = { id: conversation, prompt: text, reply: "", streamId: "", settings: { ...state.settings } };
  saveCheckpoint();
  addMessage("user", text);
  await streamReply(pending);
});

byId("stop").onclick = readable(async () => {
  const run = active;
  if (!run?.item.streamId || run.stopRequested) return;
  run.stopRequested = true;
  updateControls("正在停止…");
  try {
    await api("/agent/v1/chat/stop", { method: "POST", body: { stream_id: run.item.streamId } });
    if (active !== run) return;
    run.item.streamId = "";
    saveCheckpoint();
    run.controller.abort();
  } catch (error) {
    run.stopRequested = false;
    if (active === run) updateControls("未能停止生成。");
    throw error;
  }
});

byId("new-chat").onclick = async () => {
  if (active) return notice("请先停止当前生成。");
  if (pending && !pending.id && !(await ask("清除这条尚未保存的对话？"))) return;
  if (pending && !pending.id) removeCheckpoint(pending);
  conversation = "";
  pending = null;
  pendingReply = null;
  viewVersion++;
  accountStorage("chat-view", "", "");
  byId("messages").replaceChildren();
  byId("more-messages").hidden = true;
  setTitle();
  updateControls();
};

byId("more-history").onclick = readable(() => refreshHistory(true));
byId("more-messages").onclick = readable(async () => {
  if (!conversation || active) return;
  const version = viewVersion;
  const page = messagePage + 1;
  const button = byId("more-messages");
  button.disabled = true;
  try {
    const data = await api(
      "/agent/conversations/" + encodeURIComponent(conversation) + "?page_size=100&page=" + page,
    );
    if (version !== viewVersion) return;
    messagePage = page;
    for (const message of data.messages ?? []) {
      if (["user", "assistant"].includes(message.role)) addMessage(message.role, message.content);
    }
    button.hidden = data.pagination.total_pages <= page;
  } finally {
    button.disabled = false;
  }
});
byId("rename-chat").onclick = readable(async () => {
  if (active || !requireUser()) return;
  const id = conversation;
  const title = await ask("对话名称", byId("chat-title").textContent);
  if (!title || id !== conversation) return;
  await api("/agent/conversations/" + encodeURIComponent(conversation), { method: "PATCH", body: { title } });
  await refreshHistory();
});
byId("delete-chat").onclick = readable(async () => {
  if (active || !requireUser() || !(await ask("删除这条对话？"))) return;
  await api("/agent/conversations/" + encodeURIComponent(conversation), { method: "DELETE" });
  if (pending) removeCheckpoint(pending);
  byId("new-chat").click();
  await refreshHistory();
});
