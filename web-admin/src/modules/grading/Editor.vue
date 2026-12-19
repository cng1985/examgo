<script setup>
import Actions from "../Actions.vue";
import { ElMessage } from "element-plus";
const { v } = defineProps(["v"]);
const emit = defineEmits(["save", "cancel"]);
function submit() {
  if (v.Marks.some((m) => !Number.isInteger(m) || m < 0 || m > 100))
    return ElMessage.warning("请为每道题填写 0 至 100 的整数分数");
  emit("save", { ID: v.ID, Marks: v.Marks });
}
</script>
<template>
  <el-form label-position="top" @submit.prevent="submit">
    <h3>{{ v.Title }} · {{ v.Student }}</h3>
    <p>按百分制逐题评分，最终得分取平均值。</p>
    <div class="review" v-for="(q, i) in v.Questions" :key="i">
      <b>{{ i + 1 }}. {{ q.Title }}</b>
      <p>学生答案：{{ v.Answers[i] || "未作答" }}</p>
      <p>参考答案：{{ q.Answer }}</p>
      <el-alert
        v-if="v.Feedback[i]"
        :title="v.Feedback[i]"
        :closable="false"
        type="info"
      />
      <el-input-number
        aria-label="得分"
        placeholder="待评分"
        controls-position="right"
        :model-value="v.Marks[i] < 0 ? null : v.Marks[i]"
        @update:model-value="v.Marks[i] = $event ?? -1"
        :min="0"
        :max="100"
        :precision="0"
      />
      分
    </div>
    <Actions label="保存评分" @cancel="emit('cancel')" />
  </el-form>
</template>
