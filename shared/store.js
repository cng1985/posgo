import { ref, computed } from "vue";
export const admin = location.pathname.startsWith("/admin"),
  state = ref(),
  error = ref(""),
  modal = ref(""),
  draft = ref({}),
  page = ref(admin ? "销售报表" : "收银台"),
  busy = ref(false),
  demo = ref(false),
  ready = ref(false);
export const money = (n) => "¥" + (n / 100).toFixed(2),
  cents = (n) => Math.round(Number(n) * 100),
  date = (d) => new Date(d).toLocaleString("zh-CN", { hour12: false }),
  shift = computed(() =>
    state.value?.Shifts.find((s) => s.Staff === state.value.Me.Name && !s.End),
  );
export function show(name, obj = {}) {
  draft.value = { ...obj };
  modal.value = name;
}
let timeout;
export function notify(msg) {
  error.value = msg;
  clearTimeout(timeout);
  timeout = setTimeout(() => (error.value = ""), 3500);
}
export async function api(op, data = {}, options = {}) {
  const res = await fetch("/api/" + (admin ? "admin/" : "") + op, {
    method: "POST",
    signal: options.signal,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  const body = await res.json();
  if (!Number.isInteger(body.code) || typeof body.msg !== "string")
    throw Error("接口响应格式错误");
  if (!res.ok || body.code !== 200) {
    if (res.status === 401) {
      state.value = null;
      modal.value = "";
      if (body.data) demo.value = body.data.Demo;
    }
    throw Error(body.msg);
  }
  if (options.paged) {
    if (
      !Array.isArray(body.data) ||
      !Number.isSafeInteger(body.total) ||
      body.total < 0 ||
      body.page !== data.page ||
      body.page_size !== data.size
    )
      throw Error("分页响应格式错误");
    return body;
  }
  return body.data;
}
let revision = 0;
export async function refresh() {
  const current = ++revision;
  const s = await api("state");
  if (current !== revision) return;
  if (admin && !s.Me.Admin) throw Error("请用管理员账号登录");
  state.value = s;
  demo.value = s.Demo;
}
export async function init() {
  try {
    const info = await api("session");
    demo.value = info.Demo;
    if (!info.Signed) {
      if (!info.Demo || sessionStorage.signedOut) return;
      await api("demo");
    }
    await refresh();
  } catch (e) {
    notify(e.message);
  } finally {
    ready.value = true;
  }
}
export async function send(op, data = {}, done, failed) {
  if (busy.value) return;
  busy.value = true;
  try {
    const id = await api(op, data);
    modal.value = "";
    if (op === "logout") {
      sessionStorage.signedOut = "1";
      location.reload();
      return;
    }
    if (op === "login" || op === "demo") sessionStorage.removeItem("signedOut");
    await refresh();
    if (done) done(id);
    else notify("操作成功");
  } catch (e) {
    notify(e.message);
    failed?.(e);
  } finally {
    busy.value = false;
  }
}
