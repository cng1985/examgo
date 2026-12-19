<script setup>
import { ref, watch } from "vue";
import s from "@/store";
defineEmits(["save"]);
const v = ref({ ...s.data.config }),
  key = ref("");
watch(
  () => s.data.config,
  () => (key.value = ""),
);
</script>
<template>
  <el-form
    class="settings"
    label-position="top"
    @submit.prevent="$emit('save', { Config: v, Key: key })"
  >
    <el-form-item label="问答题自动阅卷"
      ><el-switch v-model="v.Enabled" active-text="启用 AI 阅卷"
    /></el-form-item>
    <el-form-item label="OpenAI 兼容接口地址（包含 /v1）" required
      ><el-input type="url" required v-model.trim="v.URL"
    /></el-form-item>
    <el-form-item label="模型名称" required
      ><el-input required v-model.trim="v.Model"
    /></el-form-item>
    <el-form-item label="API Key"
      ><el-input
        type="password"
        show-password
        autocomplete="new-password"
        v-model="key"
        :placeholder="s.data.hasKey ? '已配置，留空保留原密钥' : '请输入密钥'"
    /></el-form-item>
    <el-alert
      type="warning"
      show-icon
      :closable="false"
      title="请使用可信的模型服务"
      description="启用后，问答题题干、参考答案及学生作答将发送到配置的模型服务。失败的答卷保留待阅状态，可重试或人工评分。"
    />
    <el-button type="primary" native-type="submit" :loading="s.busy"
      >保存</el-button
    >
  </el-form>
</template>
