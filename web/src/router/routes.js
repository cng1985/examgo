import Exams from "@/modules/exam/Exams.vue";
export default [
  { path: "/", name: "学习首页", component: Exams },
  { path: "/exams", name: "考试中心", component: Exams },
  {
    path: "/practice",
    name: "学习练习",
    component: () => import("@/modules/study/Practice.vue"),
  },
  { path: "/scores", name: "我的成绩", component: Exams },
];
