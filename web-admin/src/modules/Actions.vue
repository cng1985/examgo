<script setup>
import s from "@/store";
defineEmits(["cancel"]);
defineProps({ label: { default: "保存" } });
</script>
<template>
  <div class="actions">
    <el-button :disabled="s.busy" @click="$emit('cancel')">取消</el-button
    ><el-button type="primary" native-type="submit" :loading="s.busy">{{
      label
    }}</el-button>
  </div>
</template>
