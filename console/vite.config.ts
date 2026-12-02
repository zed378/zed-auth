/// <reference types="vitest/config" />
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// docs/PLAN/06-FRONTEND-ARCHITECTURE.md: a static SPA build served from a CDN,
// calling the Management API over HTTPS. Deliberately decoupled from the
// backend deploy — a console fix must not require shipping the auth service,
// and vice versa.
export default defineConfig({
  plugins: [react(), tailwindcss()],

  build: {
    outDir: "dist",
    manifest: true,
    // Vite warns here; check:bundle enforces gzip budgets with a nonzero exit.
    chunkSizeWarningLimit: 600,
    sourcemap: true,
  },

  server: {
    port: 5173,
    strictPort: true,
  },

  test: {
    environment: "jsdom",
    globals: true,
    setupFiles: ["./src/test/setup.ts"],
    include: ["src/**/*.test.{ts,tsx}", "scripts/**/*.test.mjs"],
  },
});
