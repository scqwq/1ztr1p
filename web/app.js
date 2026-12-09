"use strict";

const byId = (id) => document.getElementById(id);
if (window.location.pathname.startsWith("/web/") && window.location.protocol !== "file:") {
  byId("base").value = window.location.origin;
}

const routes = [
  {
    name: "西湖慢游", region: "浙江 · 杭州", image: "west_lake_hangzhou.jpg",
    subtitle: "沿湖散步，把周末留给山水与茶园。",
    days: [
      ["北山街 · 白堤 · 孤山", "上午从断桥沿白堤走到孤山，午后在曲院风荷休息，傍晚沿北山街看湖。"],
      ["龙井村 · 九溪", "上午到龙井村逛茶园，午后按体力选择九溪步道的一段，留足返程时间。"]
    ]
  },
  {
    name: "京津铁路周末", region: "北京 · 天津", image: "beijing_tianjin_train.jpg",
    subtitle: "搭一程城际列车，沿海河认识天津。",
    days: [
      ["北京南站 · 天津站 · 海河", "从北京乘城际列车到天津，出站后从解放桥沿海河散步，晚饭安排在市中心。"],
      ["五大道 · 民园广场", "上午步行游览五大道，在民园广场附近午休，下午回天津站。出发前另查当日车次与余票。"]
    ]
  }
];

function element(tag, text) {
  const node = document.createElement(tag);
  node.textContent = text;
  return node;
}

function selectRoute(index) {
  const route = routes[index];
  byId("cover").src = "images/" + route.image;
  byId("region").textContent = route.region;
  byId("hero-title").textContent = route.name;
  byId("subtitle").textContent = route.subtitle;
  byId("duration").textContent = route.days.length + " 天";
  byId("days").replaceChildren(...route.days.map(([title, description], day) => {
    const row = document.createElement("li");
    const detail = document.createElement("div");
    detail.append(element("h3", title), element("p", description));
    row.append(element("strong", "第 " + (day + 1) + " 天"), detail);
    return row;
  }));
  Array.from(byId("routes").children).forEach((button, position) => {
    button.setAttribute("aria-pressed", String(position === index));
  });
}

routes.forEach((route, index) => {
  const button = element("button", route.name);
  button.onclick = () => selectRoute(index);
  byId("routes").append(button);
});
selectRoute(0);

let session = null;
let conversationId = "";
let submitAfterLogin = false;
const dialog = byId("connection");

function newConversation() {
  conversationId = "";
  byId("messages").replaceChildren();
  byId("chat-status").textContent = "";
  byId("reset").hidden = true;
}

function updateSession(next) {
  session = next;
  newConversation();
  byId("account").textContent = next ? "退出 · " + next.username : "连接后端";
  byId("send").textContent = next ? "发送" : "连接并提问";
}

function openAuth(sendAfter) {
  submitAfterLogin = sendAfter;
  byId("auth-status").textContent = "";
  dialog.showModal();
}

function serverAddress() {
  const url = new URL(byId("base").value.trim());
  const local = ["localhost", "127.0.0.1", "[::1]"].includes(url.hostname);
  if (url.protocol !== "https:" && !(local && url.protocol === "http:")) {
    throw new Error("远程服务请填写 HTTPS 地址，本机可使用 http://localhost:端口。");
  }
  if (url.username || url.password || url.search || url.hash) throw new Error("请填写后端服务的基础地址。");
  return url.href.replace(/\/+$/, "");
}

async function post(base, path, body, token) {
  const headers = { "Content-Type": "application/json", "X-1zTrip-Client": "1zTrip Web" };
  if (token) headers.Authorization = "Bearer " + token;
  let response;
  try {
    response = await fetch(base + path, {
      method: "POST", headers, body: JSON.stringify(body), redirect: "error",
      signal: AbortSignal.timeout(180000)
    });
  } catch (error) {
    if (error.name === "TimeoutError") throw new Error("请求超时，请稍后重试。");
    throw new Error("连接失败，请确认后端已启动，地址和端口正确。");
  }
  const data = await response.json().catch(() => null);
  if (!response.ok || !data || data.errcode) {
    const error = new Error(data?.errmsg || "服务响应异常（HTTP " + response.status + "）");
    error.status = response.status;
    throw error;
  }
  return data;
}

byId("account").onclick = () => {
  if (session) {
    updateSession(null);
    byId("question").value = "";
  } else {
    openAuth(false);
  }
};
byId("close").onclick = () => dialog.close();
dialog.onclose = () => { byId("password").value = ""; };
dialog.oncancel = (event) => { if (byId("close").disabled) event.preventDefault(); };
byId("reset").onclick = newConversation;

byId("auth").onsubmit = async (event) => {
  event.preventDefault();
  const action = event.submitter?.value === "register" ? "register" : "login";
  const controls = dialog.querySelectorAll("input,button");
  controls.forEach(control => { control.disabled = true; });
  byId("auth-status").textContent = "正在连接…";
  try {
    const base = serverAddress();
    const username = byId("username").value.trim();
    const result = await post(base, "/auth/" + action, { username, password: byId("password").value });
    if (!result.data?.token) throw new Error("后端未返回登录凭证。");
    updateSession({ base, username, token: result.data.token });
    dialog.close();
    if (submitAfterLogin) byId("chat").requestSubmit();
  } catch (error) {
    byId("auth-status").textContent = error.message;
  } finally {
    controls.forEach(control => { control.disabled = false; });
  }
};

byId("chat").onsubmit = async (event) => {
  event.preventDefault();
  const question = byId("question");
  const prompt = question.value.trim();
  if (!prompt || question.disabled) {
    if (!prompt) byId("chat-status").textContent = "请填写出行需求。";
    return;
  }
  if (!session) return openAuth(true);
  const controls = [question, byId("send"), byId("account"), byId("reset")];
  controls.forEach(control => { control.disabled = true; });
  byId("chat-status").textContent = "正在规划…";
  try {
    const body = { model: "default", stream: false, messages: [{ role: "user", content: prompt }] };
    if (conversationId) body.conversation_id = conversationId;
    const result = await post(session.base, "/agent/v1/chat/completions", body, session.token);
    const answer = result.choices?.[0]?.message?.content;
    if (typeof answer !== "string" || !answer.trim()) throw new Error("后端未返回有效回复，请重试。");
    conversationId = result.conversation_id || conversationId;
    byId("messages").append(element("strong", "你"), element("p", prompt),
      element("strong", "简旅"), element("p", answer));
    question.value = "";
    byId("chat-status").textContent = "";
    byId("reset").hidden = false;
  } catch (error) {
    if (error.status === 401) updateSession(null);
    byId("chat-status").textContent = error.status === 401 ? "登录已过期，请重新连接。" : error.message;
  } finally {
    controls.forEach(control => { control.disabled = false; });
    question.focus();
  }
};
