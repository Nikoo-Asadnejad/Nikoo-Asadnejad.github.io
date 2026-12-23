# Portfolio backend — Phase 2

Go API, PostgreSQL (GORM), Redis cache-aside and Clean Architecture with vertical application slices and separate command/read repositories. See [plan.md](plan.md) for the architecture. This service is independent of the existing frontend; no frontend files are changed.

## Run locally

From this directory, with Docker running and Docker Compose v2 installed:

```sh
docker compose up --build -d
docker compose logs migrate seed api
curl http://localhost:8080/health/ready
curl 'http://localhost:8080/api/v1/projects?limit=10'
curl http://localhost:8080/api/v1/cheat-sheets/linux
```

Compose runs migrations and the repeatable seed before the API. Only the API is exposed on loopback. `docker compose down` stops it without deleting the database volume. The first build needs internet access to download the pinned Go dependencies and container images. Until those dependencies are resolved, run `go mod tidy` locally to generate `go.sum`; commit the resolved lockfile when available. The Docker build resolves the dependency graph in its build stage.

For Go development with independently running PostgreSQL and Redis: copy `.env.example` to `.env`, export its values in your shell, run `go mod tidy`, then `go run ./cmd/migrate`, `go run ./cmd/seed`, and `go run ./cmd/api`. Do not run `AutoMigrate`. PostgreSQL is required for readiness; Redis outages are degraded but public reads fall back to PostgreSQL.

## HTTP contract

[OpenAPI](api/openapi.yaml) documents public routes. `GET /api/v1/{projects,articles,cheat-sheets}` returns `{items,page,limit,total}`. Featured project/article routes use the same envelope. Other section endpoints return a JSON collection or singleton, as documented. Filter using `page`, `limit` (1–100) and `search`. A public content response has an ETag and a short cache lifetime; private inquiry responses are never publicly cached. Dates retain their actual source precision.

```sh
curl -X POST http://localhost:8080/api/v1/inquiries \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: demo-001' \
  -d '{"name":"Example","email":"visitor@example.com","subject":"Hello","message":"This is a test contact message."}'
```

This stores a message and notification job. SMTP is deliberately disabled in default Compose configuration; jobs remain pending until configured. Configure `SMTP_ADDR`, `SMTP_USER`, `SMTP_PASSWORD`, `MAIL_FROM`, and `MAIL_TO` for a STARTTLS-capable server. The worker retries delivery with leases and capped attempts. A successful response means persistence, not mail delivery. A stable Message-ID helps deduplication but SMTP is at-least-once. Inquiry submissions have input validation, a honeypot, bounded per-process IP rate limiting and optional idempotency keys retained for 24 hours. Behind a reverse proxy, configure trusted client IP handling / edge rate limiting before scaling beyond one instance.

## Content and data

`seed/content.json` is a deterministic fixture generated from the existing public website using `scripts/export-content.cjs` (requires the frontend's existing TypeScript install). Regenerate explicitly using `node scripts/export-content.cjs`; the script only reads frontend data. The seed uses stable IDs and never overwrites existing records. No article bodies or dates were invented. The site-relative media URLs refer to assets hosted by the public website. Cheat-sheet Markdown is stored as the source of truth in PostgreSQL; derived section and count DTOs are produced by a parser supporting the existing document structure. Raw content is not rendered as executable HTML by the backend.

Domain roots: Profile, Project, Article, Skill, Resume, CheatSheet and Inquiry. Resume owns experiences, education, courses, links, language and skill groups. Cross-root references use IDs and database foreign keys. GORM models and transactions live under `internal/infrastructure/persistence/postgres`. The application is organized by feature in `internal/application/features/<feature>/`; each use case has its own file, typed handler, and narrow read port (DTOs are kept with the feature/use case). Shared cache behavior lives in `internal/application/caching`, shared command transaction behavior in `internal/application/command`, and typed pagination/public freshness in `internal/application/query`. The composition root injects use case functions into feature-specific HTTP route adapters. No HTTP handler calls Redis or a read repository; readiness is also an application use case. Read projections and aggregate repositories are split by feature in PostgreSQL infrastructure. Redis caches public DTOs only; the transactionally enqueued invalidation job changes the global generation after commit. Stale cache reads can exist briefly while invalidation is pending.

Phase 3: protected admin HTTP endpoints and UI are intentionally deferred. Application content-save use cases and write repository ports are available for the eventual authenticated admin handlers. Go 1.24's standard `net/http` router is used instead of the proposed Chi dependency; it supports method-specific routes and literal-over-parameter precedence directly.

## Verification

```sh
make setup
make check
```

To run integration tests against **dedicated disposable** PostgreSQL and Redis instances, set `TEST_DATABASE_URL` and `TEST_REDIS_URL` (the integration suite applies migrations and deletes test records; never point it at production) and run `make integration`. Tests without those variables skip external dependencies. The pure-package tests cover seed validity, route matching, domain rules, Markdown, architecture boundaries, and cache invalidation races.

## Backup and restore

```sh
docker compose exec -T postgres pg_dump -U portfolio -d portfolio -Fc > portfolio-backup.dump
# Restore to a new database, never overwrite the live one as a verification step.
docker compose exec -T postgres createdb -U portfolio portfolio_restore
docker compose exec -T postgres pg_restore -U portfolio -d portfolio_restore < portfolio-backup.dump
docker compose exec -T postgres psql -U portfolio -d portfolio_restore -c 'SELECT count(*) FROM projects;'
```

Check records and run API smoke tests against the restored database before relying on recovery. Redis does not need backup; allow it to repopulate. Protect database backups because they may contain private inquiries. Do not expose PostgreSQL or Redis to the internet. Configure TLS, secrets, mail, rate limiting, backup retention and observability at deployment time. No deployment is performed by this project.
