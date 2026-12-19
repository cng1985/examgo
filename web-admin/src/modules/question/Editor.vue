<script setup>
import { kinds } from "@ui/session";
import Actions from "../Actions.vue";
defineProps(["v"]);
defineEmits(["save", "cancel"]);
</script>
<template>
  <el-form
    label-position="top"
    @submit.prevent="$emit('save', { Question: v })"
  >
    <el-form-item
      ><el-checkbox v-model="v.Study"
        >用于学习练习（不参与考试组卷）</el-checkbox
      ></el-form-item
    >
    <div class="pair">
      <el-form-item label="科目" required
        ><el-input required v-model.trim="v.Subject"
      /></el-form-item>
      <el-form-item label="题型"
        ><el-select
          v-model="v.Kind"
          @change="
            v.Answer = '';
            v.Options = [];
          "
          ><el-option v-for="k in kinds" :key="k" :value="k" /></el-select
      ></el-form-item>
    </div>
    <el-form-item label="题目" required
      ><el-input type="textarea" required v-model="v.Title"
    /></el-form-item>
    <el-form-item label="选项（每行一个）" v-if="v.Kind === '选择题'" required
      ><el-input
        type="textarea"
        required
        :rows="4"
        :model-value="v.Options?.join('\n')"
        @input="
          v.Options = $event.split('\n');
          v.Answer = '';
        "
    /></el-form-item>
    <el-form-item
      label="正确答案"
      required
      v-if="['选择题', '判断题'].includes(v.Kind)"
      ><el-select v-model="v.Answer"
        ><el-option
          v-for="(o, i) in v.Kind === '选择题' ? v.Options : ['正确', '错误']"
          :key="i"
          :value="o"
          :disabled="!o.trim()" /></el-select
    ></el-form-item>
    <el-form-item v-else label="参考答案" required
      ><el-input type="textarea" required v-model="v.Answer"
    /></el-form-item>
    <el-form-item label="解析"
      ><el-input type="textarea" v-model="v.Explain"
    /></el-form-item>
    <Actions @cancel="$emit('cancel')" />
  </el-form>
</template>
