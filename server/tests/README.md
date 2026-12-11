
# Backend tests (TaskTracker)

## Structure

- `server/internal/.../*_test.go` — unit tests (Go, рядом с production-кодом).
  - `pkg/parser/*_test.go` — parser/SQLGenerator.
  - `internal/service/board_service_test.go` — BoardService (моки репозиториев/UoW).
  - `internal/handlers/board_handler_test.go` — HTTP handlers (httptest + Gin + mock service).
  - `internal/handlers/middleware/*_test.go` — JWT middleware / role checks.
  - `internal/router/*_test.go` — route policies / validation.
  - `pkg/utils/jwt_test.go` — JWT generation/parsing.
- `server/tests/integration/` — integration tests (real PostgreSQL, build tag `integration`).
  - `setup_test.go` — DB connection guard (`task_tracker_test` only), cleanup helpers.
  - `fixtures_test.go` — shared fixtures/assertions.
  - `board_repository_test.go` — repository/DB CRUD + constraints.
  - `distribution_test.go` — DSL -> AST/JSONB -> SQL distribution (real DB).
  - `board_service_test.go` — service + UoW + repos + parser + real DB.
  - `board_api_test.go` — real Gin router/handlers/services + real DB (httptest).

## Test DB safety

Integration tests refuse to run unless:
- `TEST_DATABASE_DSN` is set;
- DSN points to `task_tracker_test`;
- `SELECT current_database()` returns `task_tracker_test`.

They never use the working DB. Each fixture registers cleanup (`t.Cleanup`) and uses unique IDs.

## Run

From `server/`:

```bash
# Unit tests
go test ./... -count=1

# Integration tests (requires prepared task_tracker_test DB)
export TEST_DATABASE_DSN='postgres://<user>:<pass>@<host>:5432/task_tracker_test?sslmode=disable'
go test -tags=integration ./tests/integration -v -count=1

# Coverage
go test ./... -coverprofile=../coverage_unit.out -count=1
go tool cover -func=../coverage_unit.out
go tool cover -html=../coverage_unit.out -o ../coverage_unit.html
```

## Prepare test DB (Docker, local)

```bash
# from repo root; uses local docker postgres container and .env user
docker exec task-tracker-postgres sh -c 'dropdb -U "$POSTGRES_USER" task_tracker_test' || true
docker exec task-tracker-postgres sh -c 'createdb -U "$POSTGRES_USER" task_tracker_test'
docker exec -i task-tracker-postgres sh -c 'psql -U "$POSTGRES_USER" -d task_tracker_test' < database/migrations/000001_initial_schema.up.sql
# grant privileges to app DB user (see .env DB_USER)
```

## Notes

- Integration tests do not use SQLite/Testcontainers; they use real PostgreSQL 16.
- Do not point DSN to production/working DB.
- `board_api_test.go` checks real auth/role middleware behavior, including 400 for invalid DSL and role-based access.
