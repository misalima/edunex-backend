# EduNex backend

Go API for a pedagogical coordinator: upload lesson plans, then review them asynchronously against the BNCC. The Next.js client is a separate private repository.

## Stack

Go 1.24.2 (module `github.com/misalima/edunex-backend`), Echo, GORM, PostgreSQL 15, Supabase Auth (local ES256 JWT check) and Storage, Groq, gorilla/websocket. Analysis jobs live in Postgres (`LISTEN/NOTIFY`, polling fallback, `FOR UPDATE SKIP LOCKED`). There is no separate queue broker and no migration tool.

## Rules that are easy to break

`internal/core` is the domain and must not import `internal/api` or `internal/infra`. Handlers call primary ports; infra implements secondary ports. New wiring goes in `internal/api/container` (`sync.Once` getters).

Auth is middleware only. `AuthMiddleware` checks the Supabase bearer token and sets `user_id` on the Echo context. Services take that id; they do not parse JWTs. Lesson-plan reads, signed URLs, and re-analysis are owner-only; an admin list uses a nil user filter in `LessonPlanService`. WebSocket clients authenticate with a single-use ticket from `POST /api/v1/ws/ticket`, never with the JWT in the URL.

The Groq prompt (`internal/infra/ai/prompt.go`) must keep answering in Brazilian Portuguese and scoring BNCC alignment. Grade labels such as `1ª SÉRIE` and sample lesson-plan text in DTOs and tests are product data.

`config/postgres/init.sql` is applied only when the Compose Postgres volume is created. Later schema edits do not reach an existing volume until it is recreated.

## Commands

```bash
cp .env.example .env
docker compose up -d postgres   # or `docker compose up -d` for API + database
make run                        # go run ./cmd/app (loads .env; DB_HOST=localhost)
make test                       # go test ./... -v
make test-cover
make lint                       # golangci-lint, same family of check as CI
make build
make mockgen                    # after editing the primary ports listed in the Makefile
```

`DB_HOST` is `localhost` for a local API and `postgres` inside Compose. The model variable is `GROQ_MODEL`. CI (`.github/workflows/ci.yml`) runs tests, golangci-lint, and `go build ./...` on Go 1.24.2.

Swagger comments start at `cmd/app/main.go`. After changing them, regenerate with `swag init -g cmd/app/main.go -o docs`. Do not hand-edit `docs/docs.go`, `docs/swagger.json`, or `docs/swagger.yaml`.

Only comment on code when necessary, and comments in pt-BR only. 

## Read when the task needs it

- `ARCHITECTURE.md` — layers, auth flow, ADRs.
- `README.md` — setup and current scope.
- `docs/JOB_QUEUE_IMPLEMENTATION.md` — workers, claim, retry, stale `processing` cleanup.
- `Makefile` — targets above.
