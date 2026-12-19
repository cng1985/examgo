<script setup>
import { computed } from "vue";
import {
  ClipboardList,
  CopyCheck,
  Target,
  Medal,
  ArrowRight,
} from "lucide-vue-next";
import s from "@/store";
import { date } from "@ui/session";
const stats = computed(() => {
  const { practice, records } = s.data,
    rs = records.filter((r) => r.Finish),
    graded = rs.filter((r) => !r.Pending);
  const days = new Set([
    ...practice.map((p) => date(p.At)),
    ...rs.map((r) => date(r.Finish)),
  ]);
  let t = new Date(),
    n = 0;
  while (days.has(date(t / 1000))) {
    n++;
    t.setDate(t.getDate() - 1);
  }
  return [
    [ClipboardList, "已参加考试", rs.length, "次"],
    [CopyCheck, "完成练习", practice.length, "题"],
    [
      Target,
      "考试平均分",
      graded.length
        ? Math.round(graded.reduce((a, r) => a + r.Score, 0) / graded.length)
        : "—",
      "分",
    ],
    [Medal, "连续学习", n, "天"],
  ];
});
</script>
<template>
  <div class="hero">
    <div>
      <h1>你好，{{ s.data.me.Name }}！<span>👋</span></h1>
      <p>坚持每天一点学习与练习，离理想的成绩更近一步。</p>
      <button class="primary" @click="$router.push('/practice')">
        开始练习 <ArrowRight :size="19" />
      </button>
    </div>
  </div>
  <div class="stats">
    <div
      class="card row"
      v-for="([icon, label, n, unit], i) in stats"
      :key="label"
    >
      <span :class="'icon c' + i"><component :is="icon" /></span>
      <div>
        {{ label }}
        <div class="num">
          <strong>{{ n }}</strong> {{ unit }}
        </div>
      </div>
    </div>
  </div>
</template>
