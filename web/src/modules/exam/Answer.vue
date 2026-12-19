<script setup>
defineProps(["q", "locked"]);
const answer = defineModel();
</script>
<template>
  <h3>{{ q.Title }}</h3>
  <template v-if="['判断题', '选择题'].includes(q.Kind)"
    ><button
      v-for="(o, i) in q.Kind === '判断题' ? ['正确', '错误'] : q.Options"
      :key="o"
      class="option"
      :class="{ picked: answer === o }"
      :disabled="locked"
      @click="answer = o"
    >
      {{ String.fromCharCode(i + 65) }}.　{{ o }}
    </button></template
  >
  <textarea
    v-else
    v-model="answer"
    :disabled="locked"
    :rows="q.Kind === '问答题' ? 6 : 2"
    placeholder="请输入答案"
  />
</template>
