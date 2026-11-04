import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

const identityProxyTarget =
  process.env.VITE_IDENTITY_PROXY_TARGET ?? "http://127.0.0.1:8082";

const authProxy = {
  "/v1/auth": {
    target: identityProxyTarget,
    changeOrigin: true,
  },
};

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: authProxy,
  },
  preview: {
    port: 4173,
    proxy: authProxy,
  },
});
