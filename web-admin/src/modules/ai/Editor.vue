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
    @submit.prevent="$emit('save', { Config: v, Key: v.NoKey ? '' : key })"
  >
    <el-form-item label="问答题自动阅卷"
      ><el-switch
        v-model="v.Enabled"
        active-text="启用 AI 阅卷（不影响手动出题）"
    /></el-form-item>
    <el-form-item label="OpenAI 兼容接口地址（HTTP / HTTPS，包含 /v1）" required
      ><el-input type="url" required v-model.trim="v.URL"
    /></el-form-item>
    <el-form-item label="模型名称" required
      ><el-input required v-model.trim="v.Model"
    /></el-form-item>
    <el-form-item
      ><el-checkbox v-model="v.NoKey" @change="key = ''"
        >免密服务（保存后清除已存密钥）</el-checkbox
      ></el-form-item
    >
    <el-form-item v-if="!v.NoKey" label="API Key"
      ><el-input
        type="password"
        show-password
        autocomplete="new-password"
        v-model="key"
        :placeholder="
          s.data.hasKey && v.URL === s.data.config.URL
            ? '已配置，留空保留原密钥'
            : '请输入密钥'
        "
    /></el-form-item>
    <el-alert
      v-if="/^http:/i.test(v.URL)"
      type="error"
      :closable="false"
      title="HTTP 会明文传输请求内容和密钥，仅建议在可信本地网络使用。"
    />
    <el-alert
      type="warning"
      show-icon
      :closable="false"
      title="请使用可信的模型服务"
      description="出题会发送学科、知识点或材料和出题要求。启用自动阅卷后，还会发送问答题、参考答案和学生作答。切换接口地址需重新填写密钥。"
    />
    <el-button type="primary" native-type="submit" :loading="s.busy"
      >保存</el-button
    >
  </el-form>
</template>
