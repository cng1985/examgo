import { reactive } from "vue";
export const kinds = ["选择题", "填空题", "判断题", "问答题"];
export const date = (t) => new Date(t * 1000).toLocaleDateString("sv-SE");
export const stamp = (t) =>
  date(t) + " " + new Date(t * 1000).toTimeString().slice(0, 5);
export function session(api) {
  const s = reactive({ data: null, busy: false, message: "", demo: false });
  let timer, controller;
  function notify(msg) {
    s.message = msg;
    clearTimeout(timer);
    timer = setTimeout(() => (s.message = ""), 3500);
  }
  function error(e) {
    if (e.name === "AbortError") return;
    if (e.code === 401) s.data = null;
    notify(e.message);
  }
  async function refresh() {
    controller?.abort();
    controller = new AbortController();
    const data = await api("state", {}, controller.signal);
    data.offset = data.now * 1000 - Date.now();
    s.data = data;
  }
  async function run(op, payload = {}, done) {
    if (s.busy) return;
    s.busy = true;
    try {
      await api(op, payload);
      if (op === "logout") {
        controller?.abort();
        s.data = null;
        sessionStorage.loggedOut = 1;
      } else await refresh();
      done?.();
    } catch (e) {
      error(e);
    } finally {
      s.busy = false;
    }
  }
  return Object.assign(s, { refresh, run, error, notify });
}
