import Components from "unplugin-vue-components/vite";
import { ElementPlusResolver } from "unplugin-vue-components/resolvers";
import vue from "@vitejs/plugin-vue";
import { defineConfig } from "vite";
import { resolve } from "node:path";
export default defineConfig({
  plugins: [
    vue(),
    Components({ dts: false, resolvers: [ElementPlusResolver()] }),
  ],
  base: "/admin/",
  resolve: {
    alias: { "@": resolve("src"), "@ui": resolve("../ui") },
    dedupe: ["vue", "vue-router"],
  },
  server: {
    fs: { allow: [resolve("..")] },
    proxy: {
      "/books.png": "http://localhost:8080",
      "/api": "http://localhost:8080",
    },
  },
});
