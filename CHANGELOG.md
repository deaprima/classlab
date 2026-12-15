# Changelog

Format mengikuti [Keep a Changelog](https://keepachangelog.com/id-ID/1.1.0/), versi mengikuti [Semantic Versioning](https://semver.org/lang/id/).

## [Belum dirilis]

### Ditambahkan
- Pemindai QR di dalam aplikasi untuk check-in (tombol Check-in di beranda). Memindai dengan kamera ponsel tetap didukung.
- `/health` (internal, untuk healthcheck kontainer) menampilkan versi rilis yang diberikan saat build (`VERSION`).
- `GET /api/v1/health`: alamat publik untuk pemantau uptime; hanya `status`, 503 bila database tidak terjangkau.
- Dependabot bulanan untuk Go, npm, GitHub Actions, dan image Docker (versi minor dan patch; versi mayor dinaikkan manual).
- Opsi `backup.sh`: salinan keluar server (`BACKUP_REMOTE`, rclone) dan ping pemantau (`BACKUP_PING_URL`).
- [deploy/CHECKLIST.md](deploy/CHECKLIST.md): checklist go-live dan rilis.
- CI membangun image Docker `api` dan `web` (job `images`), dan gagal bila `toolchain` di `api/go.mod` berbeda dari image `golang` di `api/Dockerfile`.
- [docs/business-rules.md](docs/business-rules.md): aturan bisnis BR-01 sampai BR-29, status booking, dan konkurensi, yang dirujuk kode dan `.env.example`.

### Diperbaiki
- Skrip `backup.sh`, `restore.sh`, dan `restore-test.sh` kini executable; sebelumnya `./backup.sh` dan cron gagal dengan `permission denied` setelah `git clone`.

### Diubah
- Setting inti API (`JWT_ACCESS_EXPIRY`, `REFRESH_TOKEN_EXPIRY`, `COOKIE_SECURE`, `ARGON2_*`, `SSE_HEARTBEAT`, `DB_LOCK_TIMEOUT`) yang salah format kini menghentikan server saat start, sama seperti setting bisnis; sebelumnya diam-diam memakai nilai default.
- `api/go.mod` memakai `toolchain go1.27.4`, sama dengan image build, jadi CI menguji dengan compiler yang membangun binary produksi.
- `backup.sh` dan `restore.sh` memakai `alpine:3.24.4`, sama dengan image API.
- Frontend: variabel `VITE_OPERATING_HOURS_*` dan `VITE_BOOKING_*` dihapus; jam, durasi, dan batas hari sudah dibaca dari kebijakan tipe ruang.
- Sisa template shadcn-admin di `web/` dihapus (`.github/`, `CHANGELOG.md`, `netlify.toml`, `cz.yaml`), README frontend ditulis ulang, paket bernama `classlab-web`. `web/LICENSE` tetap ada sebagai atribusi MIT.
- Test integrasi backend dipindah dari `api/internal/app` ke `api/test/integration`.
- README, SECURITY, CONTRIBUTING, dan CODE_OF_CONDUCT ditulis ulang dengan bahasa yang lebih profesional.

## [0.1.0] - belum ditandai

Kandidat rilis pertama (MVP rumpun TI). Isi:
- Login dan hak akses untuk enam peran (Mahasiswa, Organisasi, TU, Kalab, OB, Admin).
- Pengelolaan ruang, jadwal akademik, dan ketersediaan real-time.
- Pengajuan booking dengan pencegahan bentrok berlapis, multi-tanggal, dan ubah/batal.
- Persetujuan per tipe ruang (otomatis dan manual), kedaluwarsa otomatis 24 jam.
- Check-in QR dan check-out dengan foto kondisi ruang; no-show dilepas otomatis.
- Kuota booking, poin pelanggaran, dan blokir sementara.
- Laporan kerusakan dengan papan status, notifikasi in-app, dan pengingat.
- Impor CSV jadwal akademik dan akun mahasiswa (pratinjau, terapkan, rollback).
- Audit log append-only.
- Deploy Docker Compose dengan Caddy (HTTPS otomatis), backup dan restore.
