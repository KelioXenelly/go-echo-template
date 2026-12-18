# Backend — Go Echo Modular Monolith

Backend API template berbasis **Go**, **Echo v4**, **Uber Zap**, dan **PostgreSQL (`sqlx` + `pgx/v5`)** dengan arsitektur **Modular Monolith**.

## Fitur Utama

- **Multi-Environment Dinamis**: Prioritas `--env` flag → `APP_ENV` → `development` (`.env.development`, `.env.testing`, `.env.production` atau OS env variables).
- **Modular Monolith**: Setiap domain berada di `internal/modules/<nama_modul>` (`model.go`, `repository.go`, `service.go`, `handler.go`) dan di-wire di `internal/app/app.go`.
- **Consistent JSON Envelope**: Semua response sukses maupun error (termasuk `404`, `405`, `500`, dan panic recovery) memakai format `pkg/respond.BaseResponse`.
- **Production-Ready Server**: Strict HTTP timeouts, graceful shutdown (`SIGINT`/`SIGTERM`), bounded rate limiter, `CORS_ALLOWED_ORIGINS` dari env, `Secure` headers, dan `RequestID`.
- **Live Reload**: Siap pakai dengan [Air](https://github.com/air-verse/air) via `.air.toml`.

## Endpoint Bawaan

| Method | Path | Deskripsi |
| --- | --- | --- |
| `GET` | `/ping` | Ping ringan tanpa DB |
| `GET` | `/health` | Health check lengkap + cek DB (`503` jika DB down) |
| `GET` | `/api/v1` | Info API & daftar modul terdaftar (`modules`) |
| `GET` | `/api/v1/health` | Alias health check di bawah `/api/v1` |

## Menjalankan Server

### `make dev` vs `make run`

| Perintah | Yang Dijalankan | Live Reload | Kapan Dipakai |
| --- | --- | --- | --- |
| `make dev` | `air` (membaca `.air.toml`) | **Ya** (otomatis rebuild & restart saat `.go` / `.env` berubah) | Coding sehari-hari di lokal |
| `make run` | `go run ./cmd/api --env=$(APP_ENV)` | **Tidak** (perlu restart manual jika ada perubahan) | Run sekali jalan, tes cepat, atau di CI |

```bash
# Live reload dengan Air (default development)
make dev

# Run sekali jalan (development)
make run

# Spesifik environment (tanpa Make)
go run ./cmd/api --env=testing
go run ./cmd/api --env=production
```

### Cara Kerja Pemilihan `.env`

Sistem menentukan file `.env.<APP_ENV>` yang dimuat dengan urutan prioritas:
1. **Flag CLI `--env`** (`--env=testing`) → men-set `APP_ENV`.
2. **OS Env `APP_ENV`** (mis. `APP_ENV=testing make run` atau di CI).
3. **Fallback `development`** jika keduanya kosong → memakai `development`.

Setelah `APP_ENV` ditentukan, sistem memuat file dengan urutan berikut:
1. **`.env.<APP_ENV>.local`** (jika ada, otomatis di-ignore Git) — dipakai jika settingan lokalmu berbeda dari default (misal buat `.env.development.local` berisi `DB_PASSWORD=password_lokalmu`).
2. **`.env.<APP_ENV>`** (`.env.development` / `.env.testing`) — settingan default bersama.

> **Contoh cepat**: Jika password PostgreSQL lokalmu berbeda dari default di `.env.development`, cukup buat file `.env.development.local` (di-ignore Git) dan isi variabel yang ingin di-override:
> ```env
> DB_PASSWORD=password_lokalmu
> ```

Variabel OS yang sudah ada **tidak ditimpa**, dan jika file `.env.<APP_ENV>` tidak ditemukan (mis. di server production/CI), aplikasi tetap berjalan memakai OS environment variables.

> **Catatan `CORS_ALLOWED_ORIGINS`**: Karena `AllowCredentials: true` aktif di `internal/app/app.go` (untuk mendukung HttpOnly cookie session auth), browser **menolak** nilai wildcard `*`. Gunakan origin eksplisit (mis. `http://localhost:3000,http://localhost:5173`), dan tambahkan port frontend lain lewat `.env.development.local` jika diperlukan.

## Testing & Quality Check

```bash
# Format & Vet
gofmt -w .
go vet ./...

# Unit tests (tanpa DB, dengan race detector)
go test -race -v ./internal/... ./pkg/...

# Integration tests (butuh server berjalan + PostgreSQL)
go test -race -v ./tests/...
```

Atau menggunakan `Makefile`:

| Command | Deskripsi |
| --- | --- |
| `make dev` | Jalankan server dengan Air live reload (`development`) |
| `make run` | Jalankan server sekali jalan (bisa override: `make run APP_ENV=testing`) |
| `make build` | Compile binary ke `bin/server` |
| `make fmt` | Format semua file Go (`gofmt -w .`) |
| `make vet` | Jalankan `go vet ./...` |
| `make test` | Jalankan `test-unit` + `test-integration` |
| `make test-unit` | Unit test dengan race detector tanpa DB (`./internal/... ./pkg/...`) |
| `make test-integration` | Integration test dengan Postgres + server berjalan (`./tests/...`) |
| `make migrate-up` | Terapkan semua migrasi SQL di `db/migrations/` |
| `make migrate-down` | Rollback 1 migrasi terakhir |
| `make migrate-create name=xyz` | Buat pasangan file migrasi `up` & `down` baru |
| `make mock` | Generate mock repository via `mockery` |
| `make tidy` | Jalankan `go mod tidy` & `go mod verify` |
| `make clean` | Hapus folder `bin/` dan `tmp/` |

## Menambah Modul Baru

1. Buat folder `internal/modules/<nama_modul>/` berisi `model.go`, `repository.go`, `service.go`, `handler.go`.
2. Daftarkan route modul pada `(*App).setupRoutes` di `internal/app/app.go` dan tambahkan nama modul ke slice `a.Modules`.
3. Tambahkan migrasi SQL di `db/migrations/` menggunakan `make migrate-create name=create_<table_name>`.
