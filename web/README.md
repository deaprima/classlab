# ClassLab Web

Frontend ClassLab: React 19, TypeScript (strict), Vite, TanStack Router dan Query, Tailwind CSS v4, shadcn/ui.
Gambaran produk, arsitektur, dan cara menjalankan seluruh stack ada di [README utama](../README.md).

## Menjalankan

```sh
pnpm install
pnpm dev        # http://localhost:5173, /api diteruskan ke API Go (API_PROXY_TARGET, default :8080)
```

Variabel lingkungan ada di [.env.example](.env.example).

## Perintah

| Perintah                   | Fungsi                                                                |
| -------------------------- | --------------------------------------------------------------------- |
| `pnpm build`               | Cek tipe lalu build produksi ke `dist/`                               |
| `pnpm lint`, `pnpm format` | ESLint dan Prettier                                                   |
| `pnpm test`                | Vitest di Chromium headless (`pnpm test:browser:install` sekali dulu) |
| `pnpm gen:api`             | Buat ulang `src/types/api.ts` dari `../api/openapi.yaml`              |
| `pnpm knip`                | Cari file, export, dan dependency yang tidak dipakai                  |
| `pnpm smoke:responsive`    | Semua halaman di lebar ponsel dan desktop, API di-mock                |
| `pnpm smoke:e2e`           | Satu alur booking lewat API dan Postgres sungguhan                    |

## Asal kode

Kerangka antarmuka berawal dari [shadcn-admin](https://github.com/satnaing/shadcn-admin) karya Sat Naing,
dengan lisensi MIT. Pemberitahuan hak ciptanya ada di [LICENSE](LICENSE) dan harus tetap disertakan.
