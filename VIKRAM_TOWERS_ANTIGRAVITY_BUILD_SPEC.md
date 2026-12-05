# Vikram Towers --- Hotel Management App Build Specification for Antigravity

> **Purpose:** Use this document as the primary product, architecture,
> and implementation instruction for building a production-minded hotel
> room management application.
>
> **Product scope:** One hotel (single property), with a web application
> and an Android application, backed by one Go API and one PostgreSQL
> database.
>
> **Primary instruction to the coding agent:** Build the application
> incrementally, run tests, fix failures, and keep the repository in a
> runnable state after every phase. Do not stop after generating a plan
> or scaffolding. Implement working functionality.

------------------------------------------------------------------------

## 1. Product vision

Build a straightforward, reliable hotel management system for the staff
of a single hotel.

The system should let authorized staff:

-   See room availability and the current operational status of rooms.
-   Register guests.
-   Create, modify, and cancel reservations.
-   Handle walk-in bookings.
-   Allocate rooms and perform check-in/check-out.
-   Record payments and generate invoices/receipts.
-   Track housekeeping and maintenance status.
-   View basic occupancy and revenue reports.
-   Manage staff accounts, roles, and hotel settings.

The product has two clients:

1.  **Web:** primary administration and front-desk interface.
2.  **Android:** staff-facing mobile interface using the same backend
    API.

This is **not a multi-tenant SaaS product**. Do not add tenant
abstractions, tenant IDs, subscription management, or multi-hotel
switching unless a later requirement explicitly asks for them.

### Product assumptions

Where the owner has not yet specified a value, make it configurable
rather than hard-coding it. Examples include hotel name, address,
currency, check-in/check-out times, tax settings, room types, room
count, and tariff rates.

Initial default assumptions:

-   Country/locale: India.
-   Currency: INR, represented internally as integer paise.
-   Time zone: `Asia/Kolkata`, configurable in hotel settings.
-   Date display: `DD-MM-YYYY` or a consistent locale-aware format.
-   One property and one operational database.
-   Online-first operation. Do not implement offline synchronization in
    the first release.
-   No mandatory paid third-party service.
-   Do not store payment card numbers, CVVs, or other card credentials.

------------------------------------------------------------------------

## 2. Non-negotiable architecture

Use **Hexagonal Architecture (Ports and Adapters)** inside a **Modular
Monolith**.

There must be one deployable Go backend service and one PostgreSQL
database. Web and Android clients call the same versioned REST API.

### Architecture principles

1.  Domain logic must not depend on Chi, PostgreSQL, SQLC, React, React
    Native, or any infrastructure package.
2.  Application/use-case code may depend on domain types and define the
    ports it needs.
3.  Adapters implement ports. Infrastructure dependencies point inward.
4.  HTTP handlers translate HTTP requests into application commands and
    application results into HTTP responses. They must not contain
    business rules.
5.  PostgreSQL records and generated SQLC types must not leak into
    domain entities or application use cases.
6.  HTTP request/response DTOs must not be used as domain entities.
7.  Keep feature modules cohesive and feature-oriented.
8.  Do not create generic `inbound` / `outbound` directories. Use
    feature-local `adapter/http` and `adapter/postgres` directories.
9.  Avoid unnecessary interfaces. Define ports at the application
    boundary when an external dependency needs to be abstracted or
    tested.
10. Do not introduce microservices, Kafka, Redis, Temporal, Kubernetes,
    or a message broker in the initial product.
11. Use explicit dependency injection and constructors. Avoid a global
    service locator.
12. Cross-module collaboration must use deliberate public application
    interfaces or domain-independent contracts. Do not import another
    module's repository implementation.

### Suggested repository layout

``` text
hotel-management/
├── cmd/
│   └── hotel/
│       └── main.go
├── internal/
│   ├── identity/
│   │   ├── domain/
│   │   ├── application/
│   │   ├── adapter/
│   │   │   ├── http/
│   │   │   └── postgres/
│   │   └── module.go
│   ├── room/
│   │   ├── domain/
│   │   ├── application/
│   │   ├── adapter/
│   │   │   ├── http/
│   │   │   └── postgres/
│   │   └── module.go
│   ├── guest/
│   ├── reservation/
│   ├── stay/
│   ├── billing/
│   ├── payment/
│   ├── housekeeping/
│   ├── reporting/
│   └── audit/
├── platform/
│   ├── config/
│   ├── database/
│   ├── httpserver/
│   ├── logger/
│   └── security/
├── db/
│   ├── migrations/
│   └── queries/
├── api/
│   └── openapi.yaml
├── web/
├── mobile/
├── deployments/
│   ├── docker/
│   └── scripts/
├── docs/
├── Makefile
├── Dockerfile
├── docker-compose.yml
└── README.md
```

The layout may be refined, but preserve the architectural boundaries.

### Example feature internals

``` text
internal/reservation/
├── domain/
│   ├── reservation.go
│   ├── status.go
│   ├── policy.go
│   └── errors.go
├── application/
│   ├── create_reservation.go
│   ├── modify_reservation.go
│   ├── cancel_reservation.go
│   ├── get_reservation.go
│   └── ports.go
├── adapter/
│   ├── http/
│   │   ├── handler.go
│   │   ├── request.go
│   │   └── response.go
│   └── postgres/
│       └── repository.go
└── module.go
```

------------------------------------------------------------------------

## 3. Technology stack

Use stable, mutually compatible versions and pin dependencies.

### Backend

-   Go.
-   Chi (`github.com/go-chi/chi/v5`) for HTTP routing and middleware.
-   PostgreSQL.
-   SQLC for type-safe SQL access.
-   A PostgreSQL driver supported by SQLC and the chosen database layer
    (prefer `pgx`).
-   Database migrations using a well-maintained migration tool.
-   Structured logchig using Go's `slog` or another standard structured
    logger.
-   Password hashing with Argon2id.
-   JWT access tokens and securely managed refresh tokens, or another
    well-designed session approach.
-   OpenAPI 3.x as the API contract.

Do not use GORM by default. Prefer explicit SQL and SQLC.

### Web

-   React.
-   TypeScript.
-   Vite.
-   Material UI (MUI).
-   React Router.
-   A query/cache library such as TanStack Query.
-   A form library and schema validation library where useful.
-   Responsive layouts suitable for desktop, tablet, and mobile browser
    use.

### Android

-   React Native with Expo.
-   TypeScript.
-   React Navigation or Expo Router.
-   A consistent component system and form validation.
-   Secure token storage using an appropriate platform secure-storage
    library.
-   API client generated from OpenAPI where practical.

### Shared API contract

Maintain `api/openapi.yaml` as the contract. Generate TypeScript API
types/clients for both clients where practical. Avoid separately
hand-maintaining duplicate API definitions.

------------------------------------------------------------------------

## 4. Functional requirements

### 4.1 Authentication and authorization

Implement:

-   Lochi and logout.
-   Secure password hashing.
-   Refresh-token rotation and revocation.
-   Current-user profile endpoint.
-   Role-based access control.
-   Account activation/deactivation.
-   Password change and admin password reset.
-   Lochi throttling or rate limiting.
-   Audit important security events.

Initial roles:

-   **Administrator:** full access, staff management, settings.
-   **Manager:** operational and reporting access.
-   **Receptionist:** guests, reservations, check-in/out, payments.
-   **Housekeeping:** assigned room status and housekeeping updates.

Authorization must be enforced in the backend, not merely by hiding UI
controls.

### 4.2 Dashboard

Show:

-   Total rooms.
-   Available rooms.
-   Occupied rooms.
-   Reserved/expected arrivals.
-   Rooms requiring cleaning.
-   Today's check-ins.
-   Today's check-outs.
-   Today's collection.
-   Current occupancy percentage.

Dashboard values must be calculated from persisted data. Define the
exact meaning of each status and metric.

### 4.3 Room and room-type management

Support:

-   Create, edit, deactivate room types.
-   Create, edit, deactivate physical rooms.
-   Room number/name.
-   Floor or building section (optional).
-   Room type.
-   Capacity/adult and child limits.
-   Standard tariff.
-   Operational status.
-   Notes.

Suggested room operational statuses:

-   `available`
-   `occupied`
-   `dirty`
-   `cleaning`
-   `maintenance`
-   `out_of_service`

Do not confuse operational status with reservation availability. A room
may be operationally available but reserved for a future date.

### 4.4 Guest management

Support:

-   Guest name.
-   Phone number.
-   Email (optional).
-   Address (optional).
-   Country/nationality where required.
-   ID document type and masked/reference number where legally
    appropriate.
-   Notes.
-   Search by name, phone, or guest reference.

Collect only information genuinely required by the hotel. Protect guest
personal information and avoid exposing full identity-document data in
logs or reports.

### 4.5 Reservations

Support:

-   Walk-in reservation.
-   Advance reservation.
-   Guest selection or creation.
-   Check-in and check-out dates/times.
-   One or more rooms per reservation.
-   Number of adults and children.
-   Rate/price snapshot at booking time.
-   Discount, subject to permission.
-   Booking source (walk-in, phone, website, other).
-   Reservation notes.
-   Confirmation/reference number.
-   Modification and cancellation with reason.
-   Reservation status history.

Suggested reservation statuses:

-   `pending`
-   `confirmed`
-   `checked_in`
-   `checked_out`
-   `cancelled`
-   `no_show`

Use half-open date intervals `[check_in, check_out)` for room occupancy.
A guest checking out on a date should not block a new guest checking in
on that same date, subject to the hotel's configured times and
operational rules.

**Concurrency is critical:** two staff members must not be able to
reserve the same room for overlapping periods. A simple availability
read followed by an insert is insufficient. Enforce this safely in
PostgreSQL, preferably with a suitable exclusion constraint using a
date/timestamp range and a transaction. If using a constraint that
requires an extension, include and document the migration. Translate
constraint violations into a clear `ROOM_UNAVAILABLE` application error.

Do not rely only on application-level checks.

### 4.6 Check-in and check-out

Check-in should:

-   Verify reservation and guest information.
-   Verify room operational status.
-   Confirm room assignment.
-   Record actual check-in timestamp and staff user.
-   Change room operational status to occupied.
-   Prevent duplicate check-in.

Check-out should:

-   Calculate outstanding bill.
-   Record actual check-out timestamp and staff user.
-   Ensure required payment/settlement policy is satisfied, with manager
    override if configured.
-   Mark the room dirty or awaiting housekeeping.
-   Prevent duplicate check-out.

Use transactions for multi-step state changes.

### 4.7 Billing and invoices

Support:

-   Room charges.
-   Extra-person charges where configured.
-   Food/other service charges as optional line items.
-   Discounts with permissions and audit trail.
-   Tax configuration.
-   Invoice number generation.
-   Invoice line items.
-   Subtotal, discount, tax, total, amount paid, and balance.
-   Printable invoice/receipt.

Store money as integer minor units (paise for INR), never floating-point
values. Store the currency code with financial records.

Do not hard-code a GST rate. Make tax configuration explicit and
configurable. Do not claim legal/accounting compliance without
validation by a qualified local accountant.

### 4.8 Payments

Support recording:

-   Cash.
-   UPI.
-   Card (record only payment method and external reference; never store
    card credentials).
-   Bank transfer.
-   Other.

Support partial payments, multiple payments per invoice, refunds/voids
with permission and audit history. Do not silently overwrite or delete
completed financial transactions. Payment gateway integration is out of
scope for the free first release; design a port so a provider can be
added later.

### 4.9 Housekeeping and maintenance

Support:

-   Room cleaning status.
-   Assigning housekeeping staff (optional).
-   Mark clean / inspected.
-   Maintenance issue and notes.
-   Out-of-service rooms.
-   Status history with actor and timestamp.

### 4.10 Reports

Initial reports:

-   Daily arrivals and departures.
-   Current occupancy.
-   Occupancy by date range.
-   Revenue/collections by date range.
-   Outstanding balances.
-   Payment-method summary.
-   Room status report.

Clearly distinguish revenue, invoiced amount, and cash/UPI/card
collections. Use consistent date and time-zone boundaries.

### 4.11 Hotel settings

Configurable:

-   Hotel name and contact details.
-   Address.
-   Logo (optional).
-   Time zone.
-   Currency.
-   Check-in and check-out times.
-   Invoice prefix/numbering settings.
-   Tax configuration.
-   Room tariff defaults.
-   Cancellation/no-show policy text.

------------------------------------------------------------------------

## 5. Data model guidance

Create normalized PostgreSQL migrations. Review the schema before
implementing all endpoints.

Initial tables (adjust based on the domain model):

``` text
users
roles
user_roles
refresh_tokens
room_types
rooms
guests
reservations
reservation_rooms
reservation_status_history
stays
invoices
invoice_items
payments
payment_refunds
housekeeping_tasks
maintenance_issues
room_status_history
hotel_settings
audit_logs
```

Important constraints and conventions:

-   Use UUID primary keys unless there is a strong reason not to.
-   Use foreign keys and appropriate unique constraints.
-   Add indexes for common search and date-range queries.
-   Use `created_at`, `updated_at`, and actor IDs where appropriate.
-   Store timestamps as `timestamptz`.
-   Use `Asia/Kolkata` as the initial configured hotel time zone, but
    store timestamps in a time-zone-safe form.
-   Use integer minor units for money.
-   Use soft deletion/deactivation only where appropriate. Do not
    soft-delete financial history.
-   Add optimistic concurrency/versioning where concurrent editing could
    overwrite important data.
-   Add audit records for reservation changes, discounts, payments,
    refunds, user/role changes, and settings changes.
-   Use database transactions for operations that change multiple
    related records.

Do not create tables merely because they appear in this list. Establish
ownership and relationships first, and document important decisions.

------------------------------------------------------------------------

## 6. API design

Use versioned REST endpoints under `/api/v1`.

Suggested endpoints:

``` text
POST   /api/v1/auth/lochi
POST   /api/v1/auth/refresh
POST   /api/v1/auth/logout
GET    /api/v1/auth/me

GET    /api/v1/dashboard

GET    /api/v1/rooms
POST   /api/v1/rooms
GET    /api/v1/rooms/{id}
PATCH  /api/v1/rooms/{id}
GET    /api/v1/room-types
POST   /api/v1/room-types

GET    /api/v1/guests
POST   /api/v1/guests
GET    /api/v1/guests/{id}
PATCH  /api/v1/guests/{id}

GET    /api/v1/reservations
POST   /api/v1/reservations
GET    /api/v1/reservations/{id}
PATCH  /api/v1/reservations/{id}
POST   /api/v1/reservations/{id}/cancel
POST   /api/v1/reservations/{id}/check-in
POST   /api/v1/reservations/{id}/check-out

GET    /api/v1/availability
GET    /api/v1/invoices
GET    /api/v1/invoices/{id}
POST   /api/v1/invoices/{id}/payments
POST   /api/v1/payments/{id}/refund

GET    /api/v1/housekeeping/tasks
POST   /api/v1/housekeeping/tasks
PATCH  /api/v1/housekeeping/tasks/{id}

GET    /api/v1/reports/occupancy
GET    /api/v1/reports/revenue
GET    /api/v1/reports/collections

GET    /api/v1/settings
PATCH  /api/v1/settings
```

Use consistent response envelopes and error codes. Validate inputs at
the HTTP boundary and enforce business invariants again in the
domain/application layer.

Add pachiation, filtering, sorting allowlists, and sensible request-size
limits. Do not expose SQL errors or internal stack traces to clients.

------------------------------------------------------------------------

## 7. User experience requirements

### Web application

Build a responsive staff dashboard with:

-   Left navigation/sidebar on desktop.
-   Mobile-friendly navigation.
-   Dashboard cards.
-   Room status board.
-   Reservation calendar/list.
-   Searchable guest and reservation tables.
-   Clear check-in/check-out workflows.
-   Billing and invoice views.
-   Reports and settings.
-   Loading, empty, validation, and error states.
-   Confirmation for destructive or financial actions.

The room board should make room status immediately understandable
without relying only on color. Include text labels/icons for
accessibility.

### Android application

Prioritize front-desk and housekeeping workflows:

-   Lochi.
-   Dashboard.
-   Room status.
-   Search rooms and guests.
-   Create walk-in reservation.
-   View reservation details.
-   Check-in/check-out.
-   Record payment.
-   Update housekeeping status.

Use the same API and authorization rules as web. Store tokens securely.
Do not put secrets in the app bundle.

The first release is online-first. Show a clear network error and retry
action when the backend cannot be reached. Do not pretend an offline
write has succeeded.

### Design system

Use a clean, practical hotel operations interface. Prefer readable
typography, high contrast, consistent spacing, accessible controls, and
restrained colors. Avoid decorative UI that slows down front-desk tasks.

------------------------------------------------------------------------

## 8. Security and privacy

Implement:

-   HTTPS in deployed environments.
-   Argon2id password hashing with suitable parameters.
-   Secure refresh-token storage and rotation.
-   Role-based authorization on every protected backend operation.
-   CORS allowlist for the deployed web orichi.
-   Rate limiting for lochi and sensitive endpoints.
-   Request validation and body-size limits.
-   Parameterized SQL only.
-   Secrets from environment variables or a secrets mechanism, never
    committed to Git.
-   Redaction of passwords, tokens, identity-document data, and
    sensitive personal data in logs.
-   Audit trails for sensitive actions.
-   Database least-privilege credentials.
-   Automated database backups and tested restore procedure.

Do not store payment card data. Do not expose guest identity details in
general reports or logs.

------------------------------------------------------------------------

## 9. Free-first deployment

Target **₹0 recurring infrastructure cost**, but do not promise that
free hosting is guaranteed or production-grade.

Preferred initial deployment:

-   One eligible always-free Linux VM if capacity and account
    eligibility permit.
-   Docker Compose.
-   Go API container.
-   PostgreSQL container with a persistent volume.
-   Caddy reverse proxy for HTTPS.
-   React web build served as static files, either by Caddy or a free
    static hosting tier.
-   Android APK distributed directly to authorized staff initially.
-   GitHub repository and CI using free allowances.
-   Backups copied to a separate location; do not keep the only backup
    on the same VM.

Keep the deployment portable so the app can move to another Linux VM
without code changes.

### Docker Compose services

Initially keep the deployment small:

``` text
caddy
api
postgres
```

Do not expose PostgreSQL publicly. Persist its data. Add health checks
and restart policies. Use environment variables for configuration.
Provide a documented backup and restore script.

If free VM capacity is unavailable, document alternatives and their
limits rather than silently choosing a paid service.

### Cost caveats

The software stack is open source/free to use. Costs may still arise
for:

-   Domain registration.
-   Google Play developer registration if Play Store distribution is
    desired.
-   SMS/WhatsApp messachig.
-   Payment gateway transaction fees.
-   External backup/storage beyond free allowances.
-   Hosting if free-tier eligibility or capacity changes.

Do not integrate paid services into the core workflows.

------------------------------------------------------------------------

## 10. Testing requirements

Testing is part of implementation, not a final optional task.

### Backend

-   Domain unit tests.
-   Application use-case tests with fake ports.
-   PostgreSQL adapter integration tests against real PostgreSQL.
-   HTTP handler tests.
-   Authentication and authorization tests.
-   Migration tests.
-   Reservation overlap and concurrency tests.
-   Payment and invoice calculation tests.
-   Check-in/check-out state transition tests.

### Critical reservation tests

At minimum verify:

1.  Two non-overlapping reservations for the same room succeed.
2.  Two overlapping reservations for the same room cannot both succeed.
3.  Same-day checkout/check-in behaves according to the half-open
    interval rule.
4.  Cancelled reservations no longer block availability.
5.  A maintenance/out-of-service room cannot be allocated.
6.  Concurrent requests cannot oversell a room.
7.  A failed transaction leaves no partial reservation records.

### Web and Android

-   Component tests for important forms and workflows.
-   API client tests where useful.
-   End-to-end smoke test for lochi and a basic reservation flow.
-   Verify permission-based UI behavior, while remembering backend
    authorization is authoritative.

### Quality gates

Before considering a phase complete:

-   Run formatter.
-   Run static analysis/linter.
-   Run unit tests.
-   Run relevant integration tests.
-   Build the backend.
-   Build the web app.
-   Type-check both TypeScript projects.
-   Record any test that cannot run and why.

------------------------------------------------------------------------

## 11. Implementation phases

Build in this order. Keep the repository runnable after each phase.

### Phase 0 --- Repository and architecture foundation

Deliver:

-   Repository layout.
-   Go module.
-   React web app.
-   Expo Android app.
-   PostgreSQL Docker Compose setup.
-   Migration tool and first migration.
-   OpenAPI skeleton.
-   Configuration and structured logchig.
-   Health/readiness endpoints.
-   Makefile with common commands.
-   README with local setup.

Acceptance criteria:

-   A developer can start PostgreSQL and the API locally.
-   Web app starts locally.
-   Android app starts in Expo.
-   API health endpoint works.
-   No secrets are committed.

### Phase 1 --- Identity and staff access

Deliver:

-   User and role schema.
-   Lochi, refresh, logout, current-user APIs.
-   Password hashing.
-   Backend RBAC middleware/policies.
-   Web lochi and protected routes.
-   Android lochi and protected navigation.
-   Seed command for the first administrator, without a hard-coded
    production password.

Acceptance criteria:

-   Admin can log in on both clients.
-   Unauthorized users cannot access protected APIs.
-   Role restrictions are tested.

### Phase 2 --- Room and guest management

Deliver:

-   Room types and rooms.
-   Room status.
-   Guest create/search/update.
-   Web room board and guest screens.
-   Android room list and guest search.

Acceptance criteria:

-   Admin can configure rooms and room types.
-   Staff can find and register guests.
-   Room operational status is visible on both clients.

### Phase 3 --- Reservations and availability

Deliver:

-   Availability search.
-   Walk-in and advance reservations.
-   Room allocation.
-   Reservation list/details.
-   Modify/cancel.
-   Concurrency-safe database enforcement.
-   Reservation history.
-   Web and Android booking workflows.

Acceptance criteria:

-   Overlapping room reservations are reliably prevented at database
    level.
-   Both clients show consistent reservation state.
-   Cancellation and modification rules are tested.

### Phase 4 --- Stay operations

Deliver:

-   Check-in.
-   Check-out.
-   Stay records.
-   Room status transitions.
-   Housekeeping tasks.
-   Maintenance/out-of-service workflow.

Acceptance criteria:

-   Check-in/out are transactional and cannot be duplicated.
-   Checkout moves the room into the configured housekeeping state.

### Phase 5 --- Billing and reports

Deliver:

-   Invoice and invoice items.
-   Configurable taxes and discounts.
-   Payment recording.
-   Partial payment and balance tracking.
-   Refund/void workflow.
-   Printable invoice/receipt.
-   Occupancy and collection reports.

Acceptance criteria:

-   Financial calculations use integer minor units.
-   Completed payments are not silently overwritten or deleted.
-   Reports clearly distinguish billed revenue from collections.

### Phase 6 --- Production readiness

Deliver:

-   Production Docker images.
-   Caddy HTTPS configuration.
-   Secure environment configuration.
-   Database backup and restore scripts.
-   Logchig and basic monitoring.
-   CI pipeline.
-   Deployment guide.
-   Android APK build and installation guide.
-   Operational runbook.

Acceptance criteria:

-   A clean deployment can be reproduced from documentation.
-   Backup restore is tested.
-   PostgreSQL is not publicly exposed.
-   Web and Android clients can use the deployed API.

------------------------------------------------------------------------

## 12. Development workflow for Antigravity

Follow this workflow:

1.  Inspect the existing repository before chanchig files.
2.  If the repository is empty, scaffold the structure in Phase 0.
3.  Create `docs/architecture.md` describing module boundaries,
    dependency rules, and dependency wiring.
4.  Create `docs/decisions/` for short architecture decision records
    when a non-obvious decision is made.
5.  Implement one phase at a time.
6.  Before implementing a feature, identify its domain model, use cases,
    ports, adapters, migration, API contract, and client screens.
7.  Implement the backend use case and tests before wiring the UI.
8.  Update OpenAPI whenever an endpoint changes.
9.  Generate or update TypeScript clients after API contract changes.
10. Run tests and builds after each meaningful change.
11. Fix failures rather than suppressing or skipping tests.
12. Update README and progress tracking.

Maintain `docs/implementation-plan.md` with checkboxes and update it as
work progresses. Maintain `docs/known-issues.md` for genuine outstanding
issues.

### Agent behavior rules

-   Do not only produce plans; write and modify the actual code.
-   Do not claim a feature is complete unless its implementation and
    tests exist.
-   Do not leave placeholder handlers that return fake success.
-   Do not use in-memory storage as the production persistence layer.
-   Do not hard-code hotel details, credentials, room counts, tax rates,
    or prices.
-   Do not add paid dependencies or external services without
    documenting the cost and obtaining approval.
-   Do not over-enchieer.
-   Prefer small, reviewable changes.
-   Preserve working behavior when refactoring.
-   Ask the owner only when a decision materially affects product
    behavior, legal requirements, or data migration. Otherwise choose a
    safe configurable default and document it.
-   Never put secrets or real guest information in test fixtures or
    source control.

------------------------------------------------------------------------

## 13. Initial commands and developer experience

Provide a Makefile with commands equivalent to:

``` makefile
make dev
make test
make test-integration
make lint
make generate
make migrate-up
make migrate-down
make seed-admin
make build
make web
make mobile
```

The exact command implementations should match the chosen tools.

The README must explain:

-   Prerequisites.
-   Environment variables.
-   Starting PostgreSQL.
-   Running migrations.
-   Starting the Go API.
-   Starting the web app.
-   Starting the Android app.
-   Running tests.
-   Generating SQLC code.
-   Building Android APK.
-   Production deployment.
-   Backup and restore.

Provide `.env.example` with safe placeholders only.

------------------------------------------------------------------------

## 14. Definition of done for the first usable release

The first usable release is complete only when:

-   An administrator can create staff accounts and assign roles.
-   Staff can configure rooms and room types.
-   Staff can register and search guests.
-   Staff can create walk-in and advance reservations.
-   The system prevents overlapping reservations under concurrent
    requests.
-   Staff can check guests in and out.
-   Staff can record payments and produce an invoice/receipt.
-   Housekeeping can update room cleaning status.
-   Managers can see basic occupancy and collection reports.
-   All core workflows work from the web app.
-   The main front-desk workflows work from Android.
-   Backend authorization is enforced and tested.
-   Database backup and restore are documented and tested.
-   The project can be deployed using the documented free-first setup.

------------------------------------------------------------------------

## 15. First task to execute

**Start with Phase 0 only.**

Inspect the repository, then:

1.  Create the backend, web, mobile, database, API, and deployment
    foundations.
2.  Add the initial PostgreSQL health/readiness integration.
3.  Add configuration validation and structured logchig.
4.  Add the OpenAPI skeleton.
5.  Add a minimal web landing/lochi shell and Android app shell.
6.  Add Docker Compose, Makefile, `.env.example`, and README.
7.  Add architecture documentation and the implementation checklist.
8.  Run formatting, tests, and builds.
9.  Fix all failures.
10. Summarize files created, commands run, test results, and the exact
    next task.

Do not implement all business modules in Phase 0. Once Phase 0 is
verified, proceed phase-by-phase through the roadmap, continuing to
build the actual application.

**Final architectural objective:** one maintainable Go modular monolith
using Hexagonal Architecture, one PostgreSQL database, one web client,
one Android client, and no mandatory paid infrastructure.
