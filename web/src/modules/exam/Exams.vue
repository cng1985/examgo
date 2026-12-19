<script setup>
import { computed, ref, onUnmounted, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ArrowRight,
  CalendarDays,
  Layers,
  Clock3,
  CodeXml,
  Database,
  Network,
} from "lucide-vue-next";
import { date, stamp } from "@ui/session";
import Dialog from "@ui/Dialog.vue";
import Dashboard from "../home/Dashboard.vue";
import Calendar from "../home/Calendar.vue";
import Test from "./Test.vue";
import s from "@/store";
const route = useRoute(),
  router = useRouter(),
  modal = ref(null),
  search = ref(""),
  exam = ref(0);
const home = computed(() => route.path === "/"),
  d = computed(() => s.data);
const record = (p) => d.value.records.find((r) => r.PaperID === p.ID);
const active = computed(() =>
  d.value.records.find((r) => !r.Finish && r.PaperID === exam.value),
);
watch(active, (current, previous) => {
  if (previous && !current) {
    exam.value = 0;
    router.push("/scores");
  }
});
const papers = computed(() =>
  d.value.papers
    .filter((p) =>
      home.value
        ? p.End > d.value.now && !record(p)?.Finish
        : p.Title.includes(search.value),
    )
    .slice(0, home.value ? 3 : undefined)
    .map((p) => ({
      ...p,
      r: record(p),
      soon: p.Begin > d.value.now,
      over: p.End <= d.value.now,
    })),
);
const timer = setInterval(() => {
  if (!active.value && !s.busy) s.refresh().catch(s.error);
}, 15000);
onUnmounted(() => clearInterval(timer));
watch(
  () => route.path,
  () => {
    modal.value = null;
    search.value = "";
  },
);
function open(p) {
  if (p.r && !p.r.Finish) exam.value = p.ID;
  else modal.value = p.r || p;
}
function start() {
  const ID = modal.value.ID;
  s.run("start", { ID }, () => {
    exam.value = ID;
    modal.value = null;
  });
}
</script>
<template>
  <Test v-if="active" :r="active" />
  <section v-else-if="route.path === '/scores'" class="card">
    <h2 class="heading">我的成绩</h2>
    <p v-if="!d.records.some((r) => r.Finish)">暂无成绩</p>
    <div
      v-for="r in d.records.filter((r) => r.Finish)"
      :key="r.ID"
      class="exam row"
    >
      <div class="grow">
        <b>{{ r.Title }}</b><small>{{ stamp(r.Finish) }} 交卷</small>
      </div>
      <b class="blue">{{ r.Pending ? "待阅卷 · 暂计 " : "" }}{{ r.Score }} 分</b
      ><button class="outline" @click="modal = r">查看详情</button>
    </div>
  </section>
  <template v-else
    ><Dashboard v-if="home" />
    <div :class="{ cols: home }">
      <section class="card exams">
        <div class="line heading">
          <h2>{{ home ? "近期考试" : "考试中心" }}</h2>
          <button v-if="home" class="blue" @click="router.push('/exams')">
            查看全部 <ArrowRight :size="17" /></button
          ><input v-else placeholder="搜索考试" v-model="search" />
        </div>
        <p v-if="!papers.length">暂无考试</p>
        <div v-for="(p, i) in papers" :key="p.ID" class="exam row">
          <span :class="'icon c' + (i % 4)"
            ><component :is="[CodeXml, Database, Network, Layers][i % 4]"
          /></span>
          <div class="grow">
            <b>{{ p.Title }}</b><em
              :class="{ gray: p.soon || p.over || p.r?.Finish }"
              >{{
                p.r?.Finish
                  ? "已交卷"
                  : p.soon
                    ? "未开始"
                    : p.over
                      ? "已结束"
                      : "进行中"
              }}</em
            ><small class="meta"
              ><CalendarDays />{{ date(p.soon ? p.Begin : p.End) }}
              {{ p.soon ? "开始" : "截止" }}<i /><Clock3 />{{
                p.Minutes
              }}
              分钟<i /><Layers />{{ p.IDs.length }} 题</small
            >
          </div>
          <button class="outline" @click="open(p)">
            {{
              p.r?.Finish
                ? "查看成绩"
                : p.r
                  ? "继续考试"
                  : p.soon || p.over
                    ? "考试详情"
                    : "进入考试"
            }}
          </button>
        </div>
      </section>
      <Calendar v-if="home" /></div
  ></template>
  <Dialog v-if="modal" :title="modal.Title" @close="modal = null">
    <template v-if="modal.Finish"
      ><h3>
        {{ modal.Pending ? "待阅卷 · 暂计" : "总分" }} {{ modal.Score }} / 100
      </h3>
      <div class="note" v-for="(q, i) in modal.Questions" :key="i">
        <b>{{ i + 1 }}. {{ q.Title }}</b>
        <p>我的答案：{{ modal.Answers[i] || "未作答" }}</p>
        <p>参考答案：{{ q.Answer }}　{{ q.Explain }}</p>
        <small
          >{{
            modal.Marks[i] < 0
              ? "待阅卷"
              : "本题得分率 " + modal.Marks[i] + "%"
          }}　{{ modal.Feedback[i] }}</small
        >
      </div></template
    >
    <template v-else
      ><p>开放时间　{{ stamp(modal.Begin) }}</p>
      <p>截止时间　{{ stamp(modal.End) }}</p>
      <p>
        考试时长 {{ modal.Minutes }} 分钟，共 {{ modal.IDs.length }} 题，满分
        100 分。
      </p>
      <p class="note">
        仅可参加一次。到达时长上限或考试截止时间时自动交卷，以较早者为准。
      </p>
      <button
        v-if="!modal.soon && !modal.over"
        class="primary"
        :disabled="s.busy"
        @click="start"
      >
        开始考试
      </button></template
    ></Dialog
  >
</template>
