<script setup>
import { ref } from "vue";
import Actions from "../Actions.vue";
defineProps(["v"]);
defineEmits(["save", "cancel"]);
const password = ref("");
</script>
<template>
  <el-form
    label-position="top"
    @submit.prevent="$emit('save', { User: v, Password: password })"
  >
    <el-form-item label="学生姓名" required
      ><el-input v-model.trim="v.Name" required
    /></el-form-item>
    <el-form-item label="登录账号" required
      ><el-input v-model.trim="v.Login" required maxlength="191"
    /></el-form-item>
    <el-form-item label="班级" required
      ><el-input v-model.trim="v.Class" required
    /></el-form-item>
    <el-form-item
      :label="v.ID ? '重置密码（留空不变）' : '初始密码'"
      :required="!v.ID"
      ><el-input
        type="password"
        autocomplete="new-password"
        show-password
        v-model="password"
        minlength="8"
        :required="!v.ID"
    /></el-form-item>
    <el-form-item label="停用账号"
      ><el-switch v-model="v.Disabled"
    /></el-form-item>
    <Actions @cancel="$emit('cancel')" />
  </el-form>
</template>
