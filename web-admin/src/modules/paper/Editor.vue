<script setup>
import Actions from "../Actions.vue";
import { api } from "@/services/api";
import { ref, reactive, onMounted, onUnmounted } from "vue";
import { kinds } from "@ui/session";
import s from "@/store";
defineProps(["v"]);
defineEmits(["save", "cancel"]);
const auto = ref(false),
  subject = ref(""),
  counts = reactive(Object.fromEntries(kinds.map((k) => [k, 1])));
const questions = ref([]),
  controller = new AbortController();
onUnmounted(() => controller.abort());
onMounted(async () => {
  try {
    for (let page = 1; ; page++) {
      const result = await api(
        "question/search",
        { page, page_size: 100 },
        controller.signal,
      );
      questions.value.push(...result.data.filter((q) => !q.Study));
      if (page * 100 >= result.total) break;
    }
  } catch (e) {
    s.error(e);
  }
});
</script>
<template>
  <el-form
    label-position="top"
    @submit.prevent="
      $emit('save', {
        Paper: v,
        Counts: auto ? counts : null,
        Subject: subject,
      })
    "
  >
    <el-form-item label="试卷名称" required
      ><el-input required v-model.trim="v.Title"
    /></el-form-item>
    <div class="pair">
      <el-form-item
        v-for="key in ['Begin', 'End']"
        :key="key"
        :label="key === 'Begin' ? '开放时间' : '截止时间'"
        required
      >
        <el-date-picker
          type="datetime"
          :clearable="false"
          :model-value="new Date(v[key] * 1000)"
          format="YYYY-MM-DD HH:mm"
          @update:model-value="
            (date) => {
              if (date) v[key] = Math.floor(date.getTime() / 1000);
            }
          "
        />
      </el-form-item>
      <el-form-item label="限时（分钟）"
        ><el-input-number
          v-model="v.Minutes"
          :precision="0"
          :min="1"
          :max="1440"
      /></el-form-item>
      <el-form-item label="发布给全部学生"
        ><el-switch v-model="v.Published"
      /></el-form-item>
    </div>
    <el-radio-group v-model="auto"
      ><el-radio-button :value="false">手动选题</el-radio-button
      ><el-radio-button :value="true">自动组卷</el-radio-button></el-radio-group
    >

    <el-form-item label="抽题学科"
      ><el-select
        v-model="subject"
        placeholder="全部学科"
        clearable
        @clear="subject = ''"
        ><el-option
          v-for="o in s.data.subjects.map((o) => o.Name)"
          :key="o"
          :value="o" /></el-select
    ></el-form-item>
    <template v-if="auto"
      ><div class="pair">
        <el-form-item
          v-for="k in kinds"
          :key="k"
          :label="
            k +
            '（可用 ' +
            questions.filter(
              (q) => q.Kind === k && (!subject || q.Subject === subject),
            ).length +
            '）'
          "
          ><el-input-number
            v-model="counts[k]"
            :min="0"
            :max="200"
            :precision="0"
        /></el-form-item>
      </div>
      <el-alert
        :closable="false"
        title="保存时按数量随机抽题，替换原有题目。"
        type="info"
      />
    </template>
    <template v-else>
      <p>已选 {{ v.IDs.length }} 题 · 各题等权，共 100 分</p>
      <el-scrollbar max-height="220px"
        ><el-checkbox-group v-model="v.IDs" :max="200" class="choices">
          <el-checkbox
            v-for="q in questions.filter(
              (item) => !subject || item.Subject === subject,
            )"
            :key="q.ID"
            :value="q.ID"
            >{{ q.Subject }} · {{ q.Kind }} · {{ q.Title }}</el-checkbox
          >
        </el-checkbox-group></el-scrollbar
      >
    </template>
    <Actions @cancel="$emit('cancel')" />
  </el-form>
</template>
