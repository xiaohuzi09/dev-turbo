import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import wails from "@wailsio/runtime/plugins/vite";
import UnoCSS from "unocss/vite";
import { resolve } from "path";

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [vue(), wails("./bindings"), UnoCSS()],
  // 显式绑定 IPv4 回环地址：Wails 资源代理拨 127.0.0.1，
  // 而 Node 17+ 会把 localhost 解析为 ::1 只监听 IPv6，导致代理 connection refused
  server: {
    host: "127.0.0.1",
  },
  resolve: {
    alias: {
      "@": resolve(__dirname, "src"),
    },
  },
  build: {
    target: "es2020",
    sourcemap: false,
    chunkSizeWarningLimit: 600,
    rollupOptions: {
      output: {
        manualChunks: {
          vue: ["vue", "vue-router"],
          element: ["element-plus", "@element-plus/icons-vue"],
        },
      },
    },
  },
});
