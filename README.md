# Go Native Template

Template monorepo fullstack dengan backend **Go native** (`net/http` standard library) di folder `backend/`.

## Struktur Repository

```text
.
├── backend/        # Go native HTTP API (lihat backend/README.md)
└── (frontend/)     # Opsional: tambahkan aplikasi frontend di sini nanti
```

## Quick Start (Backend)

```bash
cd backend
go run ./cmd/api
```

Atau dengan live reload (Air) / Makefile:

```bash
cd backend
make dev    # live reload via Air
make test   # jalankan unit test
```

Detail konfigurasi, environment (`.env.development`, `.env.testing`, `.env.production`), dan daftar endpoint tersedia di [backend/README.md](backend/README.md).
