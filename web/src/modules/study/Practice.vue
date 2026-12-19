<script setup>
import { ref, computed } from "vue";
import { kinds } from "@ui/session";
import s from "@/store";
import { api } from "@/services/api";
import Answer from "../exam/Answer.vue";
const subject = ref(""),
  kind = ref(""),
  i = ref(0),
  answer = ref(""),
  result = ref(null);
const list = computed(() =>
  s.data.questions.filter(
    (q) =>
      (!kind.value || q.Kind === kind.value) &&
      (!subject.value || q.Subject === subject.value),
  ),
);
const q = computed(() => list.value[i.value]);
function reset(n) {
  i.value = n;
  result.value = null;
  answer.value = "";
}
async function submit() {
  s.busy = true;
  try {
    result.value = await api("practice", {
      ID: q.value.ID,
      Answer: answer.value,
    });
    await s.refresh();
  } catch (e) {
    s.error(e);
  } finally {
    s.busy = false;
  }
}
</script>
<template>
  <section class="card roomy">
    <div class="line">
      <h2>学习练习</h2>
      <div class="row">
        <select v-model="subject" :disabled="s.busy" @change="reset(0)">
          <option value="">全部科目</option>
          <option
            v-for="o in new Set(s.data.questions.map((q) => q.Subject))"
            :key="o"
          >
            {{ o }}
          </option></select
        ><select v-model="kind" :disabled="s.busy" @change="reset(0)">
          <option value="">全部题型</option>
          <option v-for="k in kinds" :key="k">{{ k }}</option>
        </select>
      </div>
    </div>
    <template v-if="q"
      ><small
        >{{ q.Subject }}　{{ q.Kind }}　{{ i + 1 }} / {{ list.length }}</small
      ><Answer :q="q" v-model="answer" :locked="result || s.busy" />
      <div v-if="result" class="note">
        {{
          q.Kind === "问答题"
            ? "请对照参考答案自评"
            : result.correct
              ? "回答正确"
              : "回答错误"
        }}　参考答案：{{ result.answer }}
        <p>{{ result.explain }}</p>
      </div>
      <div class="line">
        <button :disabled="!i || s.busy" @click="reset(i - 1)">上一题</button
        ><button
          v-if="result"
          class="primary"
          @click="reset((i + 1) % list.length)"
        >
          {{ i === list.length - 1 ? "重新练习" : "下一题" }}</button
        ><button
          v-else
          class="primary"
          :disabled="!answer.trim() || s.busy"
          @click="submit"
        >
          提交答案
        </button>
      </div></template
    >
    <p v-else>暂无习题</p>
  </section>
</template>
