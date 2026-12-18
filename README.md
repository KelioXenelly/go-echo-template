# Go Echo Template

Monorepo project template menggunakan **Go + Echo v4** dengan arsitektur **Modular Monolith** dan PostgreSQL (`sqlx` + `pgx/v5`).

## Struktur Monorepo

```text
go-echo-template/
├── .github/workflows/ci.yml   # CI Pipeline (unit-tests + integration-tests Postgres)
├── .gitignore                 # Root gitignore (.env, .env.production, OS, IDE)
├── README.md                  # Dokumentasi monorepo
└── backend/                   # Go Echo Modular Monolith API
    ├── .air.toml              # Live reload Air (Windows-ready)
    ├── .env.development       # Tracked: env development
    ├── .env.testing           # Tracked: env testing
    ├── .env.production.example# Tracked: template env production
    ├── .gitignore             # Backend gitignore (bin/, tmp/, *.exe, log)
    ├── Makefile               # run, dev, build, test, fmt, vet, tidy, migrate-*
    ├── cmd/api/main.go        # Entrypoint (--env flag, graceful shutdown)
    ├── db/migrations/         # SQL migrations (golang-migrate)
    ├── internal/
    │   ├── app/               # Echo router, middleware, HTTPErrorHandler, module wiring
    │   ├── config/            # Multi-env loader (.env.<env> -> OS env)
    │   ├── middleware/        # Generic session auth & RBAC middleware
    │   └── modules/           # Domain modules (health, ...)
    ├── pkg/                   # Shared utilities (database, logger, respond, validation)
    └── tests/                 # Integration tests (PostgreSQL)
```

## Quick Start

```bash
cd backend
make dev
# atau: go run ./cmd/api --env=development
```

> **Catatan DB Lokal**: Jika password/settingan PostgreSQL lokalmu berbeda dari default di `backend/.env.development`, buat file `backend/.env.development.local` (otomatis di-ignore Git) dan isi variabel yang ingin di-override (mis. `DB_PASSWORD=password_lokalmu`).

Lihat [backend/README.md](backend/README.md) untuk panduan lengkap environment, migrasi database, testing, dan penambahan modul baru.
