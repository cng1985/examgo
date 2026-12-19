<script setup>
import { ref, computed, onUnmounted, watch } from "vue";
import { Timer } from "lucide-vue-next";
import s from "@/store";
import { api } from "@/services/api";
import Dialog from "@ui/Dialog.vue";
import Answer from "./Answer.vue";
const { r } = defineProps(["r"]);
const i = ref(0),
  answers = ref([...r.Answers]),
  confirm = ref(false),
  saving = ref("已保存");
const left = () =>
  Math.max(0, Math.ceil(r.Deadline - (Date.now() + s.data.offset) / 1000));
const t = ref(left()),
  busy = ref(false);
const clock = computed(() =>
  [Math.floor(t.value / 3600), Math.floor(t.value / 60) % 60, t.value % 60]
    .map((n) => String(n).padStart(2, "0"))
    .join(":"),
);
let queue = Promise.resolve(),
  seq = 0;
watch(
  answers,
  () => {
    const n = ++seq,
      next = answers.value.slice();
    saving.value = "保存中…";
    queue = queue
      .then(() => api("save", { ID: r.ID, Answers: next }))
      .then(() => {
        if (n === seq) saving.value = "已保存";
      })
      .catch(() => (saving.value = "保存失败，请检查网络"));
  },
  { deep: true },
);
async function submit() {
  if (busy.value) return;
  busy.value = true;
  await queue;
  await s.run("submit", { ID: r.ID, Answers: answers.value });
  busy.value = false;
}
const timer = setInterval(() => {
  t.value = left();
  if (!t.value) submit();
}, 1000);
onUnmounted(() => clearInterval(timer));
</script>
<template>
  <div class="shade test">
    <section class="dialog roomy">
      <div class="line">
        <h2>{{ r.Title }}</h2>
        <b class="row blue"><Timer />{{ clock }}</b>
      </div>
      <div class="row nums">
        <button
          v-for="(v, j) in answers"
          :key="j"
          :class="i === j ? 'primary' : v ? 'outline' : ''"
          @click="i = j"
        >
          {{ j + 1 }}
        </button>
      </div>
      <small
        >{{ i + 1 }} / {{ answers.length }}　{{ r.Questions[i].Kind }}　·　{{
          saving
        }}</small
      ><Answer :q="r.Questions[i]" v-model="answers[i]" :locked="!t || busy" />
      <div class="line">
        <button :disabled="!i" @click="i--">上一题</button>
        <div class="row">
          <button v-if="i < answers.length - 1" class="outline" @click="i++">
            下一题</button
          ><button class="primary" @click="confirm = true">交卷</button>
        </div>
      </div>
    </section>
    <Dialog v-if="confirm" title="确认交卷" @close="confirm = false"
      ><p>
        还有
        {{ answers.filter((v) => !v.trim()).length }}
        题未作答。交卷后不能修改答案。
      </p>
      <button class="primary" :disabled="busy" @click="submit">
        确认交卷
      </button></Dialog
    >
  </div>
</template>
