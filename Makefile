.PHONY: run dev build test fmt vet tidy clean

APP=app

# Jalankan langsung dengan environment default (development).
run:
	go run ./cmd/api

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
