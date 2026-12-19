import React, { useState as state } from "react";
import { launch, Dialog, kinds, stamp } from "../shared";
import { Plus, RefreshCw } from "lucide-react";
const tabs = ["试卷管理", "题库管理", "学生管理", "阅卷中心", "AI 配置"];
function Editor({ d, tab, initial, run, close }) {
  const [v, V] = state(initial),
    [password, P] = state(""),
    [auto, A] = state(false),
    [counts, C] = state(Object.fromEntries(kinds.map((k) => [k, 1]))),
    [subject, S] = state("");
  const update = (obj) => V({ ...v, ...obj });
  function field(label, k, type = "text", extra = {}) {
    return (
      <label>
        {label}
        <input
          required
          type={type}
          value={v[k] ?? ""}
          onChange={(e) =>
            update({
              [k]: type === "number" ? e.target.valueAsNumber : e.target.value,
            })
          }
          {...extra}
        />
      </label>
    );
  }
  function select(label, k, list) {
    return (
      <label>
        {label}
        <select
          required
          value={v[k]}
          onChange={(e) =>
            update({
              [k]: e.target.value,
              ...(k === "Kind" ? { Answer: "", Options: [] } : {}),
            })
          }
        >
          <option value="">请选择</option>
          {list.map((s, i) => (
            <option key={i}>{s}</option>
          ))}
        </select>
      </label>
    );
  }
  function toggle(label, k) {
    return (
      <label className="check">
        <input
          type="checkbox"
          checked={!!v[k]}
          onChange={(e) => update({ [k]: e.target.checked })}
        />
        {label}
      </label>
    );
  }
  function time(label, k) {
    return (
      <label>
        {label}
        <input
          type="datetime-local"
          required
          value={stamp(v[k]).replace(" ", "T")}
          onChange={(e) => update({ [k]: Date.parse(e.target.value) / 1000 })}
        />
      </label>
    );
  }
  return (
    <form
      className="form"
      onSubmit={(e) => {
        e.preventDefault();
        run(
          ["paper", "question", "user", "mark", "config"][tab],
          [
            { Paper: v, Counts: auto ? counts : null, Subject: subject },
            { Question: v },
            { User: v, Password: password },
            { ID: v.ID, Marks: v.Marks },
            { Config: v, Key: password },
          ][tab],
          close,
        );
      }}
    >
      {tab === 0 ? (
        <>
          {field("试卷名称", "Title")}
          <div className="pair">
            {time("开放时间", "Begin")}
            {time("截止时间", "End")}
          </div>
          {field("限时（分钟）", "Minutes", "number", { min: 1, max: 1440 })}
          {toggle("发布给全部学生", "Published")}
          <div className="row">
            {["手动选题", "自动组卷"].map((s, i) => (
              <button
                type="button"
                key={s}
                className={auto === !!i ? "primary" : "outline"}
                onClick={() => A(!!i)}
              >
                {s}
              </button>
            ))}
          </div>
          {auto ? (
            <>
              <label>
                抽题科目
                <select value={subject} onChange={(e) => S(e.target.value)}>
                  <option value="">全部科目</option>
                  {[...new Set(d.questions.map((q) => q.Subject))].map((s) => (
                    <option key={s}>{s}</option>
                  ))}
                </select>
              </label>
              <div className="pair">
                {kinds.map((k) => (
                  <label key={k}>
                    {k}（可用{" "}
                    {
                      d.questions.filter(
                        (q) =>
                          !q.Study &&
                          q.Kind === k &&
                          (!subject || q.Subject === subject),
                      ).length
                    }
                    ）
                    <input
                      required
                      type="number"
                      min="0"
                      value={counts[k]}
                      onChange={(e) =>
                        C({ ...counts, [k]: e.target.valueAsNumber })
                      }
                    />
                  </label>
                ))}
              </div>
              <small>保存时按数量随机抽题，替换原有题目。</small>
            </>
          ) : (
            <>
              <small>已选 {v.IDs.length} 题 · 各题等权，共 100 分</small>
              <div className="choices">
                {d.questions
                  .filter((q) => !q.Study)
                  .map((q) => (
                    <label key={q.ID} className="check">
                      <input
                        type="checkbox"
                        checked={v.IDs.includes(q.ID)}
                        onChange={(e) =>
                          update({
                            IDs: e.target.checked
                              ? [...v.IDs, q.ID]
                              : v.IDs.filter((id) => id !== q.ID),
                          })
                        }
                      />
                      {q.Subject} · {q.Kind} · {q.Title}
                    </label>
                  ))}
              </div>
            </>
          )}
        </>
      ) : tab === 1 ? (
        <>
          {toggle("用于学习练习（不参与考试组卷）", "Study")}
          {field("科目", "Subject")}
          {select("题型", "Kind", kinds)}
          {field("题目", "Title")}
          {v.Kind === "选择题" && (
            <label>
              选项（每行一个）
              <textarea
                required
                rows="4"
                value={v.Options?.join("\n") || ""}
                onChange={(e) =>
                  update({ Options: e.target.value.split("\n"), Answer: "" })
                }
              />
            </label>
          )}
          {["选择题", "判断题"].includes(v.Kind)
            ? select(
                "正确答案",
                "Answer",
                v.Kind === "选择题" ? v.Options || [] : ["正确", "错误"],
              )
            : field("参考答案", "Answer")}
          {field("解析", "Explain", "text", { required: false })}
        </>
      ) : tab === 2 ? (
        <>
          {field("学生姓名", "Name")}
          {field("登录账号", "Login")}
          {field("班级", "Class")}
          <label>
            {v.ID ? "重置密码（留空不变）" : "初始密码"}
            <input
              type="password"
              minLength={8}
              required={!v.ID}
              value={password}
              onChange={(e) => P(e.target.value)}
            />
          </label>
          {toggle("停用账号", "Disabled")}
        </>
      ) : tab === 3 ? (
        <>
          <b>
            {v.Title} · {d.users.find((u) => u.ID === v.UID)?.Name}
          </b>
          <small>按百分制逐题评分，最终得分取平均值。</small>
          {v.Questions.map((q, i) => (
            <div className="note" key={i}>
              <b>
                {i + 1}. {q.Title}
              </b>
              <p>学生答案：{v.Answers[i] || "未作答"}</p>
              <p>参考答案：{q.Answer}</p>
              <small>{v.Feedback[i]}</small>
              <input
                aria-label="得分"
                placeholder="待评分"
                type="number"
                required
                min="0"
                max="100"
                value={v.Marks[i] < 0 ? "" : v.Marks[i]}
                onChange={(e) =>
                  update({
                    Marks: v.Marks.map((m, j) =>
                      j === i
                        ? e.target.value === ""
                          ? -1
                          : +e.target.value
                        : m,
                    ),
                  })
                }
              />
            </div>
          ))}
        </>
      ) : (
        <>
          {toggle("启用问答题自动阅卷", "Enabled")}
          {field("OpenAI 兼容接口地址（包含 /v1）", "URL", "url")}
          {field("模型名称", "Model")}
          <label>
            API Key
            <input
              type="password"
              placeholder={d.hasKey ? "已配置，留空保留原密钥" : "请输入密钥"}
              value={password}
              onChange={(e) => P(e.target.value)}
            />
          </label>
          <small>
            启用后，问答题题干、参考答案及学生作答将发送到配置的模型服务。请使用可信服务。失败的答卷保留待阅状态，可重试或人工评分。
          </small>
        </>
      )}
      <button className="primary">保存{tab === 3 ? "评分" : ""}</button>
    </form>
  );
}
function Admin({ d, tab, run, refresh }) {
  const [edit, E] = state(null),
    [search, F] = state(""),
    [msg, M] = state("");
  const rows = [d.papers, d.questions, d.users, d.records][tab];
  const defaults = [
    {
      Minutes: 60,
      Begin: d.now,
      End: d.now + 86400 * 7,
      Published: true,
      IDs: [],
    },
    { Kind: kinds[0], Options: [] },
    {},
  ];
  const label = ["试卷", "习题", "学生", "评分"][tab];
  const saved = () => {
    E(null);
    M("保存成功");
    setTimeout(() => M(""), 2200);
  };
  return (
    <section className="card admin" key={tab}>
      <div className="heading line">
        <h2>{tabs[tab]}</h2>
        <div className="row">
          {msg && <em>{msg}</em>}
          {rows && (
            <input
              placeholder="搜索名称或内容"
              value={search}
              onChange={(e) => F(e.target.value)}
            />
          )}
          {tab < 3 ? (
            <button className="primary" onClick={() => E(defaults[tab])}>
              <Plus size={16} />
              新增{label}
            </button>
          ) : (
            tab === 3 && (
              <button onClick={() => refresh()}>
                <RefreshCw size={16} />
                刷新
              </button>
            )
          )}
        </div>
      </div>
      {tab === 4 ? (
        <Editor d={d} tab={tab} initial={d.config} run={run} close={saved} />
      ) : (
        <>
          {!rows.length && <p>暂无数据</p>}
          {rows.map((r) => {
            let name =
              tab === 3
                ? d.users.find((u) => u.ID === r.UID)?.Name + " · " + r.Title
                : r.Name || r.Title;
            if (
              ![name, r.Subject, r.Login, r.Class, r.Kind]
                .join(" ")
                .includes(search)
            )
              return null;
            return (
              <div className="exam row" key={r.ID}>
                <div className="grow">
                  <b>{name}</b>
                  <small>
                    {tab === 0
                      ? (r.Published ? "已发布" : "草稿") +
                        " · " +
                        r.IDs.length +
                        " 题 · " +
                        r.Minutes +
                        " 分钟 · " +
                        stamp(r.End) +
                        " 截止"
                      : tab === 1
                        ? r.Subject +
                          " · " +
                          r.Kind +
                          (r.Study ? " · 练习题" : " · 考试题")
                        : tab === 2
                          ? r.Login +
                            " · " +
                            r.Class +
                            " · " +
                            (r.Disabled ? "已停用" : "正常")
                          : stamp(r.Finish) +
                            " · " +
                            (r.Pending ? "待阅卷" : "已评分") +
                            " · " +
                            r.Score +
                            " 分"}
                  </small>
                </div>
                {tab === 3 && r.Pending && (
                  <button
                    className="blue"
                    onClick={() =>
                      run("ai", { ID: r.ID }, () => M("已请求 AI，请稍后刷新"))
                    }
                  >
                    AI 阅卷
                  </button>
                )}
                <button className="outline" onClick={() => E(r)}>
                  {tab === 3 ? "查看评分" : "编辑"}
                </button>
                {tab < 2 && (
                  <button
                    className="red"
                    onClick={() => {
                      if (confirm("确认删除「" + name + "」？"))
                        run(tab ? "deleteQuestion" : "deletePaper", {
                          ID: r.ID,
                        });
                    }}
                  >
                    删除
                  </button>
                )}
              </div>
            );
          })}
        </>
      )}
      {edit && (
        <Dialog
          title={(edit.ID ? "编辑" : "新增") + label}
          close={() => E(null)}
        >
          <Editor {...{ d, tab, run }} initial={edit} close={saved} />
        </Dialog>
      )}
    </section>
  );
}
launch((p) => <Admin key={p.tab} {...p} />, tabs, true);
