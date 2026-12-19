<script setup>
import { computed, ref, reactive, onUnmounted } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { MagicStick } from "@element-plus/icons-vue";
import { kinds } from "@ui/session";
import { api } from "@/services/api";
import s from "@/store";
import Fields from "./Fields.vue";
const props = defineProps(["subject", "kind"]);
const emit = defineEmits(["close", "added"]);
const request = reactive({
  Subject: props.subject || s.data.subjects[0]?.Name,
  Topic: "",
  Difficulty: "中等",
  Study: false,
  Counts: Object.fromEntries(
    kinds.map((k) => [k, props.kind ? (k === props.kind ? 3 : 0) : 1]),
  ),
});
const total = computed(() =>
  Object.values(request.Counts).reduce((n, v) => n + (v || 0), 0),
);
const ready = computed(() => s.data.hasKey || s.data.config.NoKey);
const loading = ref(false),
  preview = ref(false),
  drafts = ref([]),
  active = ref(0);
const chosen = computed(() =>
  drafts.value.filter((d) => d.checked).map((d) => d.question),
);
let controller;
onUnmounted(() => controller?.abort());
async function generate() {
  if (loading.value || !request.Topic.trim()) return;
  if (drafts.value.length) {
    try {
      await ElMessageBox.confirm(
        "生成成功后将替换当前预览，是否继续？",
        "重新生成",
      );
    } catch {
      return;
    }
  }
  controller = new AbortController();
  loading.value = true;
  try {
    const result = await api("question/generate", request, controller.signal);
    drafts.value = result.Questions.map((question) => ({
      question,
      checked: true,
    }));
    active.value = 0;
    preview.value = true;
  } catch (e) {
    s.error(e);
  } finally {
    loading.value = false;
  }
}
async function close() {
  if (s.busy) return;
  if (drafts.value.length) {
    try {
      await ElMessageBox.confirm(
        "尚未入库的题目将丢失。确定关闭？",
        "放弃出题",
        { confirmButtonText: "放弃", cancelButtonText: "继续编辑" },
      );
    } catch {
      return;
    }
  }
  emit("close");
}
function save() {
  if (!chosen.value.length) return;
  const count = chosen.value.length;
  s.run("question/import", { Questions: chosen.value }, () => {
    ElMessage.success("已添加 " + count + " 道题目");
    emit("added", chosen.value[0].Subject);
  });
}
</script>
<template>
  <el-dialog
    :model-value="true"
    :before-close="close"
    :close-on-click-modal="false"
    align-center
    width="min(730px,95vw)"
    :title="preview ? '核对题目' : 'AI 智能出题'"
  >
    <template v-if="!preview">
      <el-alert v-if="!ready" type="warning" :closable="false"
        ><template #title
          >请先配置模型服务。<router-link to="/ai"
            >前往 AI 配置</router-link
          ></template
        ></el-alert
      >
      <el-form
        label-position="top"
        :disabled="loading"
        @submit.prevent="generate"
      >
        <div class="pair">
          <el-form-item label="学科"
            ><el-select filterable v-model="request.Subject"
              ><el-option
                v-for="o in s.data.subjects"
                :key="o.ID"
                :value="o.Name" /></el-select
          ></el-form-item>
          <el-form-item label="难度"
            ><el-radio-group v-model="request.Difficulty"
              ><el-radio-button
                v-for="level in ['简单', '中等', '困难']"
                :key="level"
                :value="level"
                >{{ level }}</el-radio-button
              ></el-radio-group
            ></el-form-item
          >
        </div>
        <el-form-item label="知识点或参考材料" required>
          <el-input
            type="textarea"
            v-model="request.Topic"
            :rows="4"
            maxlength="4000"
            show-word-limit
            placeholder="例如：考查 SQL 中的多表连接，包含易错点和实际场景。也可粘贴教材片段。"
          />
        </el-form-item>
        <div class="pair">
          <el-form-item v-for="k in kinds" :key="k" :label="k"
            ><el-input-number
              v-model="request.Counts[k]"
              :min="0"
              :max="10"
              :precision="0"
              :value-on-clear="0"
          /></el-form-item>
        </div>
        <el-checkbox v-model="request.Study"
          >用于学习练习（不参与考试组卷）</el-checkbox
        >
        <p>
          共 {{ total }} 题，每次 1–10 题。材料将发送至
          {{ s.data.config.Model }}，请勿提交敏感信息。
        </p>
        <div class="actions">
          <el-button v-if="drafts.length" @click="preview = true"
            >返回预览</el-button
          >
          <el-button
            type="primary"
            :icon="MagicStick"
            native-type="submit"
            :loading="loading"
            :disabled="
              !ready || !request.Topic.trim() || total < 1 || total > 10
            "
            >{{ loading ? "生成中…" : "生成预览" }}</el-button
          >
        </div>
      </el-form>
    </template>
    <template v-else>
      <p>
        {{ drafts[0].question.Subject }} ·
        {{
          drafts[0].question.Study ? "练习题" : "考试题"
        }}　请核对题目、答案和解析，取消勾选可跳过该题。
      </p>
      <div class="draft-tabs">
        <el-button
          v-for="(draft, i) in drafts"
          :key="i"
          :type="active === i ? 'primary' : 'default'"
          :plain="active !== i"
          @click="active = i"
          >{{ i + 1 }}. {{ draft.question.Kind
          }}{{ draft.checked ? "" : "（跳过）" }}</el-button
        >
      </div>
      <el-checkbox v-model="drafts[active].checked"
        >将第 {{ active + 1 }} 题加入题库</el-checkbox
      >
      <el-form label-position="top"
        ><Fields :key="active" :v="drafts[active].question"
      /></el-form>
      <div class="actions">
        <el-button :disabled="s.busy" @click="preview = false"
          >调整要求</el-button
        >
        <el-button
          type="primary"
          :loading="s.busy"
          :disabled="!chosen.length"
          @click="save"
          >确认入库（{{ chosen.length }}）</el-button
        >
      </div>
    </template>
  </el-dialog>
</template>
