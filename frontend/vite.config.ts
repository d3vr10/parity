import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

const identityProxyTarget =
  process.env.VITE_IDENTITY_PROXY_TARGET ?? "http://127.0.0.1:8082";
const gatewayProxyTarget =
  process.env.VITE_GATEWAY_PROXY_TARGET ?? "http://127.0.0.1:8081";

export default defineConfig({
  plugins: [react(), tailwindcss()],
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
    },
  },
});
