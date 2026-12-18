# Go Native Template

Kerangka (scaffold) backend Go native (stdlib `net/http`) dengan **PostgreSQL** (`database/sql` + `pgx/v5`) siap pakai. Saat ini berisi `/health` (cek DB) dan endpoint info `/api/v1`.

## Prasyarat

- Go 1.26+
- [Air](https://github.com/air-verse/air) untuk live reload (opsional)

## Environment

Konfigurasi dibaca otomatis dari file `.env.<APP_ENV>`:

| File               | Dipakai saat              |
|--------------------|---------------------------|
| `.env.development` | `APP_ENV=development` (default) |
| `.env.testing`     | `APP_ENV=testing`         |
| `.env.production`  | `APP_ENV=production`      |
| `.env.production.example` | Contoh template `.env.production` (copy ke `.env.production`) |

Urutan pemilihan environment: flag `--env` → env var `APP_ENV` → `development`.
Urutan prioritas nilai variabel: **OS env → `.env.<APP_ENV>.local` (opsional, di-ignore Git) → `.env.<APP_ENV>`**.

```bash
# development (default)
go run ./cmd/api

# pilih environment lewat flag
go run ./cmd/api --env production

# atau lewat Makefile
make run APP_ENV=testing
```

Port default ada di `APP_PORT=8080`, jadi server berjalan di
`http://localhost:8080`.

```bash
curl http://localhost:8080/health
curl http://localhost:8080/api/v1
```

## Live reload (Air)

```bash
air
# atau
make dev
```

Air memakai `.air.toml`, build ke `tmp/main.exe`, dan otomatis rebuild saat file
`.go` / `.env` berubah. Untuk environment lain:

```powershell
$env:APP_ENV="production"; air
```

## Konfigurasi

| Variable       | Default       | Keterangan                     |
|----------------|---------------|--------------------------------|
| `APP_NAME`     | `app`         | Nama aplikasi                  |
| `APP_VERSION`  | `0.1.0`       | Versi aplikasi                 |
| `APP_ENV`      | `development` | `development`, `testing`, `production` |
| `APP_PORT`     | `8080`        | Port HTTP                      |
| `APP_BASE_URL`         | `http://localhost:8080` | Base URL aplikasi   |
| `CORS_ALLOWED_ORIGINS` | `*`                     | Origin CORS (pisahkan koma) |
| `LOG_LEVEL`            | `info`                  | `debug`, `info`, `warn`, `error` |
| `DB_HOST`              | `localhost`             | Host PostgreSQL                |
| `DB_PORT`              | `5432`                  | Port PostgreSQL                |
| `DB_USER`              | `postgres`              | User PostgreSQL                |
| `DB_PASSWORD`          | `postgres`              | Password PostgreSQL            |
| `DB_NAME`              | `app_db`                | Nama database                  |
| `DB_SSLMODE`           | `disable`               | Mode SSL (`disable`, `require`) |
| `DB_MAX_OPEN_CONNS`    | `20`                    | Maksimal koneksi terbuka       |
| `DB_MAX_IDLE_CONNS`    | `10`                    | Maksimal koneksi idle          |
| `DB_CONN_MAX_LIFETIME` | `30m`                   | Masa hidup maksimal koneksi    |
| `DB_CONN_MAX_IDLE_TIME`| `5m`                    | Waktu idle maksimal koneksi    |

## Struktur

```
cmd/api/                     entrypoint aplikasi (+ flag --env)
db/migrations/               file migrasi SQL (golang-migrate)
internal/config/             loader .env.<env>.local & .env.<env> + konfigurasi
internal/database/           koneksi pool PostgreSQL (database/sql + pgx/v5)
internal/httpapi/            router + wiring
internal/httpapi/handlers/   handler HTTP
internal/httpapi/middleware/ logger, recover, CORS
.air.toml                    konfigurasi live reload
.env.development|testing|production
```

## Menambah modul

Buat package fitur (mis. `internal/items`, `internal/httpapi/handlers/items.go`),
lalu daftarkan route-nya di `internal/httpapi/router.go`.

## Perintah

```bash
make dev     # air (live reload otomatis saat .go / .env berubah)
make run     # go run ./cmd/api --env=$(APP_ENV) (sekali jalan, tanpa live reload)
make build   # build ke bin/app
make test    # go test ./...
make fmt vet # format & static check
make migrate-create name=create_items_table
make migrate-up
make migrate-down
```

> Catatan: `make dev` dan `make run` sama-sama memakai port `8080`, jadi jalankan salah satu saja pada satu waktu (atau ubah `APP_PORT` sementara jika perlu).
