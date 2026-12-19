<script setup>
import { ref, computed } from "vue";
import { ChevronLeft, ChevronRight } from "lucide-vue-next";
import s from "@/store";
import { date } from "@ui/session";
const t = new Date(),
  offset = ref(0),
  day = ref("");
const first = computed(
  () => new Date(t.getFullYear(), t.getMonth() + offset.value, 1),
);
function events(v) {
  const d = s.data;
  return [
    ...d.papers.filter((p) => date(p.End) === v).map((p) => p.Title + "截止"),
    ...d.records
      .filter((r) => r.Finish && date(r.Finish) === v)
      .map((r) => r.Title + "已交卷"),
    ...(d.practice.some((p) => date(p.At) === v) ? ["完成习题练习"] : []),
  ];
}
const days = computed(() => {
  let f = first.value;
  return Array.from(
    {
      length:
        Math.ceil(
          (f.getDay() +
            new Date(f.getFullYear(), f.getMonth() + 1, 0).getDate()) /
            7,
        ) * 7,
    },
    (_, i) => {
      let dt = new Date(f);
      dt.setDate(1 + i - f.getDay());
      let v = date(dt / 1000);
      return {
        v,
        n: dt.getDate(),
        style: {
          today: v === (day.value || date(t / 1000)),
          muted: dt.getMonth() != f.getMonth(),
          dot: events(v).length,
        },
      };
    },
  );
});
</script>
<template>
  <section class="card calendar">
    <div class="line heading">
      <h2>学习日历</h2>
      <div class="row">
        <button
          aria-label="上月"
          @click="
            offset--;
            day = '';
          "
        >
          <ChevronLeft /></button
        ><b>{{ first.getFullYear() }} 年 {{ first.getMonth() + 1 }} 月</b
        ><button
          aria-label="下月"
          @click="
            offset++;
            day = '';
          "
        >
          <ChevronRight />
        </button>
      </div>
    </div>
    <div class="days">
      <small v-for="w in '日一二三四五六'" :key="w">{{ w }}</small><button
        v-for="d in days"
        :key="d.v"
        :class="d.style"
        @click="day = day === d.v ? '' : d.v"
      >
        {{ d.n }}
      </button>
    </div>
    <small v-if="day"
      >{{ day }}　{{ events(day).join("、") || "暂无学习记录" }}</small
    >
  </section>
</template>
