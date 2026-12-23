# Backend API Implementation Plan — Phase 2

Status: Phase 2 backend implementation added; dependency-free checks pass. Full Go dependency resolution, PostgreSQL/Redis integration tests, and Docker image/runtime verification remain pending because the local execution environment blocks network access and Docker daemon access. Phase 3 admin HTTP endpoints and UI remain planned. See [README.md](README.md) for running the service.

Parent specification: [portfolio-website-plan.md](../spec/portfolio-website-plan.md). This plan details Phase 2 and refines the domain model and API contracts for future Phase 3 admin integration. The existing public website is the baseline for content migration.

## 1. Goals and technology stack

| Concern | Choice |
| --- | --- |
| Language | Go |
| HTTP API | Go 1.24 `net/http` method-specific routing and middleware (implementation uses the standard router instead of the proposed Chi dependency) |
| Database | PostgreSQL, the authoritative data store |
| ORM | GORM with the PostgreSQL driver; persistence models isolated in infrastructure |
| Database migrations | Versioned SQL migrations with `golang-migrate`; no automatic schema mutation at production startup |
| Cache | Redis with `go-redis`, cache-aside for public query DTOs |
| Architecture | Clean Architecture, DDD aggregates, logical CQRS, explicit dependency injection |
| API contract | REST JSON, OpenAPI, versioned routes |
| Deployment | Multi-stage Docker image and Docker Compose for API, PostgreSQL, and Redis |
| Observability | Structured `slog` logging, request IDs, health endpoints, metrics and tracing hooks |
| Testing | Go `testing`, focused mocks/fakes, real PostgreSQL and Redis integration tests |

Use a modular monolith with one PostgreSQL database and separate command/query models organized as feature-oriented vertical slices within Clean Architecture. No separate read database, message broker, event sourcing, or microservices are required for Phase 2. Pin supported dependency/runtime and container versions during implementation.

## 2. Clean Architecture and CQRS

```mermaid
flowchart TD
    H[HTTP handlers] --> C[Command handlers]
    H --> Q[Query handlers]
    C --> D[Domain aggregates and rules]
    C --> RP[Repository and transaction interfaces]
    Q --> QR[Read repository interfaces]
    Q --> CP[Cache interface]
    I[GORM infrastructure] -. implements .-> RP
    I -. implements .-> QR
    R[Redis infrastructure] -. implements .-> CP
    I --> PG[(PostgreSQL)]
    R --> RD[(Redis)]
```

Arrows indicate dependencies or interface implementation. The composition root constructs concrete implementations and injects them into handlers. Domain and application code never import infrastructure or HTTP packages.

| Layer | Responsibilities |
| --- | --- |
| Domain | Aggregates, entities, value objects, invariants, domain errors and aggregate repository contracts. Pure Go, no GORM annotations, JSON tags, Redis, or HTTP concerns. |
| Application — commands | Use cases that change state, validate references, load aggregates, call domain methods, coordinate transactions and durable post-commit work. |
| Application — queries | Read use cases, query-specific DTOs, filters, pagination, read repository and cache ports. No mutation or aggregate rehydration for ordinary reads. |
| Infrastructure | GORM models, aggregate repositories, optimized read repositories/projections, PostgreSQL unit of work, Redis cache adapter, migrations, notification delivery. |
| Delivery/HTTP | Request/response mapping, routing, authentication hooks, request validation, status codes, OpenAPI and middleware. |

### 2.1 Go package structure

```text
backend/
  plan.md
  go.mod
  go.sum
  cmd/
    api/main.go                   # startup
    api/routes.go                 # composition root for typed use-case handlers
    seed/main.go                  # repeatable initial content import
  internal/
    domain/
      profile/                    # aggregate, value objects, repository interface
      project/
      article/
      cheatsheet/                 # independent aggregate and repository interface
      skill/
      resume/                     # root, owned entities, selections, repository
      inquiry/                    # supporting aggregate for contact submissions
      shared/                     # genuinely shared value objects/errors only
    application/
      features/                   # vertical slices by aggregate/use case
        profile/                  # get_profile.go, get_image.go, get_highlights.go, save.go
        project/                  # list_projects.go, list_featured.go, get_project.go, save.go, reorder.go
        article/                  # list_articles.go, list_featured.go, get_article.go, save.go, reorder.go
        cheatsheet/               # list_cheatsheets.go, get_cheatsheet.go, save.go, reorder.go
        resume/                   # one query file per resume section; save.go
        skill/                    # shared Skill projection and save use case
        inquiry/                  # submit.go
        seed/                     # explicit import use case
        health/                   # readiness use case
      caching/                    # cache-aside policy and generation handling
      query/                      # shared typed pagination, query execution and public freshness
      command/                    # shared transactional command behavior and reference validation
      readmodel/                  # only genuinely shared projections (e.g. image)
      ports/                      # cache and transaction contracts
    infrastructure/
      persistence/postgres/
        *_repository.go           # per-aggregate GORM models, mappers and write repositories
        *_queries.go              # feature/read use-case projections
        unit_of_work.go
      cache/redis.go              # Redis adapter
      notifications/worker.go    # durable job delivery
      # Durable outbox persistence lives in persistence/postgres/jobs.go
      config/
    transport/http/
      *_routes.go                 # thin feature-specific HTTP adapters
      responses.go                # request/response and conditional HTTP mapping
      router.go                   # route composition and middleware
  migrations/
  api/openapi.yaml
  test/integration/
  test/architecture/
  Dockerfile
  compose.yaml
  .env.example
```

Each feature owns its query/command handler, narrow consuming repository interface, and response DTOs. Shared projections are kept only where multiple related use cases already use the same contract. The composition root (`cmd/api/routes.go`) wires use cases and cache policy; HTTP receives typed handler functions and never accesses Redis or read repositories. Public response freshness is defined in the application query package; HTTP only maps ETag/cache headers and conditional responses.

Prefer conventional Go `cmd/` and `internal/` over an empty `src/` wrapper. Keep the existing `test/` directory. Add packages as use cases are implemented; avoid speculative empty layers.

### 2.2 Repository contracts and execution

Define one write repository per aggregate root in its domain package. Avoid a generic CRUD repository, repositories for Resume-owned children, and ORM models in inner-layer signatures. Define smaller read interfaces beside the consuming query package. For example (illustrative, not final code):

```go
// domain/project
 type Repository interface {
     GetByID(ctx context.Context, id ID) (*Project, error)
     Add(ctx context.Context, project *Project) error
     Save(ctx context.Context, project *Project, expectedVersion int64) error
     Delete(ctx context.Context, id ID, expectedVersion int64) error
 }

// application/features/project/list_projects.go
 type ListProjectsReader interface {
     Projects(ctx context.Context, filter query.Filter, featured bool) (query.Page[Project], error)
 }

// application/features/project/get_project.go
 type GetProjectReader interface {
     Project(ctx context.Context, slug string) (Project, error)
 }
```

- Commands: handler validates input, opens a transaction as needed, loads roots through repository interfaces, invokes domain methods, persists the change and registers any relevant outbox jobs; commit or roll back together. The unit-of-work port supplies transaction-bound repositories and outbox writer without exposing `*gorm.DB` to application code.
- Queries: handler normalizes filters, checks Redis via a cache port, calls a read repository on cache miss, maps results into query DTOs and caches them. GORM read repositories may use selective joins, projections and parameterized SQL for efficient queries. Never load a full Resume aggregate just to read one section.
- Each root has a stable typed ID, `Version`, `CreatedAt`, `UpdatedAt`. Updates use optimistic concurrency; a stale version produces a conflict. Child mutations increment the owning Resume version in the same transaction.
- Explicitly map domain entities to infrastructure persistence models. Infrastructure translates missing rows, uniqueness violations, foreign-key failures, optimistic conflicts and dependency errors into application/domain error types.
- Use context cancellation and deadlines across I/O. No need for a reflective mediator or a command bus; explicit typed handlers are sufficient.

## 3. Domain model and aggregate boundaries

Preserve the five original content aggregate roots: **Profile, Project, Article, Skill, Resume**, and add **CheatSheet** as a sixth independent content aggregate root. Inquiry is a separate supporting aggregate from the existing contact-form requirement. Notification jobs and cache invalidation jobs are infrastructure records, not portfolio aggregates.

```mermaid
classDiagram
    class Profile
    class Project
    class Article
    class CheatSheet
    class Skill
    class Resume
    class Experience
    class Education
    class Course
    class Link
    class Language
    class SkillGroup
    Resume *-- Experience
    Resume *-- Education
    Resume *-- Course
    Resume *-- Link
    Resume *-- Language
    Resume *-- SkillGroup
    Resume ..> Project : ProjectIds
    Resume ..> Skill : SkillIds
    Project ..> Skill : SkillIds
    CheatSheet ..> Skill : SkillIds
    Profile ..> Skill : HighlightSkillIds
```

Solid composition denotes lifecycle ownership; dashed references are IDs only. A Skill or Project is independently managed and shared. Profile and Resume are separate single-owner roots; neither contains the other. Resume owns its child entities and value objects, which cannot be changed through standalone domain repositories.

### 3.1 Profile aggregate

| Field | Type / meaning |
| --- | --- |
| `Id` | Stable singleton root ID |
| `Name` | Display name |
| `LocalizedName` | Optional localized name (existing Persian display name) |
| `Title` | Professional title |
| `Summary` | Short homepage introduction; distinct from Resume.Summary |
| `Image` | ImageReference value object: `Url`, `AltText`, optional `Width`, `Height` |
| `Email`, `Phone`, `Location` | Existing public contact fields; optional and explicitly selected for public display |
| `HighlightSkillIds` | Ordered unique references to Skill roots for the homepage technology ribbons |

Profile owns its own image reference and identity/contact information. Social/external links and CV files stay in Resume as requested; a homepage read projection may combine the published Profile with Resume links and CV URLs without loading or mutating both aggregates together.

### 3.2 Project aggregate

| Field | Type / meaning |
| --- | --- |
| `Id` | Project ID |
| `Slug` | Unique stable public identifier |
| `Title` | Project title |
| `RepositoryUrl` | Rename `Link`; existing GitHub repository URL |
| `Description` | Project description |
| `SkillIds` | Ordered unique references to Skill roots |
| `FeaturedSkillIds` | Optional ordered subset of SkillIds for compact cards, matching the existing featured technologies |
| `Type` | `ProjectType`: `Normal`, `Featured` |
| `DisplayOrder` | Required non-negative integer; ascending order on the projects page |
| `FeaturedOrder` | Optional non-negative integer; ascending order among featured projects (defaults to DisplayOrder when unset) |
| `Status` | `Draft`, `Published`, `Archived` (independent of Type) |

A project may be featured without being on the resume, or appear on the resume without being featured. Validate the featured skill subset and references; changing features does not change resume selection. Use aggregate methods such as `ChangeDetails`, `SetSkills`, `SetFeaturedSkills`, `SetDisplayOrder`, `SetFeaturedOrder`, `Feature`, `Publish`, `Archive`.

### 3.3 Article aggregate

| Field | Type / meaning |
| --- | --- |
| `Id`, `Slug` | Stable ID and unique public slug |
| `Image` | Optional ImageReference (existing content has no article images) |
| `Title` | Article title |
| `Description` | Abstract/short description used in cards and search |
| `Metadata` | ArticleMetadata value object: optional SEO title, SEO description, tags |
| `MediumUrl` | Existing external article URL; nullable only for locally hosted articles with body |
| `Body` | Optional Markdown content; import existing link-only records without inventing bodies |
| `Type` | `ArticleType`: `Normal`, `Featured` |
| `Status` | `Draft`, `Published`, `Archived` |
| `PublishedOn` | Public article publication date, separate from audit timestamps |
| `DisplayOrder` | Required non-negative integer; ascending order on the articles page, independent of publication date |
| `FeaturedOrder` | Optional non-negative integer; ascending order among featured articles (defaults to DisplayOrder when unset) |

At publication require a non-empty title, description, valid slug and either MediumUrl or locally owned Body. Public list projections omit Body; detail may return it. Render Markdown safely and disallow unsafe HTML. Use an ordinary date for known publication calendar dates; use UTC timestamps for technical events. Preserve the existing card behavior for Medium articles. Use aggregate methods `ChangeDetails`, `SetBody`, `SetDisplayOrder`, `SetFeaturedOrder`, `Feature`, `Publish`, `Archive`.

**Project and Article ordering:** initialize DisplayOrder from each existing website list position; initialize FeaturedOrder from the existing featured list position. Public lists sort by DisplayOrder then ID; featured lists sort by FeaturedOrder (falling back to DisplayOrder) then ID. Search filters preserve the default order. Resume project selection keeps its own independent ordering. Future admin commands may reorder multiple roots in one transaction using expected versions for every changed root; validate all IDs and positions, reject stale writes without partially applying the new order, and invalidate public caches after commit. Positions need not be unique; stable ID breaks ties.

### 3.4 Skill aggregate

| Field | Type / meaning |
| --- | --- |
| `Id` | Skill ID |
| `Name` | Display name (e.g. Redis, C#, Go) |
| `Level` | Optional `SkillLevel` enum: `Foundational`, `Intermediate`, `Advanced`, `Expert` |
| `IconKey` | Optional stable frontend technology icon key |

Skills are reusable catalog records. Normalize names and enforce unique canonical identity; do not infer proficiency from project usage. Leave Level null when the website does not specify it. Project technologies that are not selected on the resume may still exist in the catalog. A Skill does not own resume categories: grouping and display order belong to the resume selection.

### 3.5 Resume aggregate

| Field | Type / meaning |
| --- | --- |
| `Id` | Stable singleton root ID |
| `Summary` | Ordered paragraphs of the full professional summary |
| `Experiences` | Owned Experience entities |
| `Education` | Owned Education entities |
| `ProjectIds` | Ordered unique references to Project roots |
| `SkillIds` / `SkillGroups` | Skill IDs selected for the resume; ordered group memberships are canonical and the flat unique ID list is derived from them |
| `Courses` | Owned Course entities, including non-course credentials such as conference attendance |
| `Links` | Owned Link entities (GitHub, LinkedIn, Medium, other professional destinations) |
| `Languages` | Owned Language entities (missing from the initial domain proposal) |
| `CvDocumentUrl`, `CvPreviewUrl` | References to the existing downloadable CV and preview |

Every owned collection has explicit ordering. Owned entities have stable child IDs and are created, updated, removed and reordered through Resume methods. No separate Experience, Education, Course, Link, Language or SkillGroup write repositories.

| Owned entity | Fields | Rules / naming changes |
| --- | --- | --- |
| `Experience` | `Id`, `StartDate`, `EndDate?`, `CompanyName`, `CompanyDescription?`, `CompanyLogoUrl?`, `CompanyUrl?`, `JobTitle`, `Achievements[]`, `DisplayOrder` | `StartDate`/`EndDate` replace From/To; `JobTitle` replaces Title. Null end means ongoing. Derive employment duration; overlapping roles are permitted. Preserve achievement order. |
| `Education` | `Id`, `StartDate`, `EndDate?`, `InstitutionName`, `FieldOfStudy`, `DegreeLevel`, `DisplayOrder` | University → InstitutionName; Major → FieldOfStudy; Level → DegreeLevel (`Bachelor`, `Master`, `Doctorate`, `Other`). Null end means ongoing. |
| `Course` | `Id`, `Title`, `ProviderName`, `DurationHours?`, `IssuedOn?`, `Topics[]` or descriptive text, `CredentialKind`, `CertificateImageUrl?`, `CertificateDocumentUrl?`, `CredentialUrl?`, `DisplayOrder` | Institute → ProviderName; keep Course as requested, distinguish training, certification and attendance via kind (allow unspecified); image preview and full document are separate. |
| `Link` | `Id`, `Title`, `Url`, `LogoUrl?`, `IconKey?`, `DisplayOrder` | Store URLs instead of ambiguous Link/Logo fields; allow local icon keys for current social icons. |
| `Language` | `Id`, `Name`, `Proficiency`, `DisplayOrder` | Preserve stated text (e.g. Professional, Basic); optional standardized level only when explicitly supplied. |
| `SkillGroup` | `Id`, `Name`, `DisplayOrder`, ordered `SkillIds` | One Skill may appear in multiple groups; duplicates within a group are invalid. No second stored flat SkillIds list. |

Use precision-aware date value objects for year-only education and month-only employment/credential dates, plus a nullable end date. Do not invent exact days when importing content. Use explicit `Year`, optional `Month` and optional `Day` or equivalent validated representation. Derived duration is a read-model calculation, not duplicated mutable data.

Resume methods: `ChangeSummary`, `AddExperience`, `UpdateExperience`, `RemoveExperience`, equivalent education/course/link/language operations, `SetProjects`, `SetSkillGroups`, `ReorderSection`, `SetCvAssets`. Resume updates and their children commit atomically.

### 3.6 CheatSheet aggregate

CheatSheet is an independently published technical reference, separate from Article and Project. The existing Linux, Git, Kubernetes and Docker cheat sheets are the initial records. Each has its own lifecycle, repository interface, command handlers and read projections.

| Field | Type / meaning |
| --- | --- |
| `Id`, `Slug` | Stable root ID and unique public slug |
| `Title`, `ShortTitle` | Full page title and compact technology label |
| `Description` | Short description for list cards and SEO |
| `RepositoryUrl` | Optional source repository URL; required for imported repository-backed sheets |
| `SourceCommit` | Optional source commit SHA for provenance, kept with the imported Markdown revision |
| `BodyMarkdown` | Canonical complete Markdown content, including code blocks, command tables, headings and lists |
| `SkillIds` | Optional ordered unique references to existing Skill roots; no duplicate Skill entities |
| `Accent` | Existing presentation token (`Cyan`, `Magenta`, `Blue`, `Green`, or default); validate against a safe allowlist |
| `DisplayOrder` | Required non-negative integer, initialized from the existing cheat-sheet list position |
| `Status` | `Draft`, `Published`, `Archived` |

Use the common root version and audit fields. Aggregate methods: `ChangeDetails`, `ReplaceBody`, `SetSource`, `SetSkills`, `SetDisplayOrder`, `Publish`, `Archive`. Require a valid slug, title, description and non-empty Markdown before publishing. Replace body and source commit together when importing a new source revision; do not silently update a published sheet via a request to GitHub. All updates are atomic, with optimistic concurrency on the root. Validate size limits, source references and safe URL schemes.

**Sections and blocks (read model):** Markdown is the single source of truth. Derive ordered sections with stable heading anchors and typed blocks (`Paragraph`, `Subheading`, `List`, `Code`, `Table`) through a Markdown parser behind the application query boundary, implemented in infrastructure. Preserve the existing frontend DTO structure (`sections[].id`, `title`, `blocks`) and safely render code as text. Derive `SectionCount` and `CommandCount` from the same parsed document; command count follows the current website definition (number of table rows). Do not persist separately mutable section/block entities or duplicated counters. Duplicate headings must have deterministic distinct anchors, retaining existing anchors where possible. If section editing is introduced later, have the admin editor modify the canonical Markdown through the aggregate command.

### 3.7 Inquiry supporting aggregate

Existing contact submission is a Phase 2 requirement. `Inquiry`: `Id`, `Name`, `Email`, `Subject`, `Message`, `Status` (`New`, `Read`, `Resolved`, `Archived`), `CreatedAt`, `UpdatedAt`, `Version`. Validate required content and lengths (name 80, email 120, subject 120, message 20–2000 characters), avoid writing personal messages to logs. Phase 2 creates inquiries; Phase 3 administration reads and changes status. No public read endpoint.

### 3.8 Shared rules and cross-aggregate references

- Use typed IDs (UUIDs represented as strings at the HTTP boundary), URL/image references, dates and enums with validation. Permit approved site-relative asset paths as well as validated HTTPS/HTTP URLs where already required by existing content; reject unsafe schemes. Allow existing HTTP company link without rewriting it.
- Root constructors and methods establish invariants. Domain code validates local rules; application commands validate referenced roots via repository interfaces. Database foreign keys and unique constraints provide final protection against concurrent changes.
- Reject hard deletion of referenced Skills or Projects; remove references explicitly before deletion, or archive/unpublish as appropriate. Never cascade deletion into another aggregate. Public resume project queries hide unpublished/archived projects; the selection remains intact unless explicitly removed.
- Profile and Resume are singletons; public changes to them are atomic immediate updates in the future admin workflow. Project and Article have publication status distinct from Featured/Normal; CheatSheet has its own publication status and is not subject to either aggregate’s featured rules. Full draft revision history is outside Phase 2.

## 4. PostgreSQL schema and ORM

Use GORM persistence models in infrastructure, explicit mapping, prepared parameterized queries, explicit transaction boundaries and reviewed migrations. All root tables use primary keys, versions and audit timestamps. Ordered child tables contain owning foreign keys and position columns.

| Table(s) | Responsibility |
| --- | --- |
| `profiles`, `profile_highlight_skills` | Profile singleton, image metadata and ordered Skill references |
| `skills` | Canonical Skill catalog; unique normalized name |
| `projects`, `project_skills` | Project roots and ordered Skill references; optional featured position on membership rows |
| `articles` | Article roots, body, metadata, display/featured order; JSONB allowed for structured SEO metadata/tags |
| `cheat_sheets`, `cheat_sheet_skills` | CheatSheet roots, canonical Markdown, source metadata, display order, status and ordered Skill references |
| `resumes` | Resume singleton, summary paragraphs, CV asset references |
| `resume_experiences` | Experience entities, ordered achievement text array or JSONB |
| `resume_education`, `resume_courses`, `resume_links`, `resume_languages` | Resume-owned collections |
| `resume_projects` | Ordered Project IDs keyed by resume ID and project ID |
| `resume_skill_groups`, `resume_skill_group_skills` | Ordered groups and ordered Skill references |
| `inquiries` | Contact inquiries and status |
| `notification_jobs`, `cache_invalidation_jobs` | Durable side-effect jobs; infrastructure tables |
| `inquiry_idempotency` | Request key, request fingerprint and created inquiry reference, with bounded retention |

Use foreign keys and uniqueness for membership identity; cascade only within ownership boundaries. Singleton constraint for Profile and Resume. Index project/article/cheat-sheet slug, status/type/order as applicable, article published date, and relationship FKs. Store DisplayOrder and FeaturedOrder as integer columns with non-negative check constraints (nullable FeaturedOrder). Add article search index only if justified; begin with parameterized title/description search. Avoid N+1 queries by joining or batch loading referenced skill/project DTOs. Use PostgreSQL connection-pool settings and statement timeouts; keep transactions short and avoid external I/O inside them.

## 5. Public website API contracts

These routes are for the existing public website. Admin endpoints are separate and planned for Phase 3. All paths in this table share `/api/v1` except health checks.

| Method | Path | Query or command / response |
| --- | --- | --- |
| GET | `/profile` | GetProfile; name, title, short summary, image and public contact fields |
| GET | `/profile/image` | GetProfileImage; image URL, alt text and optional dimensions |
| GET | `/profile/highlight-skills` | GetProfileHighlightSkills; ordered skill name/icon DTOs |
| GET | `/projects` | ListProjects; published projects, pagination and optional search |
| GET | `/projects/featured` | ListFeaturedProjects; ordered featured published cards |
| GET | `/projects/{slug}` | GetProjectBySlug; published project details |
| GET | `/articles` | ListArticles; published metadata, pagination and search |
| GET | `/articles/featured` | ListFeaturedArticles; ordered featured published article cards |
| GET | `/articles/{slug}` | GetArticleBySlug; published detail, Medium URL and optional body |
| GET | `/cheat-sheets` | ListCheatSheets; ordered published metadata, section/command counts and optional pagination/search |
| GET | `/cheat-sheets/{slug}` | GetCheatSheetBySlug; published detail with structured sections/blocks, source metadata and counts |
| GET | `/resume/summary` | GetResumeSummary; summary paragraphs |
| GET | `/resume/experiences` | ListResumeExperiences; ordered experiences and derived date/duration display |
| GET | `/resume/education` | ListResumeEducation; ordered education entries |
| GET | `/resume/skills` | ListResumeSkills; ordered groups with resolved skill details |
| GET | `/resume/languages` | ListResumeLanguages; ordered language proficiency |
| GET | `/resume/projects` | ListResumeProjects; resolved ordered published project DTOs |
| GET | `/resume/certificates` | ListResumeCertificates; course/credential entries with preview/document URLs |
| GET | `/resume/links` | ListResumeLinks; links used throughout the website |
| GET | `/resume/cv` | GetResumeCv; document and preview URLs |
| POST | `/inquiries` | SubmitInquiry; persist validated message and notification job; return 201 and inquiry ID |
| GET | `/health/live` | Process liveness (unversioned) |
| GET | `/health/ready` | PostgreSQL readiness and Redis degraded-state information (unversioned) |

`featured` is reserved and never a valid project/article slug. Use deterministic display/featured ordering with ID tie-breaker (CheatSheet uses DisplayOrder), page/limit with a configurable maximum, normalized search and empty arrays for empty lists. Missing public records return 404. Use explicit JSON DTOs, ISO date values with precision documented, RFC 3339 UTC timestamps, and a consistent error envelope (`code`, `message`, optional field errors and request ID). Return 400 validation, 404 missing, 409 conflict, 429 rate limit and 503 dependency unavailable as appropriate. Reject unexpected input fields for write requests. Never expose database models, unpublished content or inquiry data through public GETs.

Existing static frontend expects technologies as strings, summary paragraphs, display dates and `featured` booleans. Project/Article query DTOs may expose derived `featured` booleans from Type and skill names from IDs; do not store duplicate fields. Retain all requested URLs even when the underlying domain uses different naming.

## 6. Redis caching

Use Redis exclusively as a disposable cache of public read DTOs; PostgreSQL remains the source of truth. Cache access is behind an application interface and implemented in `infrastructure/cache/redis`. Commands never use Redis as authoritative data.

- Cache-aside: check Redis, query PostgreSQL if absent, cache the result with expiration. Cache keys include versioned schema, a content generation token, query name and normalized filters/path inputs. Hash bounded search parameters; cap result size. Do not cache invalid requests, errors, admin reads or inquiry data.
- Initial configurable TTL: 5 minutes with small jitter; short dependency timeouts. Avoid unbounded key creation from arbitrary text search (initially bypass cache for free-text search). Optional in-process singleflight for popular cache misses.
- Invalidate after successful DB commit for any public content change; never invalidate on rollback. Use a single logical content generation token for this small site so dependent projections (project skills, featured cards, resume selections, technology ribbons, cheat sheets and their derived section/count projections) invalidate together. Capture the generation before loading from DB and write under that generation, preventing an old in-flight query from populating a newer generation. Newly initialized/missing generations use a unique token to prevent key reuse after eviction. Old keys expire naturally.
- Persist an invalidation job in the same transaction as the change and attempt to process it promptly after commit. Retry Redis failures; TTL bounds the usual stale window while invalidation is pending. This is eventual consistency, not a guarantee of instantaneous invalidation; treat privacy/security-sensitive removal as a separate operational purge including the static website rebuild.
- If Redis is unavailable, log/measure the degraded state and read from PostgreSQL with bounded concurrency/timeouts. Cache-only failures do not fail valid reads; PostgreSQL remains required for readiness.
- Tests must cover cache hits/misses, invalidation after commit, rollback, concurrent miss and update, Redis failure/recovery and shared Skill reference changes. Public cache headers/ETags must respect the same freshness policy.

## 7. Command processing and reliable contact notifications

Implement `SubmitInquiry` as the first public command. An optional idempotency key is stored with a normalized request fingerprint and the original response ID; conflicting re-use returns 409. Validate input, rate limit abusive submissions with a bounded fallback when Redis is unavailable, and use spam controls. Insert Inquiry and notification job in a single transaction.

A bounded worker claims durable jobs with leases/atomic claims, sends email outside the database transaction, records delivery outcome, and uses capped retries/backoff. Failed jobs remain for inspection; use provider idempotency when available. External email is at-least-once when the provider cannot deduplicate. A notification failure must never lose a saved inquiry. No live mail delivery is needed for local tests.

Implement content commands for seed/import and future admin use cases with no public mutation routes other than inquiries. Seed writes follow the same domain rules, use stable identities and run transactionally; they must not automatically overwrite subsequent owner edits.

## 8. Phase 3 admin API integration boundary

Phase 2 defines command/query use cases and repository contracts that Phase 3 will expose through `/api/v1/admin/*` with single-owner authentication and authorization. The separate Next.js/React/TypeScript admin panel remains Phase 3 scope. Do not expose unauthenticated admin mutations in Phase 2.

The parent plan's admin API should follow these domain boundaries when implemented:

| Admin resource | Aggregate / behavior |
| --- | --- |
| `/admin/profile` and `/admin/profile/image` | Profile root updates, including identity/contact details and highlighted Skill IDs |
| `/admin/projects` and `/admin/articles` | Root CRUD, display/featured ordering, feature, publish/unpublish and archive |
| `/admin/projects/order` and `/admin/articles/order` | PUT atomic batch display/featured reorder with expected root versions |
| `/admin/cheat-sheets` | Root CRUD, Markdown editing, source metadata, display ordering and publish/unpublish/archive |
| `/admin/cheat-sheets/order` | PUT atomic batch reorder with expected root versions |
| `/admin/skills` | Independent Skill catalog CRUD |
| `/admin/resume/summary`, `/admin/resume/experiences`, `/admin/resume/education`, `/admin/resume/certificates`, `/admin/resume/languages`, `/admin/resume/links`, `/admin/resume/cv` | Resume root and owned entity commands (including section reorder where applicable) |
| `/admin/resume/projects`, `/admin/resume/skills` | Ordered reference selection/grouping, not Project/Skill catalog CRUD |
| `/admin/inquiries` | Supporting Inquiry management |

Use full `/api/v1/admin` prefix; this table intentionally abbreviates it. The standalone Skill catalog, independent CheatSheet management, content reorder operations and additional Resume routes refine the earlier broad admin contract. Child endpoints target one Resume root and use its expected version for writes. Phase 3 handles asset uploads, admin authentication, admin-only DTOs and website rebuild orchestration; administrative reads bypass the public cache. Static builds can consume API data during Phase 2; runtime contact submission uses the API. Content changes are visible on the static website after rebuilding, as in the parent specification.

## 9. Docker, configuration and security

- Multi-stage Dockerfile builds a Go binary and runs it as a non-root user in a small runtime image. Docker Compose includes `api`, `postgres`, `redis`, plus a one-shot migration service before the API starts. Persist PostgreSQL data with a volume; Redis cache persistence is optional. Expose API only by default; database/cache stay on internal networks.
- `DATABASE_URL`, `REDIS_URL`, `HTTP_PORT`, request/DB/cache timeouts, cache TTL, allowed frontend origins, logging and notification settings via environment variables. `.env.example` contains placeholders, never secrets. Production uses managed secrets, TLS, restricted credentials, and backups.
- Startup checks required configuration and DB connectivity. Cache outage is a degraded condition. Configure HTTP body limits, read/write/idle timeouts, recovery, graceful shutdown for requests and workers, CORS allowlist if cross-origin requests are required, and log redaction. Avoid leaking stack traces and connection strings through error responses.
- CI: formatting, `go vet`, tests/race checks, build, migration checks, API contract checks, Docker build. Add structured metrics for request latency/errors, DB pool pressure, cache hit/miss/failure, notification backlog and failures.

## 10. Implementation roadmap

| Milestone | Work items | Acceptance criteria |
| --- | --- | --- |
| 1 — Foundation | Initialize Go module, composition root, configuration, HTTP routing, structured errors/logs, Docker Compose, DB connection, Redis adapter, migrations and health checks | API starts with one local command; PostgreSQL readiness required and Redis outage degrades cleanly |
| 2 — Domain | Implement six content roots, Resume-owned child entities, shared value objects, Inquiry root and repository interfaces | Domain tests cover invalid dates, featured subset, publication rules, non-negative ordering, unique selections and aggregate boundaries |
| 3 — Persistence | Create reviewed schema/migrations, GORM models/mappers, aggregate repositories, unit of work, optimistic concurrency and query projections | Integration tests demonstrate persistence round-trip, rollback, child mutation atomicity, foreign keys and stale writes |
| 4 — Content import | Import `frontend/src/content/portfolio.ts`, `articles.ts`, `cheatSheets.ts` metadata and `cheat-sheets/*.md` using a deterministic exported fixture and seed command; preserve assets, dates, source commits, ordering and formatting | Repeatable seed with no duplicates, no invented missing data and no silent overwrite of existing content |
| 5 — Public query API | Implement every GET content endpoint, OpenAPI contracts, pagination/search, ordered DTOs and Redis cache-aside with invalidation | Contract/integration tests cover published visibility, featured routing, display/featured ordering, resume sections, cheat-sheet parsing and counts, reference resolution and Redis failure behavior |
| 6 — Contact command | Inquiry endpoint, validation, abuse limits, idempotency, durable notification jobs and bounded worker | Repeated idempotent submissions do not duplicate inquiries; failures do not lose messages |
| 7 — Integration | Verify public website types against OpenAPI, document build-time reads and runtime contact API; serve cheat-sheet data through API (retain Markdown in Git as import sources); keep existing CV/media assets in Git initially | Existing pages can be populated from API contracts, links/assets remain valid and inquiry submission works; no admin UI implementation |
| 8 — Operational verification | Run CI, integration/race checks, Docker build/startup, backup/restore procedure and dependency failure checks | Reproducible local API and documented deployment; no automatic deployment |

## 11. Migration checklist and open decisions

- Current website data checked: `frontend/src/content/portfolio.ts`, `frontend/src/content/articles.ts`, `cheatSheets.ts`, `cheatSheetTypes.ts`, cheat-sheet Markdown and detail page, homepage, resume page, contact form, navbar/footer and SEO profile usage. Import existing data, including localized name, contact fields, company URLs, skills by group, homepage technology icons, featured skill subsets, resume project order, publication dates, certificate previews/PDFs and professional links.
- Skills such as Go or JavaScript that explicitly state foundational knowledge may carry that level; otherwise leave proficiency unspecified. Map identical technologies to shared Skill IDs while preserving distinct display/group memberships. Review ambiguous names instead of guessing equivalence.
- Preserve source dates, summaries and asset URLs; do not infer current job changes or claim missing credentials. Article images, full bodies and optional SEO metadata need owner-supplied values if absent.
- Proposed additions to your model: Language entity, Profile contacts/localized name/highlights, CV asset links, skill group selection, article publication date, publication status, ordering, project featured skill IDs, and certificate metadata. The six content aggregate boundaries also include CheatSheet; its canonical Markdown is migrated into PostgreSQL and rendered via query DTOs.
- Decisions for review: GORM as ORM, standard Go HTTP router, logical CQRS in one DB, Resume-owned Link and SkillGroup entities, global public cache generation, and conventional Go folder layout. Phase 3 will reconcile its endpoint schemas with these refinements, especially separate Skill CRUD from resume skill selection.
