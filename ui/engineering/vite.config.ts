import { defineConfig, loadEnv } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import path from "node:path";

// Separate Engineering app. Served at /engineering (configurable via base).
//
// Dev proxy: /ws and /v1 forward to a local goclaw instance.
// Override the target with VITE_GOCLAW_URL (e.g. http://localhost:18790).
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "");
  const goclawUrl = env.VITE_GOCLAW_URL || "http://localhost:18790";

  return {
    plugins: [react(), tailwindcss()],
    base: "/engineering/",
    resolve: {
      alias: {
        "@": path.resolve(__dirname, "./src"),
      },
    },
    server: {
      port: 5174,
      proxy: {
        "/ws": {
          target: goclawUrl,
          ws: true,
          changeOrigin: true,
        },
        "/v1": {
          target: goclawUrl,
          changeOrigin: true,
        },
      },
    },
    build: {
      outDir: "dist",
      emptyOutDir: true,
    },
  };
});
