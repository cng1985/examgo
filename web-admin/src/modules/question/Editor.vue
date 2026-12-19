<script setup>
import { kinds } from "@ui/session";
import Fields from "./Fields.vue";
import s from "@/store";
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
      <el-form-item label="学科" required
        ><el-select v-model="v.Subject" filterable placeholder="选择学科"
          ><el-option
            v-for="o in s.data.subjects"
            :key="o.ID"
            :value="o.Name" /></el-select
      ></el-form-item>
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
    <Fields :v="v" /> <Actions @cancel="$emit('cancel')" />
  </el-form>
</template>
