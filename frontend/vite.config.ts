import path from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

const root = path.dirname(fileURLToPath(import.meta.url));

const identityProxyTarget =
  process.env.VITE_IDENTITY_PROXY_TARGET ?? "http://127.0.0.1:8082";
const gatewayProxyTarget =
  process.env.VITE_GATEWAY_PROXY_TARGET ?? "http://127.0.0.1:8081";
const otlpProxyTarget =
  process.env.VITE_OTLP_PROXY_TARGET ?? "http://127.0.0.1:4318";

const otlpProxy = {
  "/otlp": {
    target: otlpProxyTarget,
    changeOrigin: true,
    rewrite: (p: string) => p.replace(/^\/otlp/, ""),
  },
};

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      "otel-webrtc": path.join(root, "../../otel-webrtc/src/index.ts"),
    },
  },
  server: {
    port: 5173,
    proxy: {
      "/v1/auth": {
        target: identityProxyTarget,
        changeOrigin: true,
      },
      "/v1": {
        target: gatewayProxyTarget,
        changeOrigin: true,
      },
      "/ws": {
        target: gatewayProxyTarget,
        ws: true,
        changeOrigin: true,
      },
      ...otlpProxy,
    },
  },
  preview: {
    port: 4173,
    proxy: {
      "/v1/auth": {
        target: identityProxyTarget,
        changeOrigin: true,
      },
      "/v1": {
        target: gatewayProxyTarget,
        changeOrigin: true,
      },
      "/ws": {
        target: gatewayProxyTarget,
        ws: true,
        changeOrigin: true,
      },
      ...otlpProxy,
    },
  },
});
