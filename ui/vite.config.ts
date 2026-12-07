import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";
import { fileURLToPath } from "node:url";
import { isIP } from "node:net";

const publicDomain = process.env.TEMPLATECONTEXT_DEV_PUBLIC_DOMAIN;
if (
  publicDomain &&
  (publicDomain.length > 253 ||
    !publicDomain.includes(".") ||
    isIP(publicDomain) ||
    !publicDomain
      .split(".")
      .every((part) => /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/.test(part)))
) {
  throw new Error(
    "TEMPLATECONTEXT_DEV_PUBLIC_DOMAIN must be an explicit lowercase DNS hostname",
  );
}

export default defineConfig({
  plugins: [react()],
  server: {
    host: "127.0.0.1",
    port: 5173,
    strictPort: true,
    cors: false,
    fs: { strict: true, allow: [fileURLToPath(new URL(".", import.meta.url))] },
    // The browser reaches Vite only through the TemplateContext origin, so the
    // hot-reload WebSocket uses that port (also through a same-port forward).
    // Public development disables live reload so mobile reconnects preserve page state.
    hmr: publicDomain ? false : undefined,
    ws: publicDomain
      ? false
      : {
          path: "/__ui_hmr",
          clientPort: Number(process.env.TEMPLATECONTEXT_DEV_PORT || 8098),
        },
  },
  test: {
    include: ["src/**/*.test.{ts,tsx}"],
    environment: "jsdom",
    setupFiles: ["./src/test-setup.ts"],
  },
});
