.PHONY: run dev build test fmt vet tidy clean migrate-up migrate-down migrate-create

APP=app
APP_ENV ?= development
MIGRATIONS_DIR=db/migrations
RESOLVED_DB_URL = $(if $(DB_URL),$(DB_URL),$(shell go run ./cmd/api --env=$(APP_ENV) --print-dsn))

# Jalankan langsung dengan environment default (development) atau override via APP_ENV.
run:
	go run ./cmd/api --env=$(APP_ENV)

# Live reload via Air (default membaca .air.toml).
dev:
	air

build:
	go build -o bin/$(APP) ./cmd/api

test:
	go test ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -rf bin tmp build-errors.log

migrate-up:
	migrate -path $(MIGRATIONS_DIR) -database "$(RESOLVED_DB_URL)" up

migrate-down:
	migrate -path $(MIGRATIONS_DIR) -database "$(RESOLVED_DB_URL)" down 1

migrate-create:
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)
