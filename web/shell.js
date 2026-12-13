import { byId, iconLabel, press, requireUser, state } from "./state.js";

const body = document.body,
  sidebar = byId("sidebar"),
  toggle = byId("toggle-nav");
const phone = matchMedia("(max-width:767px)"),
  narrow = matchMedia("(max-width:959px)");
function nav(open) {
  const drawer = phone.matches && open;
  body.classList.toggle("compact", !open && !phone.matches);
  body.classList.toggle("drawer", drawer);
  sidebar.inert = phone.matches && !open;
  document.querySelector("main").inert = document.querySelector(".top").inert = drawer;
  byId("shade").hidden = !drawer;
  iconLabel(
    toggle,
    phone.matches ? "menu" : open ? "menu-fold" : "menu-unfold",
    open ? "折叠导航" : "展开导航",
  );
  toggle.setAttribute("aria-expanded", open);
  if (drawer) byId("close-nav").focus();
}
function closeNav() {
  if (body.classList.contains("drawer")) {
    nav(false);
    toggle.focus();
  }
  byId("account-menu").hidden = true;
}
function adapt() {
  nav(!narrow.matches);
  byId("general-history").hidden = phone.matches || !state.general;
  route(false);
}
function route(expanded) {
  press(byId("view-map"), expanded);
  press(byId("view-config"), !expanded);
  document.querySelector(".map-workspace").classList.toggle("expanded", expanded);
  iconLabel(byId("toggle-route"), expanded ? "menu-unfold" : "menu-fold", expanded ? "展开配置" : "收起配置");
}
byId("view-map").onclick = () => route(true);
byId("view-config").onclick = () => route(false);
byId("pick-legacy").onclick = () => {
  if (phone.matches) route(true);
};
document.addEventListener("trip:focus", () => {
  if (phone.matches) route(false);
});
toggle.onclick = () => nav(toggle.getAttribute("aria-expanded") !== "true");
byId("close-nav").onclick = byId("shade").onclick = closeNav;
byId("toggle-route").onclick = () =>
  route(!document.querySelector(".map-workspace").classList.contains("expanded"));
for (const media of [phone, narrow]) media.onchange = adapt;
adapt();
document.addEventListener("trip:navigate", closeNav);
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape" && !document.querySelector("dialog[open]")) {
    closeNav();
    document.querySelectorAll("details.popup[open],#map-extra[open]").forEach((el) => (el.open = false));
    if (phone.matches) byId("general-history").hidden = true;
  }
});
document.addEventListener("click", (e) => {
  if (!e.target.closest("#account")) byId("account-menu").hidden = true;
  if (e.target.closest("#sidebar a, #recent-list button")) closeNav();
  if (phone.matches && !e.target.closest("#toggle-history,#more-history"))
    byId("general-history").hidden = true;
  for (const el of document.querySelectorAll("details.popup[open],#map-extra[open]"))
    if (!el.querySelector("summary").contains(e.target)) el.open = false;
});
function theme(dark) {
  document.documentElement.dataset.theme = dark ? "dark" : "light";
  iconLabel(byId("theme"), dark ? "sunny" : "moon", dark ? "切换浅色主题" : "切换深色主题");
  press(byId("light"), !dark);
  press(byId("dark"), dark);
  try {
    localStorage.setItem("1ztrip:theme", dark ? "dark" : "light");
  } catch {}
}
theme(document.documentElement.dataset.theme === "dark");
byId("theme").onclick = () => theme(document.documentElement.dataset.theme !== "dark");
byId("light").onclick = () => theme(false);
byId("dark").onclick = () => theme(true);
byId("sign-out").onclick = () => byId("logout").click();
byId("bell").onclick = () => {
  if (requireUser()) location.hash = "profile";
};
byId("show-tasks").onclick = () => {
  if (requireUser()) byId("legacy-plans").showModal();
};
byId("close-tasks").onclick = () => byId("legacy-plans").close();
byId("base").oninvalid = () => (byId("base-field").open = true);
for (const tab of byId("auth-tabs").children)
  tab.onclick = () => {
    for (const item of tab.parentElement.children) press(item, item === tab);
    const submit = byId("auth").querySelector("button");
    submit.value = tab.value;
    submit.textContent = tab.textContent;
    byId("connection-title").textContent = tab.textContent + "简旅";
    byId("password").autocomplete = tab.value === "login" ? "current-password" : "new-password";
    byId("auth-status").textContent = "";
  };
for (const el of document.querySelectorAll(".composer textarea")) {
  el.oninput = () => {
    el.style.height = "auto";
    el.style.height = el.scrollHeight + "px";
  };
  el.onkeydown = (e) => {
    if (e.key === "Enter" && !e.shiftKey && !e.isComposing) {
      e.preventDefault();
      if (!el.form.querySelector(".primary").disabled) el.form.requestSubmit();
    }
  };
  el.form.addEventListener("submit", () => requestAnimationFrame(el.oninput));
}
document.addEventListener(
  "invalid",
  (e) => {
    for (let p = e.target.parentElement; p; p = p.parentElement) if (p.tagName === "DETAILS") p.open = true;
  },
  true,
);
