# Implementation Plan & Progress

Track phase-by-phase delivery against `VIKRAM_TOWERS_ANTIGRAVITY_BUILD_SPEC.md`.

## Phase 0 — Repository and Architecture Foundation
- [x] Repository layout (`cmd/`, `platform/`, `db/`, `api/`, `web/`, `mobile/`, `deployments/`, `docs/`)
- [x] Go module with Chi v5, pgx v5, goose v3
- [x] Configuration validation (`platform/config`) and unit tests
- [x] Structured logging (`platform/logger`) with sensitive-field redaction and unit tests
- [x] PostgreSQL connection pool and health/readiness endpoints (`/healthz`, `/readyz`, `/api/v1/health`, `/api/v1/ready`)
- [x] Initial migration (`00001_init_extensions.sql`) and `sqlc.yaml`
- [x] OpenAPI 3.1 skeleton (`api/openapi.yaml`)
- [x] Docker Compose, Dockerfile, Caddyfile template, Makefile, `.env.example`, `.gitignore`
- [x] Architecture documentation, ADR 0001, known issues, README
- [x] Minimal React web landing/login shell (`web/`)
- [x] Minimal Expo Android app shell (`mobile/`)
- [x] Verification: formatting, linting, unit tests, builds, and TypeScript checks

## Phase 1 — Identity and Staff Access
- [x] User, role, user_roles, refresh_tokens, audit_logs schema (`00002_identity_and_audit.sql`)
- [x] Argon2id password hashing, JWT access tokens, refresh-token rotation & revocation
- [x] Auth endpoints (`/api/v1/auth/login`, `/refresh`, `/logout`, `/me`, `/change-password`) and login rate limiting
- [x] RBAC middleware and policies (Administrator, Manager, Receptionist, Housekeeping)
- [x] Staff management endpoints (list, create, update/activate-deactivate, admin password reset)
- [x] Seed command for initial administrator (`cmd/seed-admin`, env-driven, no hard-coded production password)
- [x] Web login, protected routes, responsive AppShell, and Administrator staff management screen
- [x] Android login and protected navigation with `expo-secure-store` token storage

## Phase 2 — Room and Guest Management
- [x] Room types, rooms, room_status_history, and guests migration (`00003_rooms_and_guests.sql`)
- [x] Room type and room CRUD + transactional operational status endpoints & unit tests
- [x] Guest create, search, and update endpoints with ID masking & RBAC tests
- [x] Web room board (accessible icon + text status labels) and guest screens
- [x] Android room status list and guest search/register screens

## Phase 3 — Reservations and Availability
- [x] Reservations, reservation_rooms, reservation_status_history migration (`00004_reservations.sql`) with `EXCLUDE USING gist`
- [x] Availability search using half-open `[check_in, check_out)` intervals
- [x] Walk-in and advance reservations, modify, cancel, unit tests & PostgreSQL concurrency integration test
- [x] Web and Android booking workflows

## Phase 4 — Stay Operations
- [x] Stays, housekeeping_tasks, maintenance_issues migration (`00005_stay_and_housekeeping.sql`)
- [x] Transactional check-in and check-out with duplicate prevention & unit tests
- [x] Housekeeping and maintenance/out-of-service workflows with room status synchronization
- [x] Web and Android check-in/out and housekeeping screens

## Phase 5 — Billing, Payments, Settings, and Reports
- [x] Hotel settings, invoices, invoice_items, payments, payment_refunds migration (`00006_billing_payments_settings.sql`)
- [x] Integer minor-unit (paise) calculations, configurable taxes (0% default) and discounts with unit tests
- [x] Payment recording (Cash default), partial payments, immutable history, refunds/voids
- [x] Printable invoice/receipt on web
- [x] Live Dashboard metrics, occupancy & revenue/collection reports, and Hotel Settings UI

## Phase 6 — Production Readiness
- [x] Production Docker images (`Dockerfile`, `deployments/docker/Dockerfile.caddy`) and `docker-compose.prod.yml` with Caddy HTTPS and private PostgreSQL
- [x] Database backup and restore scripts (`deployments/scripts/backup-db.sh`, `restore-db.sh`) verified with live restore drill
- [x] CI pipeline (`.github/workflows/ci.yml` with PostgreSQL 16 service container)
- [x] Deployment guide, Android APK build guide, operational runbook, and updated README
