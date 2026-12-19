import vue from "@vitejs/plugin-vue";
import { defineConfig } from "vite";
import { resolve } from "node:path";
export default defineConfig({
  plugins: [vue()],
  base: "/",
  resolve: {
    alias: { "@": resolve("src"), "@ui": resolve("../ui") },
    dedupe: ["vue", "vue-router", "lucide-vue-next"],
  },
  server: {
    fs: { allow: [resolve("..")] },
    proxy: { "/api": "http://localhost:8080" },
  },
});
