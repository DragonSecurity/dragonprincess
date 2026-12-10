import path from "node:path";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "vite";

// In dev, open the Go server (http://localhost:8080 with DP_FRONTEND=proxy):
// it proxies here, so the API, cookies and WebAuthn all share one origin.
export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: { alias: { "@": path.resolve(import.meta.dirname, "src") } },
  server: { port: 5173, strictPort: true },
  build: {
    outDir: "../internal/web/webdist",
    emptyOutDir: true,
    assetsDir: "assets",
  },
});
