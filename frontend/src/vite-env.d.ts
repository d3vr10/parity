/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_GATEWAY_WS?: string;
  readonly VITE_IDENTITY_HTTP?: string;
  readonly VITE_API_BASE?: string;
  readonly VITE_OTEL_WEBRTC_ENDPOINT?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
