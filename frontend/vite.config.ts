import { fileURLToPath } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  server: {
    proxy: {
      "/api": {
        target: process.env.EDGEFLOW_ADMIN_URL ?? "http://127.0.0.1:9090",
        rewrite: (path) => path.replace(/^\/api/, ""),
      },
    },
  },
});
