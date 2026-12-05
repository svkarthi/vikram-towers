# ADR 0001: Modular Monolith with Hexagonal Architecture and Embedded Goose Migrations

- **Date:** 2026-12-05
- **Status:** Accepted

## Context

Vikram Towers is a single-property hotel management system with a small operations footprint, targeting ₹0 recurring infrastructure cost and straightforward maintainability for both a web and an Android client.

## Decisions

1. **Modular Monolith with Hexagonal Architecture:** All business capabilities live in one Go deployable under `internal/<feature>/` with strict inward dependencies (`adapter` -> `application` -> `domain`). Feature-local `adapter/http` and `adapter/postgres` directories are used instead of generic `inbound`/`outbound` layers.
2. **PostgreSQL + pgx v5 + SQLC:** Explicit parameterized SQL with SQLC provides compile-time type safety and direct access to PostgreSQL features such as `btree_gist` exclusion constraints for concurrency-safe reservation overlap prevention.
3. **Goose migrations via `cmd/migrate`:** Using `github.com/pressly/goose/v3` inside a small `cmd/migrate` Go binary allows developers and Docker containers to run migrations with `make migrate-up` / `make migrate-down` without requiring a globally installed CLI binary.
4. **Integer minor units (paise) for money:** All monetary values will be stored as `BIGINT` minor units alongside an explicit currency code (default `INR`).

## Consequences

- Single binary + single PostgreSQL container keeps deployment portable across any Linux VM.
- Contributors must keep domain packages free of infrastructure imports and update `api/openapi.yaml` whenever HTTP contracts change.
