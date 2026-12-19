const Manager = () => import("@/modules/Manager.vue");
export default [
  ["/", "试卷管理", "paper", "试卷"],
  ["/questions", "题库管理", "question", "习题"],
  ["/students", "学生管理", "user", "学生"],
  ["/grading", "阅卷中心", "mark", "评分"],
  ["/ai", "AI 配置", "config", "配置"],
].map(([path, name, op, label]) => ({
  path,
  name,
  component: Manager,
  meta: { op, label },
}));
