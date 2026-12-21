import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import { writeFileSync } from "node:fs";

// Khi `make dev`, vite chạy ở :5173 và chuyển /api sang server Go ở :8080.
export default defineConfig({
  plugins: [
    react(),
    {
      // emptyOutDir xóa cả .gitkeep; go:embed cần dist/ không rỗng ngay cả khi chưa build giao diện.
      name: "keep-dist-gitkeep",
      closeBundle() {
        writeFileSync("dist/.gitkeep", "");
      },
    },
  ],
  server: {
    port: 5173,
    proxy: { "/api": "http://127.0.0.1:8080" },
  },
  build: { outDir: "dist", emptyOutDir: true },
});
