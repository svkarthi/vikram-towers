# Vikram Towers — Hotel Management System

A single-property hotel management application built as a **Go Modular Monolith** (Hexagonal Architecture) backed by **PostgreSQL 16**, with a **React + MUI web client** and a **React Native (Expo) Android client**.

## Core Capabilities

- **Staff Access & Security:** Argon2id password hashing, JWT access tokens, refresh-token rotation with reuse-detection revocation, login rate limiting, backend RBAC (`administrator`, `manager`, `receptionist`, `housekeeping`), and security audit logs.
- **Rooms & Guests:** Configurable room types (tariffs in integer paise), physical rooms, accessible operational room status board, and guest registry with automatic ID-document masking.
- **Reservations & Concurrency Safety:** Walk-in and advance bookings, half-open `[check_in, check_out)` intervals, live availability search, and database-level PostgreSQL `EXCLUDE USING gist` overlap prevention.
- **Stay Operations & Housekeeping:** Transactional check-in and check-out with duplicate prevention, automatic post-checkout dirty status + housekeeping turnover tasks, and maintenance/out-of-service tracking.
- **Billing, Cash Payments & Reports:** Integer minor-unit (`paise`) invoices, extra charges, Cash-default immutable payment ledger, Admin/Manager refunds, printable receipts, live Dashboard metrics, occupancy & revenue/collection reports, and configurable Hotel Settings.

## Prerequisites

- **Go** 1.24+
- **Node.js** 20+ and **npm** 10+
- **Docker** and **Docker Compose**

## Environment Variables

Copy `.env.example` to `.env` and update placeholder values:

```bash
cp .env.example .env
```

Never commit `.env` or real secrets to Git.

## Local Development

```bash
# 1. Start PostgreSQL
make db-up

# 2. Apply all SQL migrations
make migrate-up

# 3. Seed the initial administrator (set SEED_ADMIN_PASSWORD in .env first)
make seed-admin

# 4. Start the Go API (http://localhost:8080)
make dev

# 5. Start the Web App (http://localhost:5173)
cd web && npm install && cd ..
make web

# 6. Start the Android App (Expo)
cd mobile && npm install && cd ..
make mobile
```

## Testing, Linting, and Code Generation

```bash
make fmt               # Format Go code
make lint              # Run go vet (plus staticcheck/golangci-lint if installed)
make test              # Run Go unit & HTTP tests with race detector
make test-integration  # Run PostgreSQL concurrency & exclusion integration tests
make typecheck         # Type-check both web and mobile TypeScript projects
make build             # Build Go binaries (hotel, migrate, seed-admin) and web bundle
make generate          # Run SQLC and OpenAPI TypeScript type generation
```

## Documentation

- [Staff User Guide (How to Use the App)](docs/user-guide.md)
- [Architecture Overview](docs/architecture.md)
- [ADR 0001: Modular Monolith & Hexagonal Architecture](docs/decisions/0001-modular-monolith-hexagonal.md)
- [Implementation Plan & Progress](docs/implementation-plan.md)
- [Production Deployment Guide (Free-First)](docs/deployment-guide.md)
- [Android APK Build & Distribution Guide](docs/android-apk-guide.md)
- [Operational Runbook](docs/runbook.md)
- [Known Issues](docs/known-issues.md)
- [OpenAPI 3.1 Contract](api/openapi.yaml)
