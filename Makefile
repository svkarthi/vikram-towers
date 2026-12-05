SHELL := /bin/zsh
.PHONY: dev db-up db-down test test-integration lint fmt generate migrate-up migrate-down migrate-status seed-admin build web mobile typecheck

ifneq (,$(wildcard ./.env))
include .env
export
endif

DATABASE_URL ?= postgres://vikram_app:change_me_local_dev_only@127.0.0.1:5432/vikram_towers?sslmode=disable

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

dev:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/hotel

migrate-up:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/migrate -direction=up

migrate-down:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/migrate -direction=down

migrate-status:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/migrate -direction=status

seed-admin:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/seed-admin

fmt:
	gofmt -w ./cmd ./internal ./platform

lint:
	go vet ./...
	@if command -v staticcheck >/dev/null 2>&1; then staticcheck ./...; else echo "staticcheck not installed; skipped"; fi
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run; else echo "golangci-lint not installed; skipped"; fi

test:
	go test -race ./...

test-integration:
	DATABASE_URL="$(DATABASE_URL)" go test -race -tags=integration ./...

generate:
	@if command -v sqlc >/dev/null 2>&1; then sqlc generate; else go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0 generate; fi
	@cd web && npm run generate:api
	@cd mobile && npm run generate:api

build:
	go build -o bin/hotel ./cmd/hotel
	go build -o bin/migrate ./cmd/migrate
	go build -o bin/seed-admin ./cmd/seed-admin
	cd web && npm run build

typecheck:
	cd web && npm run typecheck
	cd mobile && npm run typecheck

web:
	cd web && npm run dev

mobile:
	cd mobile && npm run start
