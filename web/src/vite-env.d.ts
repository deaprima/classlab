/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** API base path; defaults to `/api/v1` (same origin, proxied by Vite in dev and Caddy in prod). */
  readonly VITE_API_BASE_URL?: string
  /** `true` shows the TanStack Router and Query devtools in dev; they stay hidden otherwise. */
  readonly VITE_SHOW_DEVTOOLS?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
