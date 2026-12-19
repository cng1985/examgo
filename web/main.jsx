import React, { useEffect, useState as state, useRef } from "react";
import { launch, api, Dialog, date, stamp, kinds } from "../shared";
import {
  ArrowRight,
  ClipboardList,
  CopyCheck,
  Target,
  Medal,
  CodeXml,
  Database,
  Network,
  Layers,
  ChevronLeft,
  ChevronRight,
  Clock3,
  CalendarDays,
  BookOpen,
  Timer,
} from "lucide-react";
function Calendar({ d }) {
  const [offset, O] = state(0),
    [day, D] = state("");
  let t = new Date(),
    first = new Date(t.getFullYear(), t.getMonth() + offset, 1);
  const events = (s) => [
    ...d.papers.filter((p) => date(p.End) === s).map((p) => p.Title + "截止"),
    ...d.records
      .filter((r) => r.Finish && date(r.Finish) === s)
      .map((r) => r.Title + "已交卷"),
    ...(d.practice.some((p) => date(p.At) === s) ? ["完成习题练习"] : []),
  ];
  return (
    <section className="card calendar">
      <div className="line heading">
        <h2>学习日历</h2>
        <div className="row">
          <button
            aria-label="上月"
            onClick={() => {
              O(offset - 1);
              D("");
            }}
          >
            <ChevronLeft />
          </button>
          <b>
            {first.getFullYear()} 年 {first.getMonth() + 1} 月
          </b>
          <button
            aria-label="下月"
            onClick={() => {
              O(offset + 1);
              D("");
            }}
          >
            <ChevronRight />
          </button>
        </div>
      </div>
      <div className="days">
        {[..."日一二三四五六"].map((w) => (
          <small key={w}>{w}</small>
        ))}
        {Array.from(
          {
            length:
              Math.ceil(
                (first.getDay() +
                  new Date(
                    first.getFullYear(),
                    first.getMonth() + 1,
                    0,
                  ).getDate()) /
                  7,
              ) * 7,
          },
          (_, i) => {
            let dt = new Date(first);
            dt.setDate(1 + i - first.getDay());
            let s = date(dt / 1000);
            return (
              <button
                key={s}
                className={
                  (s === (day || date(t / 1000))
                    ? "today"
                    : dt.getMonth() != first.getMonth()
                      ? "muted"
                      : "") + (events(s).length ? " dot" : "")
                }
                onClick={() => D(day === s ? "" : s)}
              >
                {dt.getDate()}
              </button>
            );
          },
        )}
      </div>
      {day && (
        <small>
          {day}　{events(day).join("、") || "暂无学习记录"}
        </small>
      )}
    </section>
  );
}
function Stats({ d }) {
  let days = new Set(d.practice.map((p) => date(p.At))),
    streak = 0;
  let rs = d.records.filter((r) => r.Finish);
  rs.forEach((r) => days.add(date(r.Finish)));
  let t = new Date();
  while (days.has(date(t / 1000))) {
    streak++;
    t.setDate(t.getDate() - 1);
  }
  const scored = rs.filter((r) => !r.Pending);
  return (
    <div className="stats">
      {[
        [ClipboardList, "已参加考试", rs.length, "次"],
        [CopyCheck, "完成练习", d.practice.length, "题"],
        [
          Target,
          "考试平均分",
          scored.length
            ? Math.round(
                scored.reduce((s, r) => s + r.Score, 0) / scored.length,
              )
            : "—",
          "分",
        ],
        [Medal, "连续学习", streak, "天"],
      ].map(([Icon, label, n, unit], i) => (
        <div className="card row" key={label}>
          <span className={"icon c" + i}>
            <Icon />
          </span>
          <div>
            {label}
            <div className="num">
              <strong>{n}</strong> {unit}
            </div>
          </div>
        </div>
      ))}
    </div>
  );
}
function Answer({ q, value, change, locked }) {
  let opts =
    q.Kind === "判断题"
      ? ["正确", "错误"]
      : q.Kind === "选择题"
        ? q.Options
        : null;
  return (
    <>
      <h3>{q.Title}</h3>
      {opts ? (
        opts.map((o, i) => (
          <button
            disabled={locked}
            className={"option " + (o === value ? "picked" : "")}
            key={i}
            onClick={() => change(o)}
          >
            {String.fromCharCode(i + 65)}.　{o}
          </button>
        ))
      ) : (
        <textarea
          disabled={locked}
          rows={q.Kind === "问答题" ? 6 : 2}
          placeholder="请输入答案"
          value={value}
          onChange={(e) => change(e.target.value)}
        />
      )}
    </>
  );
}
function Practice({ d, error, refresh }) {
  const [subject, S] = state(""),
    [kind, K] = state(""),
    [i, I] = state(0),
    [v, V] = state(""),
    [r, R] = state(null);
  let list = d.questions.filter(
      (q) => (!kind || kind === q.Kind) && (!subject || q.Subject === subject),
    ),
    q = list[i];
  function reset(n) {
    I(n);
    V("");
    R(null);
  }
  return (
    <section className="card roomy">
      <div className="line">
        <h2>学习练习</h2>
        <div className="row">
          <select
            onChange={(e) => {
              S(e.target.value);
              reset(0);
            }}
          >
            <option value="">全部科目</option>
            {[...new Set(d.questions.map((q) => q.Subject))].map((v) => (
              <option key={v}>{v}</option>
            ))}
          </select>
          <select
            onChange={(e) => {
              K(e.target.value);
              reset(0);
            }}
          >
            <option value="">全部题型</option>
            {kinds.map((k) => (
              <option key={k}>{k}</option>
            ))}
          </select>
        </div>
      </div>
      {q ? (
        <>
          <small>
            {q.Subject}　{q.Kind}　{i + 1} / {list.length}
          </small>
          <Answer q={q} value={v} change={V} locked={!!r} />
          {r && (
            <div className="note">
              {q.Kind === "问答题"
                ? "请对照参考答案自评"
                : r.correct
                  ? "回答正确"
                  : "回答错误"}
              　参考答案：{r.answer}
              <p>{r.explain}</p>
            </div>
          )}
          <div className="line">
            <button disabled={!i} onClick={() => reset(i - 1)}>
              上一题
            </button>
            {r ? (
              <button
                className="primary"
                onClick={() => reset((i + 1) % list.length)}
              >
                {i === list.length - 1 ? "重新练习" : "下一题"}
              </button>
            ) : (
              <button
                className="primary"
                disabled={!v.trim()}
                onClick={async () => {
                  try {
                    R(await api("practice", { ID: q.ID, Answer: v }));
                    refresh();
                  } catch (e) {
                    error(e);
                  }
                }}
              >
                提交答案
              </button>
            )}
          </div>
        </>
      ) : (
        <p>暂无习题</p>
      )}
    </section>
  );
}
function Test({ r, d, run, refresh, done, error }) {
  const [i, I] = state(0),
    [answers, A] = state(r.Answers),
    [confirm, C] = state(false),
    [saving, S] = state("已保存");
  const left = () =>
    Math.max(0, Math.ceil(r.Deadline - (Date.now() + d.offset) / 1000));
  const [t, T] = state(left),
    queue = useRef(Promise.resolve());
  useEffect(() => {
    let timer = setInterval(() => {
      T(left());
      if (!left()) {
        clearInterval(timer);
        refresh().then(done).catch(error);
      }
    }, 500);
    return () => clearInterval(timer);
  }, []);
  function change(v) {
    let next = answers.slice();
    next[i] = v;
    A(next);
    S("保存中…");
    queue.current = queue.current
      .then(() => api("save", { ID: r.ID, Answers: next }))
      .then(() => S("已保存"))
      .catch(() => S("保存失败，请检查网络"));
  }
  return (
    <div className="shade test">
      <section className="dialog roomy">
        <div className="line">
          <h2>{r.Title}</h2>
          <b className="row blue">
            <Timer />
            {[Math.floor(t / 3600), Math.floor(t / 60) % 60, t % 60]
              .map((n) => ("0" + n).slice(-2))
              .join(":")}
          </b>
        </div>
        <div className="row nums">
          {answers.map((v, j) => (
            <button
              className={i === j ? "primary" : v ? "outline" : ""}
              key={j}
              onClick={() => I(j)}
            >
              {j + 1}
            </button>
          ))}
        </div>
        <small>
          {i + 1} / {answers.length}　{r.Questions[i].Kind}　·　{saving}
        </small>
        <Answer q={r.Questions[i]} value={answers[i]} change={change} />
        <div className="line">
          <button disabled={!i} onClick={() => I(i - 1)}>
            上一题
          </button>
          <div className="row">
            {i < answers.length - 1 && (
              <button className="outline" onClick={() => I(i + 1)}>
                下一题
              </button>
            )}
            <button className="primary" onClick={() => C(true)}>
              交卷
            </button>
          </div>
        </div>
      </section>
      {confirm && (
        <Dialog title="确认交卷" close={() => C(false)}>
          <p>
            还有 {answers.filter((v) => !v.trim()).length}{" "}
            题未作答。交卷后不能修改答案。
          </p>
          <button
            className="primary"
            onClick={async () => {
              await queue.current;
              run("submit", { ID: r.ID, Answers: answers }, done);
            }}
          >
            确认交卷
          </button>
        </Dialog>
      )}
    </div>
  );
}
function Student(props) {
  const { d, tab, go, run, refresh } = props,
    [modal, M] = state(null),
    [search, F] = state(""),
    [exam, X] = state(0);
  const active = d.records.find((r) => !r.Finish && r.PaperID === exam);
  useEffect(() => {
    if (active) return;
    let id = setInterval(() => refresh().catch(() => {}), 15000);
    return () => clearInterval(id);
  }, [active, tab]);
  if (active)
    return (
      <Test
        {...props}
        r={active}
        done={() => {
          go(3);
          X(0);
        }}
      />
    );
  const papers = d.papers.filter((p) =>
    !tab
      ? p.End > d.now && !d.records.some((r) => r.PaperID === p.ID && r.Finish)
      : p.Title.includes(search),
  );
  const list = (
    <section className="card exams">
      <div className="line heading">
        <h2>{tab ? "考试中心" : "近期考试"}</h2>
        {!tab ? (
          <button className="blue" onClick={() => go(1)}>
            查看全部 <ArrowRight size={17} />
          </button>
        ) : (
          <input
            placeholder="搜索考试"
            value={search}
            onChange={(e) => F(e.target.value)}
          />
        )}
      </div>
      {!papers.length && <p>暂无考试</p>}
      {papers.slice(0, tab ? undefined : 3).map((p, i) => {
        const Icon = [CodeXml, Database, Network, Layers][i % 4],
          r = d.records.find((r) => r.PaperID === p.ID),
          soon = p.Begin > d.now,
          over = p.End <= d.now;
        return (
          <div className="exam row" key={p.ID}>
            <span className={"icon c" + (i % 4)}>
              <Icon />
            </span>
            <div className="grow">
              <b>{p.Title}</b>
              <em className={soon || over || r?.Finish ? "gray" : ""}>
                {r?.Finish
                  ? "已交卷"
                  : soon
                    ? "未开始"
                    : over
                      ? "已结束"
                      : "进行中"}
              </em>
              <small className="meta">
                <CalendarDays />
                {date(soon ? p.Begin : p.End)} {soon ? "开始" : "截止"}
                <i /> <Clock3 /> {p.Minutes} 分钟
                <i /> <Layers /> {p.IDs.length} 题
              </small>
            </div>
            <button
              className="outline"
              onClick={() => (r?.Finish ? M(r) : r ? X(p.ID) : M(p))}
            >
              {r?.Finish
                ? "查看成绩"
                : r
                  ? "继续考试"
                  : soon || over
                    ? "考试详情"
                    : "进入考试"}
            </button>
          </div>
        );
      })}
    </section>
  );
  return (
    <>
      {!tab ? (
        <>
          <div className="hero">
            <div>
              <h1>
                你好，{d.me.Name}！<span>👋</span>
              </h1>
              <p>坚持每天一点学习与练习，离理想的成绩更近一步。</p>
              <button className="primary" onClick={() => go(2)}>
                开始练习 <ArrowRight size={19} />
              </button>
            </div>
          </div>
          <Stats d={d} />
          <div className="cols">
            {list}
            <Calendar d={d} />
          </div>
        </>
      ) : tab === 1 ? (
        list
      ) : tab === 2 ? (
        <Practice {...props} />
      ) : (
        <section className="card">
          <h2 className="heading">我的成绩</h2>
          {!d.records.some((r) => r.Finish) && <p>暂无成绩</p>}
          {d.records
            .filter((r) => r.Finish)
            .map((r) => (
              <div className="exam row" key={r.ID}>
                <div className="grow">
                  <b>{r.Title}</b>
                  <small>{stamp(r.Finish)} 交卷</small>
                </div>
                <b className="blue">
                  {r.Pending ? "待阅卷 · 暂计 " : ""}
                  {r.Score} 分
                </b>
                <button className="outline" onClick={() => M(r)}>
                  查看详情
                </button>
              </div>
            ))}
        </section>
      )}
      {modal && (
        <Dialog title={modal.Title} close={() => M(null)}>
          {modal.Finish ? (
            <>
              <h3>
                {modal.Pending ? "待阅卷 · 暂计" : "总分"} {modal.Score} / 100
              </h3>
              {modal.Questions.map((q, i) => (
                <div className="note" key={i}>
                  <b>
                    {i + 1}. {q.Title}
                  </b>
                  <p>我的答案：{modal.Answers[i] || "未作答"}</p>
                  <p>
                    参考答案：{q.Answer}　{q.Explain}
                  </p>
                  <small>
                    {modal.Marks[i] < 0
                      ? "待阅卷"
                      : "本题得分率 " + modal.Marks[i] + "%"}
                    　{modal.Feedback[i]}
                  </small>
                </div>
              ))}
            </>
          ) : (
            <>
              <p>开放时间　{stamp(modal.Begin)}</p>
              <p>截止时间　{stamp(modal.End)}</p>
              <p>
                考试时长 {modal.Minutes} 分钟，共 {modal.IDs.length} 题，满分
                100 分。
              </p>
              <p className="note">
                仅可参加一次。到达时长上限或考试截止时间时自动交卷，以较早者为准。
              </p>
              {modal.Begin <= d.now && modal.End > d.now && (
                <button
                  className="primary"
                  onClick={() =>
                    run("start", { ID: modal.ID }, () => {
                      X(modal.ID);
                      M(null);
                    })
                  }
                >
                  开始考试
                </button>
              )}
            </>
          )}
        </Dialog>
      )}
    </>
  );
}
launch(Student, ["学习首页", "考试中心", "学习练习", "我的成绩"]);
