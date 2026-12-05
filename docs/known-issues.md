# Known Issues & Environment Notes

Record genuine outstanding issues, skipped tests, and environment limitations here.

## Resolved
- **Live PostgreSQL & Concurrency Tests:** Verified against Docker PostgreSQL 16 (`00001`–`00006` migrations, 8-goroutine reservation exclusion test, and live backup/restore drill all pass).

## Open Notes
- **Local macOS port 5432 conflict:** On machines already running a host PostgreSQL on port `5432`, set `POSTGRES_PORT=5433` and update `DATABASE_URL` in `.env` (not committed).
- **Optional linters (`staticcheck` / `golangci-lint`):** Install Go-1.24+-compatible versions locally if desired; CI runs `gofmt` + `go vet` + `-race` integration tests on every push/PR.
- **Expo transitive npm advisories:** Review `mobile/` transitive Expo SDK dependencies before public distribution.
