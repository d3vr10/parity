/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_GATEWAY_WS?: string;
  readonly VITE_IDENTITY_HTTP?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
