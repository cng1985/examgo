<script setup>
import { onMounted, reactive, ref, watch } from "vue";
import { ElMessage } from "element-plus";
import {
  User,
  Lock,
  ArrowDown,
  Expand,
  SwitchButton,
  School,
} from "@element-plus/icons-vue";
import Brand from "@ui/Brand.vue";
import Navigation from "./Navigation.vue";
import s from "@/store";
import { api } from "@/services/api";
const ready = ref(false),
  drawer = ref(false),
  credentials = reactive({ Login: "", Password: "" });
watch(
  () => s.message,
  (msg) => {
    if (msg) {
      ElMessage.error(msg);
      s.message = "";
    }
  },
);
onMounted(async () => {
  try {
    s.demo = (await api("info")).demo;
    if (s.demo) credentials.Login = "admin";
    await s.refresh();
  } catch (e) {
    if (e.code !== 401) s.error(e);
  } finally {
    ready.value = true;
  }
});
function login() {
  if (!credentials.Login.trim() || !credentials.Password)
    return ElMessage.warning("请输入账号和密码");
  s.run("login", credentials, () => (credentials.Password = ""));
}
</script>
<template>
  <div v-if="!ready" class="loading-page" v-loading="true" />
  <main class="login" v-else-if="!s.data">
    <el-card shadow="never" class="login-card">
      <div class="cover-art" :style="{ '--art': 'url(/books.png)' }" />
      <div class="login-body">
        <Brand />
        <h1>考试管理端登录</h1>
        <el-form size="large" label-position="top" @submit.prevent="login">
          <el-form-item label="账号"
            ><el-input
              v-model.trim="credentials.Login"
              :prefix-icon="User"
              autocomplete="username"
              placeholder="请输入管理员账号"
          /></el-form-item>
          <el-form-item label="密码"
            ><el-input
              v-model="credentials.Password"
              :prefix-icon="Lock"
              autocomplete="current-password"
              placeholder="请输入密码"
              type="password"
              show-password
          /></el-form-item>
          <el-button type="primary" native-type="submit" :loading="s.busy"
            >登录</el-button
          >
        </el-form>
        <footer>
          <span v-if="s.demo">演示账号 admin / admin123</span
          ><el-link href="/" type="primary">返回学生端</el-link>
        </footer>
      </div>
    </el-card>
  </main>
  <el-container v-else class="workspace">
    <el-aside width="224px"><Navigation /></el-aside>
    <el-drawer
      v-model="drawer"
      direction="ltr"
      :with-header="false"
      size="230px"
      ><Navigation @navigate="drawer = false"
    /></el-drawer>
    <el-container direction="vertical">
      <el-header>
        <el-button
          class="mobile-menu"
          aria-label="菜单"
          text
          :icon="Expand"
          @click="drawer = true"
        />
        <el-breadcrumb separator="/"
          ><el-breadcrumb-item>管理后台</el-breadcrumb-item
          ><el-breadcrumb-item>{{
            $route.name
          }}</el-breadcrumb-item></el-breadcrumb
        >
        <el-link href="/" :icon="School" :underline="false">学生端</el-link>
        <el-divider direction="vertical" />
        <el-dropdown trigger="click" @command="s.run('logout')">
          <el-button text
            ><el-avatar :size="30">{{ s.data.me.Name.slice(0, 1) }}</el-avatar
            >{{ s.data.me.Name }}<el-icon><ArrowDown /></el-icon
          ></el-button>
          <template #dropdown
            ><el-dropdown-menu
              ><el-dropdown-item command="logout" :icon="SwitchButton"
                >退出登录</el-dropdown-item
              ></el-dropdown-menu
            ></template
          >
        </el-dropdown>
      </el-header>
      <el-main><slot /></el-main>
    </el-container>
  </el-container>
</template>
