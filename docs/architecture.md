# Architecture — Vikram Towers Hotel Management System

## Overview

Vikram Towers is a **single-property** hotel management application structured as a **Modular Monolith** using **Hexagonal Architecture (Ports and Adapters)**.

- **One deployable Go API binary** (`cmd/hotel`) backed by **one PostgreSQL database**.
- **Two clients** (React Web in `web/` and React Native / Expo Android in `mobile/`) consuming the same versioned REST API (`/api/v1`) specified in `api/openapi.yaml`.
- **No multi-tenant abstractions**, no microservices, and no external message brokers or caches in the initial release.

## Directory & Module Boundaries

```text
vikram-towers/
├── cmd/
│   ├── hotel/          # Main HTTP API entrypoint and explicit dependency wiring
│   └── migrate/        # Database migration runner (goose + pgx)
├── internal/           # Feature modules (added incrementally starting Phase 1)
│   └── <module>/
│       ├── domain/     # Pure business entities, value objects, invariants, domain errors
│       ├── application/# Use cases and port interfaces
│       ├── adapter/
│       │   ├── http/   # Chi HTTP handlers and request/response DTOs
│       │   └── postgres/# PostgreSQL repository implementations (using SQLC)
│       └── module.go   # Explicit constructor wiring for the feature module
├── platform/           # Shared infrastructure (no business rules)
│   ├── config/         # Environment parsing and startup validation
│   ├── database/       # pgxpool lifecycle, readiness check, SQLC output, migrations
│   ├── httpserver/     # Chi router, middleware, JSON envelopes, graceful shutdown
│   └── logger/         # Structured slog logger with sensitive-field redaction
├── db/
│   ├── migrations/     # Ordered PostgreSQL SQL migrations (goose format)
│   └── queries/        # SQLC query definitions
├── api/
│   └── openapi.yaml    # OpenAPI 3.1 API contract
├── web/                # React + TypeScript + Vite + MUI staff web app
├── mobile/             # React Native + Expo + TypeScript Android staff app
├── deployments/        # Docker, Caddy, and backup/restore scripts
└── docs/               # Architecture, ADRs, implementation plan, known issues
```

## Dependency Rules

1. **`domain/`** has zero dependencies on HTTP frameworks (`chi`), database drivers (`pgx`, `sqlc`), or UI packages.
2. **`application/`** depends only on `domain/` and defines the port interfaces it requires.
3. **`adapter/http/`** translates HTTP payloads to application commands/queries and maps results/errors to JSON envelopes. It must not contain business rules.
4. **`adapter/postgres/`** implements application ports using parameterized SQL / SQLC and maps database rows into domain entities. SQLC structs must not leak into `domain/` or `application/`.
5. **Cross-module collaboration** happens only through deliberate public application interfaces or domain-independent contracts—never by importing another module's `adapter/postgres` package.
6. **Dependency wiring** is explicit via constructors in each module's `module.go` and assembled in `cmd/hotel/main.go`. No global service locator.

## Planned Feature Modules

Modules will be introduced strictly phase-by-phase:

- **Phase 1:** `identity` (users, roles, Argon2id, JWT + refresh token rotation, RBAC) and `audit` (security and operational audit trail).
- **Phase 2:** `room` (room types, rooms, operational status) and `guest` (guest registry and search).
- **Phase 3:** `reservation` (walk-in & advance bookings, half-open `[check_in, check_out)` intervals, PostgreSQL `EXCLUDE USING gist` overlap protection).
- **Phase 4:** `stay` (transactional check-in/check-out) and `housekeeping` (cleaning tasks, maintenance, out-of-service).
- **Phase 5:** `billing` (invoices, line items, configurable tax/discounts, minor units in paise), `payment` (immutable payment records, refunds/voids), `reporting` (occupancy, revenue vs collections), and `settings` (hotel configuration).
