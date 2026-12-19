<script setup>
import { ref, computed, onMounted, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  Bell,
  ChevronDown,
  ArrowRight,
  Settings2,
  LogOut,
} from "lucide-vue-next";
import Brand from "./Brand.vue";
import Avatar from "./Avatar.vue";
import s from "@/store";
import { api } from "@/services/api";
function login(event) {
  s.run("login", Object.fromEntries(new FormData(event.target)));
}
const props = defineProps({ admin: Boolean, routes: Array });
const route = useRoute(),
  router = useRouter(),
  menu = ref(""),
  ready = ref(false);
const other = props.admin ? "/" : "/admin/";
const d = computed(() => s.data);
const notices = computed(() =>
  d.value.papers.filter(
    (p) =>
      p.End > d.value.now && !d.value.records.some((r) => r.PaperID === p.ID),
  ),
);
watch(
  () => route.path,
  () => (menu.value = ""),
);
onMounted(async () => {
  try {
    s.demo = (await api("info")).demo;
    try {
      await s.refresh();
    } catch (e) {
      if (e.code !== 401) throw e;
      if (!props.admin && s.demo && !sessionStorage.loggedOut)
        await s.run("login", { Login: "student", Password: "student123" });
    }
  } catch (e) {
    s.error(e);
  } finally {
    ready.value = true;
  }
});
</script>
<template>
  <div v-if="s.message" role="alert" class="toast">{{ s.message }}</div>
  <div v-if="ready && !d" class="login">
    <form class="card" @submit.prevent="login">
      <Brand />
      <h2>{{ admin ? "考试管理端" : "学生端" }}登录</h2>
      <label
        >账号<input
          name="Login"
          required
          :value="s.demo ? (admin ? 'admin' : 'student') : ''" /></label
      ><label>密码<input name="Password" required type="password" /></label
      ><small v-if="s.demo"
        >演示账号
        {{ admin ? "admin / admin123" : "student / student123" }}</small
      ><button :disabled="s.busy" class="primary">登录</button
      ><a :href="other"
        >{{ admin ? "返回学生端" : "进入管理端" }} <ArrowRight :size="16"
      /></a>
    </form>
  </div>
  <template v-if="d"
    ><header>
      <div class="wrap">
        <Brand /><b v-if="admin" class="adminLabel">管理端</b>
        <nav>
          <button
            v-for="r in routes"
            :key="r.path"
            :class="{ active: route.path === r.path }"
            @click="router.push(r.path)"
          >
            {{ r.name }}
          </button>
        </nav>
        <div class="profile">
          <button
            v-if="!admin"
            class="bell"
            aria-label="通知"
            @click="menu = 'bell'"
          >
            <Bell :size="22" /><i v-if="notices.length" /></button
          ><button @click="menu = 'user'">
            <Avatar />{{ d.me.Name }}<ChevronDown :size="16" />
          </button>
        </div>
        <template v-if="menu"
          ><div class="cover" @click="menu = ''" />
          <div class="pop card">
            <template v-if="menu === 'bell'"
              ><b>考试提醒</b
              ><button
                v-for="p in notices"
                :key="p.ID"
                @click="
                  menu = '';
                  router.push('/exams');
                "
              >
                {{ p.Title }} ·
                {{ p.Begin > d.now ? "即将开始" : "可参加" }}</button
              ><small v-if="!notices.length">暂无新通知</small></template
            ><template v-else
              ><small>{{ d.me.Class }} · {{ d.me.Login }}</small
              ><a :href="other"
                ><Settings2 />{{ admin ? "学生端" : "考试管理端" }}</a
              ><button
                @click="
                  menu = '';
                  s.run('logout');
                "
              >
                <LogOut />退出登录
              </button></template
            >
          </div></template
        >
      </div>
    </header>
    <main class="wrap"><slot /></main
  ></template>
</template>
