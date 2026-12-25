# Portfolio backend — Phase 2

Go API, PostgreSQL (GORM), Redis cache-aside and Clean Architecture with vertical application slices and separate command/read repositories. See [plan.md](plan.md) for the architecture. This service is independent of the existing frontend; no frontend files are changed.

## Run locally

From this directory, with Docker running and Docker Compose v2 installed:

```sh
docker compose up --build -d
docker compose logs migrate api
curl http://localhost:8080/health/ready
curl 'http://localhost:8080/api/v1/projects?limit=10'
curl http://localhost:8080/api/v1/cheat-sheets/linux
```

Compose runs migrations (including the initial content seed) before the API. Only the API is exposed on loopback. `docker compose down` stops it without deleting the database volume. The first build needs internet access to download the pinned Go dependencies and container images. The resolved dependency graph is committed in `go.sum`. The Docker build resolves the dependency graph in its build stage.

For Go development with independently running PostgreSQL and Redis: copy `.env.example` to `.env`, export its values in your shell, run `go mod tidy`, then `go run ./cmd/migrate` and `go run ./cmd/api`. Do not run `AutoMigrate`. PostgreSQL is required for readiness; Redis outages are degraded but public reads fall back to PostgreSQL.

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

`seed/content.json` is the existing public website fixture, reconciled with `frontend/public/assets/nikoo-asadnejad-cv-preview.html` for the résumé and selected project data. The optional exporter `node scripts/export-content.cjs` reads the frontend TypeScript/Markdown sources instead of the CV; review differences before replacing this fixture. Do not regenerate an already released SQL migration. Migration `000008_seed_portfolio_content` contains a frozen snapshot of the CV preview and portfolio fixture. It seeds only empty aggregate tables, inserts owned records only for newly seeded roots, and links only existing matching seed IDs. Existing aggregate data is never overwritten or merged automatically. Downgrade preserves the content. The explicit `go run ./cmd/seed` command remains available for manual imports; it is not run at startup. The fixture uses stable IDs and never overwrites existing records. No article bodies or dates were invented. The site-relative media URLs refer to assets hosted by the public website. Cheat-sheet Markdown is stored as the source of truth in PostgreSQL; derived section and count DTOs are produced by a parser supporting the existing document structure. Raw content is not rendered as executable HTML by the backend.

Migration `000009_integer_ids` converts existing UUID primary keys and references to positive PostgreSQL `integer` identities, preserving records and relationships. New identities are allocated by the shared `portfolio_id_seq` database sequence; the first 999 values are reserved for deterministic seed/system identities. HTTP IDs are decimal strings to preserve client types. Legacy access tokens need refreshing or signing in again; opaque refresh hashes, idempotency keys and lease/correlation tokens are not database identities. Stop API writers before applying this migration and back up the database; automatic downgrade is intentionally refused.

Domain roots: Profile, Project, Article, Skill, Resume, CheatSheet, Inquiry, Contact, Link, User and Role. Contact and Link are independent roots. Resume owns experiences, education, courses, languages and skill-group metadata; it references Project, Skill, Contact and Link IDs. Profile also references Link IDs. Email/phone live only in Contact; public Profile compatibility fields resolve the first Resume Contact. Cross-root references use IDs and database foreign keys. GORM models and transactions live under `internal/infrastructure/persistence/postgres`. The application is organized by feature in `internal/application/features/<feature>/`; each use case has its own file, typed handler, and narrow read port (DTOs are kept with the feature/use case). Shared cache behavior lives in `internal/application/caching`, shared command transaction behavior in `internal/application/command`, and typed pagination/public freshness in `internal/application/query`. The composition root injects use case functions into feature-specific HTTP route adapters. No HTTP handler calls Redis or a read repository; readiness is also an application use case. Read projections and aggregate repositories are split by feature in PostgreSQL infrastructure. Redis caches public DTOs only; the transactionally enqueued invalidation job changes the global generation after commit. Stale cache reads can exist briefly while invalidation is pending.

Selected protected admin endpoints and JWT access login/logout are implemented as described below; the rest of Phase 3 remains planned. Application content-save use cases and write repository ports are available for the eventual authenticated admin handlers. Go 1.24's standard `net/http` router is used instead of the proposed Chi dependency; it supports method-specific routes and literal-over-parameter precedence directly.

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

## Admin API

Admin routes use `/api/v1/admin` and the [OpenAPI contract](api/openapi.yaml). Every use case enforces permissions; missing JWT configuration never enables anonymous writes. Apply all SQL migrations before starting this version. All Profile/Resume writes use their singleton root version; Resume children do not have independent versions. List/detail responses return private ETags; supply the quoted If-Match version on existing-root writes and on every child mutation, including create. Missing preconditions return 428, stale versions 409. Resume root updates preserve owned sections and independent references.

Implemented: CRUD for all roots; Resume experience/education/language/course and SkillGroup CRUD/order; publish/unpublish/archive and content ordering; summary/CV/project/skill replacements; contact/skill/link reference patches; focused Profile image/highlights/links; Skill autocomplete (`q`); article language/content modification fields; User/Role management and permissions; JWT/refresh/CSRF/password flows; validated asset upload; audit and durable rebuild-trigger jobs. Domain repositories remain infrastructure implementations, commands/queries/DTOs are split by feature, and public caching remains in the application layer.

### Configure authentication

Generate/provision an RSA key pair outside Git (at least 2048 bits) and set JWT_PRIVATE_KEY_FILE, JWT_PUBLIC_KEY_FILE, JWT_ISSUER, JWT_AUDIENCE, JWT_KEY_ID and CSRF_SECRET (at least 32 random bytes, shared across instances). Use COOKIE_SECURE=true for HTTPS. Set false only for local HTTP development. Allow the admin origin explicitly in ALLOWED_ORIGINS; credentialed CORS never uses wildcard origins. Missing key/CSRF configuration disables authentication; it does not weaken protection.

After migrations, run `go run ./cmd/bootstrap-admin` with ADMIN_USERNAME and ADMIN_PASSWORD supplied through secret input. Bootstrap requires an empty user store, creates the initial unrestricted Owner and never overwrites users. Passwords require 12–1024 bytes. In Compose, use the optional admin bootstrap profile and ignored secrets directory for key mounts. Do not retain bootstrap credentials in runtime configuration.

Browser flow:

1. GET `/api/v1/admin/auth/csrf` with cookies enabled; retain the returned csrfToken in memory.
2. POST `/api/v1/admin/auth/login` with JSON `{ "username": "nikoo", "password": "<password>" }`, the allowed Origin, X-CSRF-Token and cookie. The password is a placeholder, not a configured credential.
3. Keep the 15-minute access JWT in memory and send Authorization: Bearer on protected requests. The server stores only a hash of the opaque refresh token and sends its secret in a host-only HttpOnly SameSite=Strict cookie.
4. POST `/auth/refresh` with the cookie and CSRF/Origin proof to rotate it. Serialize refresh requests across cooperating tabs; reusing a consumed token revokes the family. Rotation does not extend its 7-day absolute expiry; idle expiry is 24 hours.
5. GET `/auth/me` for identity/permissions/password-change status. Forced-change accounts can inspect themselves/change password/log out but cannot manage content. Password and role/account changes invalidate access through PostgreSQL security-version checks.
6. POST `/auth/logout` uses cookie/CSRF proof and works after access expiry. `/auth/logout-all` revokes all current-account access through AuthVersion. Password changes require login again.

Login and refresh have bounded per-process attempt limits; login password verification also has a concurrency bound. Deploy trusted edge throttling when scaling. CSRF secrets must be consistent across instances. The current key adapter accepts one active signing key; replacing it requires re-login (multi-key rotation overlap is not implemented). Schedule expired-session/refresh cleanup and audit retention operationally; expiry cleanup cascades refresh lineage only after the family can no longer be valid.

### Content requests

Root CRUD uses `/projects`, `/articles`, `/cheat-sheets`, `/skills`, `/contacts`, `/links`, `/inquiries`, `/users`, `/roles`; singleton CRUD uses `/profile` and `/resume`. Child CRUD uses `/resume/{experiences,education,languages,courses}` and `/resume/skills/groups`. Public certificates remain Course projections. Read the updated ETag after each write.

Reference PATCH uses `{ "add": ["<existing-id>"], "remove": [] }`; Skill PATCH additionally requires groupId. Removing a reference never deletes its root. `GET /resume/references` returns selections and the Resume version. `GET/PATCH /profile/links` uses the Profile version. Root Contact owns email/phone and Link IDs; the first selected Resume Contact supplies backwards-compatible public Profile contact fields. Link display order belongs to each owner.

Resume section PUT bodies use `{ "value": ... }` for summary paragraphs, ordered Project IDs, complete SkillGroup selections and CV document URL; CV also supports previewUrl. Supply an explicit empty array when clearing a replaceable selection. Child/group reorder takes a complete ID array; root reorder takes changes with ID and expectedVersion. API schemas document the concrete payloads rather than a generic arbitrary-resource mutation.

### Assets, audit and publishing

POST `/assets` accepts raw PNG/JPEG/PDF bytes up to 5 MiB. Configure ASSET_DIRECTORY to an external directory/volume, ASSET_PUBLIC_BASE_URL to the separately served public URL and suitable filesystem permissions. Compose mounts an assets volume at `/var/lib/portfolio-assets`. The API does not serve these files itself; configure your asset server/CDN with correct content types, nosniff and safe PDF download behavior. Database failures remove the just-written file when possible; reconcile orphan files after crashes before garbage collection. Asset deletion is not exposed, so shared references cannot be accidentally removed through this API.

Public-content changes transactionally enqueue cache invalidation and a deduplicated rebuild request; draft-only Project/Article/CheatSheet changes do not. Configure BUILD_WEBHOOK_URL (HTTPS) and optional BUILD_WEBHOOK_SECRET to deliver triggers; unset leaves jobs pending without network calls. The worker sends a generation idempotency key and uses leased claims and capped retry. GET `/publishing/jobs` separates Pending/Triggered/Failed delivery from database save success. Triggered acknowledges webhook acceptance, not completion of the external build; inspect the provider to verify that the static website rebuilt successfully. No deployment occurs during implementation.

Success audits commit with mutations; denied authorization is recorded separately using redacted route/actor/target/request metadata. Credentials, token hashes and inquiry bodies are excluded. Migration 000002 preserves Link IDs and extracts Contact records but refuses automatic down migration because shared ownership cannot be collapsed safely; use a reviewed forward migration or backup restore. Configure retention, backups and recovery verification before production use.

Regenerate explicit API paths/DTO schemas with `python3 scripts/generate-openapi.py`, then run `make check`. Live database/Redis tests need dedicated TEST_DATABASE_URL/TEST_REDIS_URL; otherwise they skip. Docker runtime checks need an accessible daemon. No frontend files are changed.
