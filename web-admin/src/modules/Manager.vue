<script setup>
import { api } from "@/services/api";
import { onUnmounted, defineAsyncComponent, computed, ref, watch } from "vue";
import { useRoute } from "vue-router";
import {
  Plus,
  Refresh,
  Search,
  MagicStick,
  CollectionTag,
} from "@element-plus/icons-vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { kinds, stamp } from "@ui/session";
const media = window.matchMedia("(max-width: 720px)");
const compact = ref(media.matches);
const resize = () => (compact.value = media.matches);
media.addEventListener("change", resize);
onUnmounted(() => media.removeEventListener("change", resize));
const size = ref(10),
  loading = ref(false);
import s from "@/store";
const Paper = defineAsyncComponent(() => import("./paper/Editor.vue"));
const Question = defineAsyncComponent(() => import("./question/Editor.vue"));
const Student = defineAsyncComponent(() => import("./student/Editor.vue"));
const Grading = defineAsyncComponent(() => import("./grading/Editor.vue"));
const AI = defineAsyncComponent(() => import("./ai/Editor.vue"));
const Generate = defineAsyncComponent(() => import("./question/Generate.vue"));
const Subjects = defineAsyncComponent(() => import("./question/Subjects.vue"));
const subject = ref(""),
  kindFilter = ref(""),
  subjectsOpen = ref(false),
  generating = ref(false);
function added(name) {
  subject.value = name;
  kindFilter.value = "";
  query.value = "";
  page.value = 1;
  generating.value = false;
}
function startAI() {
  if (!s.data.subjects.length) {
    subjectsOpen.value = true;
    ElMessage.info("请先添加学科");
    return;
  }
  generating.value = true;
}
const route = useRoute(),
  d = computed(() => s.data),
  op = computed(() => route.meta.op);
const edit = ref(null),
  query = ref(""),
  page = ref(1);
const editors = {
  paper: Paper,
  question: Question,
  user: Student,
  mark: Grading,
};
const rows = ref([]),
  total = ref(0);
const pages = computed(() => Math.max(1, Math.ceil(total.value / size.value)));
watch(
  [op, query, page, d, size, subject, kindFilter],
  async ([kind, keyword, n], _, cleanup) => {
    const controller = new AbortController();
    cleanup(() => controller.abort());

    if (kind === "config") return;
    loading.value = true;
    try {
      const result = await api(
        kind + "/search",
        {
          page: n,
          page_size: size.value,
          keyword,
          subject: subject.value,
          kind: kindFilter.value,
        },
        controller.signal,
      );
      if (controller.signal.aborted) return;
      total.value = result.total;
      if (n > pages.value) page.value = pages.value;
      else rows.value = result.data;
    } catch (e) {
      if (!controller.signal.aborted) {
        rows.value = [];
        total.value = 0;
        s.error(e);
      }
    } finally {
      if (!controller.signal.aborted) loading.value = false;
    }
  },
  { immediate: true },
);
watch([query, size, subject, kindFilter], () => (page.value = 1));
watch(op, () => {
  subject.value = "";
  kindFilter.value = "";
  subjectsOpen.value = false;
  generating.value = false;
  rows.value = [];
  total.value = 0;
  edit.value = null;
  query.value = "";
  page.value = 1;
});
function open(r) {
  if (op.value === "question" && !s.data.subjects.length) {
    subjectsOpen.value = true;
    ElMessage.info("请先添加学科");
    return;
  }
  edit.value = JSON.parse(
    JSON.stringify(
      r ||
        {
          paper: {
            Minutes: 60,
            Begin: d.value.now,
            End: d.value.now + 604800,
            Published: true,
            IDs: [],
          },
          question: {
            Subject: subject.value || s.data.subjects[0]?.Name,
            Kind: kindFilter.value || "选择题",
            Options: [],
            Answer: "",
          },
          user: {},
        }[op.value],
    ),
  );
}
async function remove(row) {
  const action = op.value === "paper" ? "deletePaper" : "deleteQuestion";
  try {
    await ElMessageBox.confirm("确认删除「" + row.Title + "」？", "删除确认", {
      type: "warning",
      confirmButtonText: "删除",
      cancelButtonText: "取消",
    });
  } catch {
    return;
  }
  s.run(action, { ID: row.ID }, () => ElMessage.success("删除成功"));
}
function save(payload) {
  s.run(op.value, payload, () => {
    edit.value = null;
    ElMessage.success("保存成功");
  });
}
function review(row) {
  s.run("ai", { ID: row.ID }, () => ElMessage.success("已请求 AI，请稍后刷新"));
}
const status = {
  paper: (r) => (r.Published ? ["已发布", "success"] : ["草稿", "info"]),
  question: (r) => (r.Study ? ["练习题", "warning"] : ["考试题", "primary"]),
  user: (r) => (r.Disabled ? ["已停用", "danger"] : ["正常", "success"]),
  mark: (r) => (r.Pending ? ["待阅卷", "warning"] : ["已评分", "success"]),
};
</script>
<template>
  <div class="heading">
    <h1>{{ route.name }}</h1>
    <div class="bank-buttons">
      <template v-if="op === 'question'">
        <el-button :icon="CollectionTag" @click="subjectsOpen = true"
          >学科管理</el-button
        >
        <el-button type="primary" plain :icon="MagicStick" @click="startAI"
          >AI 智能出题</el-button
        >
      </template>
      <el-button
        type="primary"
        :icon="Plus"
        v-if="editors[op] && op !== 'mark'"
        @click="open()"
        >新增{{ route.meta.label }}</el-button
      >
    </div>
  </div>
  <Subjects
    v-if="subjectsOpen"
    @close="subjectsOpen = false"
    @change="subject = $event"
  />
  <Generate
    v-if="generating"
    :subject="subject"
    :kind="kindFilter"
    @close="generating = false"
    @added="added"
  />
  <el-card shadow="never">
    <AI v-if="op === 'config'" @save="save" />
    <template v-else>
      <div class="toolbar" :class="{ filters: op === 'question' }">
        <template v-if="op === 'question'">
          <el-select
            filterable
            clearable
            placeholder="全部学科"
            v-model="subject"
            @clear="subject = ''"
            ><el-option
              v-for="o in d.subjects"
              :key="o.ID"
              :value="o.Name"
              :label="o.Name"
          /></el-select>
          <el-select
            clearable
            placeholder="全部题型"
            v-model="kindFilter"
            @clear="kindFilter = ''"
            ><el-option v-for="k in kinds" :key="k" :value="k"
          /></el-select>
        </template>
        <el-input
          v-model="query"
          clearable
          :maxlength="120"
          :prefix-icon="Search"
          placeholder="搜索名称或内容"
        />
        <el-button
          :icon="Refresh"
          :loading="loading"
          @click="s.refresh().catch(s.error)"
          >刷新</el-button
        >
      </div>
      <el-table
        :key="op + compact"
        :data="rows"
        row-key="ID"
        v-loading="loading"
        empty-text="暂无数据"
      >
        <el-table-column v-if="compact" label="详情">
          <template #default="{ row }">
            <strong>{{ row.Name || row.Title }}</strong>
            <div class="summary">
              <template v-if="op === 'paper'"
                >{{ row.IDs.length }} 题 · {{ row.Minutes }} 分钟<br />{{
                  stamp(row.End)
                }}
                截止</template
              >
              <template v-else-if="op === 'question'"
                >{{ row.Subject }} · {{ row.Kind }}</template
              >
              <template v-else-if="op === 'user'"
                >{{ row.Login }} · {{ row.Class }}</template
              >
              <template v-else
                >{{ row.Student }} · {{ row.Pending ? "暂计 " : ""
                }}{{ row.Score }} 分<br />{{ stamp(row.Finish) }} 交卷</template
              >
            </div>
            <el-tag size="small" :type="status[op](row)[1]">{{
              status[op](row)[0]
            }}</el-tag>
          </template></el-table-column
        >
        <template v-else>
          <el-table-column
            type="index"
            label="序号"
            width="68"
            :index="(n) => (page - 1) * size + n + 1"
          />
          <el-table-column
            v-if="op === 'mark'"
            prop="Student"
            label="学生"
            width="128"
          />
          <el-table-column
            :prop="op === 'user' ? 'Name' : 'Title'"
            :label="
              op === 'user'
                ? '学生姓名'
                : op === 'question'
                  ? '题目'
                  : '试卷名称'
            "
            min-width="200"
            show-overflow-tooltip
          />
          <template v-if="op === 'paper'">
            <el-table-column label="题量" width="82"
              ><template #default="{ row }"
                >{{ row.IDs.length }} 题</template
              ></el-table-column
            >
            <el-table-column label="考试时长" width="106"
              ><template #default="{ row }"
                >{{ row.Minutes }} 分钟</template
              ></el-table-column
            >
            <el-table-column label="截止时间" width="170"
              ><template #default="{ row }">{{
                stamp(row.End)
              }}</template></el-table-column
            >
          </template>
          <template v-if="op === 'question'"
            ><el-table-column
              prop="Subject"
              min-width="140"
              label="学科" /><el-table-column
              prop="Kind"
              width="94"
              label="题型"
          /></template>
          <template v-if="op === 'user'"
            ><el-table-column
              prop="Login"
              min-width="140"
              label="登录账号" /><el-table-column
              prop="Class"
              min-width="140"
              label="班级"
          /></template>
          <template v-if="op === 'mark'"
            ><el-table-column label="交卷时间" width="170"
              ><template #default="{ row }">{{
                stamp(row.Finish)
              }}</template></el-table-column
            ><el-table-column label="成绩" width="100"
              ><template #default="{ row }"
                >{{ row.Pending ? "暂计 " : "" }}{{ row.Score }} 分</template
              ></el-table-column
            ></template
          >
          <el-table-column
            :label="op === 'question' ? '用途' : '状态'"
            width="100"
            ><template #default="{ row }"
              ><el-tag :type="status[op](row)[1]" round>{{
                status[op](row)[0]
              }}</el-tag></template
            ></el-table-column
          > </template
        ><el-table-column
          :fixed="compact ? false : 'right'"
          label="操作"
          :width="compact ? 82 : op === 'mark' ? 165 : op === 'user' ? 78 : 116"
        >
          <template #default="{ row }"
            ><el-button
              v-if="row.Pending"
              link
              type="primary"
              :disabled="s.busy"
              @click="review(row)"
              >AI 阅卷</el-button
            >
            <el-button link type="primary" @click="open(row)">{{
              op === "mark" ? "查看评分" : "编辑"
            }}</el-button>
            <el-button
              v-if="['paper', 'question'].includes(op)"
              link
              type="danger"
              :disabled="s.busy"
              @click="remove(row)"
              >删除</el-button
            ></template
          >
        </el-table-column>
      </el-table>
      <el-pagination
        v-model:current-page="page"
        v-model:page-size="size"
        :page-sizes="[10, 20, 50, 100]"
        :total="total"
        background
        layout="total, sizes, prev, pager, next"
        :pager-count="5"
      />
      <el-dialog
        v-if="edit"
        :model-value="true"
        :title="(edit.ID ? '编辑' : '新增') + route.meta.label"
        :close-on-click-modal="false"
        width="min(640px,94vw)"
        align-center
        @closed="edit = null"
      >
        <component
          :is="editors[op]"
          :v="edit"
          @save="save"
          @cancel="edit = null"
        />
      </el-dialog>
    </template>
  </el-card>
</template>
