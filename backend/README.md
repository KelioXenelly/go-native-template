# Go Native Template

Kerangka (scaffold) backend Go native (stdlib `net/http`) siap pakai. Saat ini berisi health check dan endpoint info API, tanpa database maupun modul bisnis.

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

```bash
# development (default)
go run ./cmd/api

# pilih environment lewat flag
go run ./cmd/api --env production

# atau lewat env var
APP_ENV=testing go run ./cmd/api
```

Port default ada di `APP_PORT=0307`, jadi server berjalan di
`http://localhost:0307`.

```bash
curl http://localhost:0307/health
curl http://localhost:0307/api/v1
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
| `APP_PORT`     | `0307`        | Port HTTP                      |
| `APP_BASE_URL`         | `http://localhost:0307` | Base URL aplikasi   |
| `CORS_ALLOWED_ORIGINS` | `*`                     | Origin CORS (pisahkan koma) |
| `LOG_LEVEL`            | `info`                  | `debug`, `info`, `warn`, `error` |

## Struktur

```
cmd/api/                     entrypoint aplikasi (+ flag --env)
internal/config/             loader .env.<env> + konfigurasi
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
make dev     # air (live reload)
make run     # go run ./cmd/api
make build   # build ke bin/app
make test    # go test ./...
make fmt vet # format & static check
```
