<script setup>
import {
  Document,
  Collection,
  User,
  Checked,
  Setting,
} from "@element-plus/icons-vue";
import Brand from "@ui/Brand.vue";
import routes from "@/router/routes";
const icons = {
  paper: Document,
  question: Collection,
  user: User,
  mark: Checked,
  config: Setting,
};
defineEmits(["navigate"]);
</script>
<template>
  <div class="logo"><Brand /></div>
  <div class="section-name">考试管理端</div>
  <el-menu router :default-active="$route.path" @select="$emit('navigate')">
    <el-menu-item v-for="r in routes" :key="r.path" :index="r.path">
      <el-icon><component :is="icons[r.meta.op]" /></el-icon>{{ r.name }}
    </el-menu-item>
  </el-menu>
</template>
