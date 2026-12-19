import React, { useState as state, useEffect } from "react";
import { createRoot } from "react-dom/client";
import {
  Bell,
  ChevronDown,
  X,
  ArrowRight,
  UserRound,
  LogOut,
  Settings2,
  GraduationCap,
} from "lucide-react";
import "./styles.css";
export const kinds = ["选择题", "填空题", "判断题", "问答题"];
export const date = (t) => new Date(t * 1000).toLocaleDateString("sv-SE");
export const stamp = (t) =>
  date(t) + " " + new Date(t * 1000).toTimeString().slice(0, 5);
export async function api(op, x = {}) {
  const res = await fetch("/api/" + op, {
    method: "POST",
    headers: {
      "X-Portal": location.pathname.startsWith("/web-admin")
        ? "admin"
        : "student",
      "Content-Type": "application/json",
    },
    body: JSON.stringify(x),
  });
  const d = await res.json();
  if (res.status === 401 && op === "state") return d;
  if (res.status === 401) throw Error("请刷新页面并重新登录");
  if (!res.ok) throw Error(d.error || "请求失败");
  return d;
}
export function Dialog({ title, close, children }) {
  return (
    <div
      className="shade"
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) close();
      }}
    >
      <section className="dialog">
        <div className="line">
          <h2>{title}</h2>
          <button title="关闭" onClick={close}>
            <X />
          </button>
        </div>
        {children}
      </section>
    </div>
  );
}
function Brand() {
  return (
    <strong className="brand">
      <svg width="43" height="36" viewBox="0 0 44 36">
        <path fill="#a5d6ff" d="M8 1L22 7 36 1V17L22 26 8 17Z" />
        <path fill="#509dff" d="M4 7L22 15 40 7V21L22 30 4 21Z" />
        <path fill="#096aff" d="M0 14L22 23 44 14V25L22 35 0 25Z" />
      </svg>
      ExamGo
    </strong>
  );
}
function Avatar() {
  return (
    <svg width="38" height="38" viewBox="0 0 40 40">
      <circle cx="20" cy="20" r="20" fill="#c4e3ff" />
      <path fill="#187bf6" d="M7 35Q20 20 33 35Q20 45 7 35" />
      <rect x="11" y="8" width="18" height="21" rx="9" fill="#ffca99" />
      <path
        fill="#50322a"
        d="M11 20Q6 12 11 9Q21 0 26 7Q34 8 29 21L26 13Q19 17 14 15Z"
      />
      <path stroke="#46211a" strokeWidth="2" d="M16 19v2m8-2v2" />
      <path stroke="#a64430" fill="none" d="M17 24q3 3 6 0" />
    </svg>
  );
}
export function launch(Content, tabs, admin = false) {
  function App() {
    const [d, set] = state(null),
      [tab, go] = state(0),
      [menu, M] = state(""),
      [err, E] = state("");
    function error(e) {
      E(e.message);
      setTimeout(() => E(""), 4000);
    }
    async function refresh(auto = false) {
      let v = await api("state");
      if (auto && !v.me && v.demo && !admin && !sessionStorage.loggedOut)
        v = await api("login", { Login: "student", Password: "student123" });
      set({ ...v, offset: v.now * 1000 - Date.now() });
    }
    useEffect(() => {
      refresh(true).catch(error);
    }, []);
    async function run(op, x, done) {
      try {
        await api(op, x);
        await refresh();
        done?.();
      } catch (e) {
        error(e);
      }
    }
    const me = d?.me,
      other = admin ? "/" : "/web-admin/";
    const logout = async () => {
      sessionStorage.loggedOut = 1;
      await run("logout");
      go(0);
      M("");
    };
    const notices =
      d?.papers?.filter(
        (p) => p.End > d.now && !d.records.some((r) => r.PaperID === p.ID),
      ) || [];
    return (
      <>
        {err && <div className="toast">{err}</div>}
        {!d ? null : !me || !!me.Admin !== admin ? (
          <div className="login">
            <form
              className="card"
              onSubmit={(e) => {
                e.preventDefault();
                run("login", Object.fromEntries(new FormData(e.target)));
              }}
            >
              <Brand />
              <h2>{admin ? "考试管理端" : "学生端"}登录</h2>
              <label>
                账号
                <input
                  name="Login"
                  required
                  defaultValue={d.demo ? (admin ? "admin" : "student") : ""}
                />
              </label>
              <label>
                密码
                <input name="Password" required type="password" />
              </label>
              {d.demo && (
                <small>
                  演示账号 {admin ? "admin / admin123" : "student / student123"}
                </small>
              )}
              <button className="primary">登录</button>
              <a href={other}>
                {admin ? "返回学生端" : "进入管理端"} <ArrowRight size={16} />
              </a>
            </form>
          </div>
        ) : (
          <>
            <header>
              <div className="wrap">
                <Brand />
                {admin && <b className="adminLabel">管理端</b>}
                <nav>
                  {tabs.map((t, i) => (
                    <button
                      className={tab === i ? "active" : ""}
                      key={t}
                      onClick={() => {
                        go(i);
                        M("");
                      }}
                    >
                      {t}
                    </button>
                  ))}
                </nav>
                <div className="profile">
                  {!admin && (
                    <button
                      className="bell"
                      aria-label="通知"
                      onClick={() => M(menu === "bell" ? "" : "bell")}
                    >
                      <Bell size={22} />
                      {notices.length > 0 && <i />}
                    </button>
                  )}
                  <button onClick={() => M(menu === "user" ? "" : "user")}>
                    <Avatar />
                    {me.Name}
                    <ChevronDown size={16} />
                  </button>
                </div>
                {menu && (
                  <>
                    <div className="cover" onClick={() => M("")} />
                    <div className="pop card">
                      {menu === "bell" ? (
                        <>
                          <b>考试提醒</b>
                          {notices.map((p) => (
                            <button
                              key={p.ID}
                              onClick={() => {
                                go(1);
                                M("");
                              }}
                            >
                              {p.Title} ·{" "}
                              {p.Begin > d.now ? "即将开始" : "可参加"}
                            </button>
                          ))}
                          {!notices.length && "暂无新通知"}
                        </>
                      ) : (
                        <>
                          <small>
                            {me.Class} · {me.Login}
                          </small>
                          <a href={other}>
                            {admin ? <GraduationCap /> : <Settings2 />}
                            {admin ? "学生端" : "考试管理端"}
                          </a>
                          <button onClick={logout}>
                            <LogOut />
                            退出登录
                          </button>
                        </>
                      )}
                    </div>
                  </>
                )}
              </div>
            </header>
            <main className="wrap">
              <Content {...{ d, tab, go, run, refresh, error }} />
            </main>
          </>
        )}
      </>
    );
  }
  createRoot(document.getElementById("root")).render(<App />);
}
