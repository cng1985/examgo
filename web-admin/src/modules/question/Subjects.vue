<script setup>
import { ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import s from "@/store";
const emit = defineEmits(["close", "change"]);
const name = ref(""),
  id = ref(0);
function reset() {
  name.value = "";
  id.value = 0;
}
function save() {
  const payload = { ID: id.value, Name: name.value.trim() };
  if (!payload.Name) return ElMessage.warning("请输入学科名称");
  s.run("subject", payload, () => {
    ElMessage.success(payload.ID ? "学科已更新" : "学科已添加");
    emit("change", payload.Name);
    reset();
  });
}
async function remove(row) {
  try {
    await ElMessageBox.confirm(
      "确认删除学科「" + row.Name + "」？",
      "删除学科",
      { type: "warning", confirmButtonText: "删除", cancelButtonText: "取消" },
    );
  } catch {
    return;
  }
  s.run("deleteSubject", { ID: row.ID }, () => {
    if (id.value === row.ID) reset();
    emit("change", "");
    ElMessage.success("学科已删除");
  });
}
</script>
<template>
  <el-dialog
    title="学科管理"
    :model-value="true"
    width="min(560px,94vw)"
    align-center
    @closed="emit('close')"
  >
    <el-form class="subject-add" @submit.prevent="save">
      <el-input
        v-model="name"
        :maxlength="64"
        :placeholder="id ? '新的学科名称' : '输入学科名称'"
        clearable
      />
      <el-button type="primary" native-type="submit" :loading="s.busy">{{
        id ? "保存修改" : "新增学科"
      }}</el-button>
      <el-button v-if="id" @click="reset">取消</el-button>
    </el-form>
    <p>改名会同步更新题库，已有答卷不受影响。仅空学科可删除。</p>
    <el-table
      :data="s.data.subjects"
      max-height="340"
      empty-text="还没有学科，请先添加"
    >
      <el-table-column label="学科名称" prop="Name" min-width="100" />
      <el-table-column label="题量" prop="Count" width="65" />
      <el-table-column label="操作" width="128"
        ><template #default="{ row }">
          <el-button
            link
            type="primary"
            @click="
              id = row.ID;
              name = row.Name;
            "
            >改名</el-button
          >
          <el-button
            link
            type="danger"
            :disabled="row.Count > 0 || s.busy"
            @click="remove(row)"
            >删除</el-button
          >
        </template></el-table-column
      ></el-table
    >
  </el-dialog>
</template>
