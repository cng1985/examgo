<script setup>
defineProps(["v"]);
</script>
<template>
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
</template>
