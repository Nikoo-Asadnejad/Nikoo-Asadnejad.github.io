# Backend API Implementation Plan — Phases 2 and 3

Status: Admin API implementation added, including content/identity CRUD and JWT refresh/CSRF. See section 8.0 for concrete contracts, verification limits and deployment configuration. Public frontend unchanged.

Parent specification: [portfolio-website-plan.md](../spec/portfolio-website-plan.md). This plan details Phase 2 and specifies Phase 3 admin CRUD, JWT authentication, role-based authorization and their domain boundaries. The existing public website is the baseline for content migration.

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
| Admin authentication (Phase 3) | Short-lived JWT bearer access tokens, rotating opaque refresh tokens, PostgreSQL-backed session revocation |
| Admin authorization (Phase 3) | User and Role aggregates; role-based permissions enforced in application use cases |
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
    bootstrap-admin/main.go       # Phase 3: one-time initial owner provisioning
  internal/
    domain/
      profile/                    # aggregate, value objects, repository interface
      project/
      article/
      cheatsheet/                 # independent aggregate and repository interface
      skill/
      resume/                     # root, owned entities, selections, repository
      contact/                    # email, phone and Link-ID references
      link/                       # shared external link root
      inquiry/                    # supporting aggregate for contact submissions
      user/                       # Phase 3: credentials, status, Role ID references
      role/                       # Phase 3: named permission sets
      shared/                     # genuinely shared value objects/errors only
    application/
      features/                   # vertical slices by aggregate/use case
        profile/                  # get_profile.go, get_image.go, get_highlights.go, save.go
        project/                  # list_projects.go, list_featured.go, get_project.go, save.go, reorder.go
        article/                  # list_articles.go, list_featured.go, get_article.go, save.go, reorder.go
        cheatsheet/               # list_cheatsheets.go, get_cheatsheet.go, save.go, reorder.go
        resume/                   # one query file per resume section; save.go
        skill/                    # shared Skill projection and save use case
        contact/                  # independent root CRUD slices and DTOs
        link/                     # independent root CRUD slices and DTOs
        inquiry/                  # submit.go
        seed/                     # explicit import use case
        health/                   # readiness use case
        auth/                     # Phase 3: login.go, refresh.go, logout.go, change_password.go
        user/                     # Phase 3: separate create/list/get/update/delete/assign_roles slices
        role/                     # Phase 3: separate create/list/get/update/delete/permissions slices
      authorization/              # Phase 3: permission catalog and application policies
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
      auth/                       # Phase 3: JWT, password hashing and refresh-session adapters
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

Preserve the five original content aggregate roots: **Profile, Project, Article, Skill, Resume**, and add **CheatSheet** as a sixth independent content aggregate root. Inquiry is a separate supporting aggregate from the existing contact-form requirement. Phase 3 adds **User** and **Role** as separate identity/access aggregates, bringing the total to eleven roots once the independent **Contact** and **Link** roots below are included. Notification jobs, refresh sessions, audit entries and cache invalidation jobs are infrastructure records, not additional aggregate roots.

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
    class Contact
    class Language
    class SkillGroup
    Resume *-- Experience
    Resume *-- Education
    Resume *-- Course
    Resume ..> Link : LinkIds
    Resume ..> Contact : ContactIds
    Profile ..> Link : LinkIds
    Contact ..> Link : LinkIds
    Resume *-- Language
    Resume *-- SkillGroup
    Resume ..> Project : ProjectIds
    Resume ..> Skill : SkillIds
    Project ..> Skill : SkillIds
    CheatSheet ..> Skill : SkillIds
    Profile ..> Skill : HighlightSkillIds
```

Solid composition denotes lifecycle ownership; dashed references are IDs only. **Project, Article and Skill are independent aggregate roots, not children of Resume.** Each has its own lifecycle, version, domain repository and application feature slices.

| Aggregate root | Owns | Relationship to Resume | Admin CRUD resource |
| --- | --- | --- | --- |
| Project | Project details, publication/featured state and ordering; references Skill IDs | Resume stores ordered Project IDs only | `/api/v1/admin/projects` |
| Article | Article metadata, body, publication/featured state and ordering | No Resume ownership or Article reference is currently required | `/api/v1/admin/articles` |
| Skill | Catalog identity, name, optional level and icon | Resume stores selected Skill IDs and their presentation grouping only | `/api/v1/admin/skills` |
| Resume | Summary, experiences, education, courses, links, languages, CV references and selection/grouping metadata | References existing Projects and Skills by ID; never owns their records | `/api/v1/admin/resume` |

A Skill or Project is independently managed and shared. Profile and Resume are separate single-owner roots; neither contains the other. Resume owns its child entities and value objects, which cannot be changed through standalone domain repositories.

### 3.1 Profile aggregate

| Field | Type / meaning |
| --- | --- |
| `Id` | Stable singleton root ID |
| `Name` | Display name |
| `LocalizedName` | Optional localized name (existing Persian display name) |
| `Title` | Professional title |
| `Summary` | Short homepage introduction; distinct from Resume.Summary |
| `Image` | ImageReference value object: `Url`, `AltText`, optional `Width`, `Height` |
| `Location` | Optional public location |
| `LinkIds` | Ordered unique references to independent Link roots; no owned links |
| `HighlightSkillIds` | Ordered unique references to Skill roots for the homepage technology ribbons |

Profile owns its image and public identity/location, and references shared Link IDs. Email/phone belong exclusively to Contact. Resume also references Link IDs; neither Profile nor Resume owns those roots. For backwards-compatible public `/profile` responses, the query projects email/phone from the first Contact selected on Resume (ordered selection defines primary contact); no email/phone copies are stored on Profile. An empty selection omits these optional public fields. CV references remain on Resume.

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
| `Metadata` | ArticleMetadata value object: optional SEO title, SEO description, tags and content language |
| `MediumUrl` | Existing external article URL; nullable only for locally hosted articles with body |
| `Body` | Optional Markdown content; import existing link-only records without inventing bodies |
| `Type` | `ArticleType`: `Normal`, `Featured` |
| `Status` | `Draft`, `Published`, `Archived` |
| `PublishedOn` | Public article publication date, separate from audit timestamps |
| `ContentModifiedAt` | Optional server-managed timestamp for the latest substantive change to published article content |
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
| `LinkIds` | Ordered references to independent Link roots (GitHub, LinkedIn, Medium, etc.) |
| `ContactIds` | Ordered references to independent Contact roots; first selected Contact is primary for public Profile compatibility |
| `Languages` | Owned Language entities (missing from the initial domain proposal) |
| `CvDocumentUrl`, `CvPreviewUrl` | References to the existing downloadable CV and preview |

Resume does not contain Project, Article or Skill entities. `ProjectIds` and SkillGroup `SkillIds` are cross-aggregate references, not nested root objects. `SkillGroup` owns only its name, order and Skill-ID membership; Skill name/level/icon changes must use the Skill aggregate. Article remains independent with no Resume association planned.

Every owned collection has explicit ordering. Owned entities have stable child IDs and are created, updated, removed and reordered through Resume methods. No separate Experience, Education, Course, Language or SkillGroup write repositories. Contact and Link are independent roots with their own write repositories.

| Owned entity | Fields | Rules / naming changes |
| --- | --- | --- |
| `Experience` | `Id`, `StartDate`, `EndDate?`, `CompanyName`, `CompanyDescription?`, `CompanyLogoUrl?`, `CompanyUrl?`, `JobTitle`, `Achievements[]`, `DisplayOrder` | `StartDate`/`EndDate` replace From/To; `JobTitle` replaces Title. Null end means ongoing. Derive employment duration; overlapping roles are permitted. Preserve achievement order. |
| `Education` | `Id`, `StartDate`, `EndDate?`, `InstitutionName`, `FieldOfStudy`, `DegreeLevel`, `DisplayOrder` | University → InstitutionName; Major → FieldOfStudy; Level → DegreeLevel (`Bachelor`, `Master`, `Doctorate`, `Other`). Null end means ongoing. |
| `Course` | `Id`, `Title`, `ProviderName`, `DurationHours?`, `IssuedOn?`, `Topics[]` or descriptive text, `CredentialKind`, `CertificateImageUrl?`, `CertificateDocumentUrl?`, `CredentialUrl?`, `DisplayOrder` | Institute → ProviderName; keep Course as requested, distinguish training, certification and attendance via kind (allow unspecified); image preview and full document are separate. |
| `Language` | `Id`, `Name`, `Proficiency`, `DisplayOrder` | Preserve stated text (e.g. Professional, Basic); optional standardized level only when explicitly supplied. |
| `SkillGroup` | `Id`, `Name`, `DisplayOrder`, ordered `SkillIds` | One Skill may appear in multiple groups; duplicates within a group are invalid. No second stored flat SkillIds list. |

Use precision-aware date value objects for year-only education and month-only employment/credential dates, plus a nullable end date. Do not invent exact days when importing content. Use explicit `Year`, optional `Month` and optional `Day` or equivalent validated representation. Derived duration is a read-model calculation, not duplicated mutable data.

Resume methods: `ChangeSummary`, `AddExperience`, `UpdateExperience`, `RemoveExperience`, equivalent education/course/language operations, `SetProjects`, `SetSkillGroups`, `PatchSkills`, `PatchContacts`, Link-ID selection updates, `ReorderSection`, `SetCvAssets`. Resume updates and their children commit atomically.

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

Existing contact submission is a Phase 2 requirement. `Inquiry`: `Id`, `Name`, `Email`, `Subject`, `Message`, `Status` (`New`, `Read`, `Resolved`, `Archived`), `CreatedAt`, `UpdatedAt`, `Version`. Validate required content and lengths (name 80, email 120, subject 120, message 20–2000 characters), avoid writing personal messages to logs. Phase 2 creates inquiries; Phase 3 administration adds full CRUD and status management. No public read endpoint.

### 3.8 User aggregate — Phase 3

User represents an admin account, independent of the public Profile. Creating a User must never create or change portfolio content. A User references Role IDs and does not embed Role objects or permission copies.

| Field | Type / meaning |
| --- | --- |
| `Id`, `Version`, `CreatedAt`, `UpdatedAt` | Standard aggregate identity and optimistic concurrency |
| `Username`, `NormalizedUsername` | Required login identifier; unique case-insensitive canonical username used consistently for creation, updates and login |
| `Email` | Optional contact address; not accepted as an alternative login identifier |
| `DisplayName` | Administrative display name; independent of Profile.Name |
| `PasswordHash` | Internal encoded password verifier containing algorithm parameters and salt; never expose through DTOs |
| `Status` | `Active`, `Disabled`, `Deleted`; deleted accounts are tombstoned, cannot authenticate and do not release their username by default |
| `RoleIds` | Unique references to Role roots, managed through User commands |
| `AuthVersion` | Monotonic security version; increment for password changes, role assignment changes, disabling and deletion |
| `MustChangePassword` | Forces a newly provisioned/reset account through a restricted password-change flow before content access |

Methods: `Create`, `ChangeDetails`, `AssignRoles`, `ChangePassword`, `RequirePasswordChange`, `Disable`, `Enable`, `Delete`. Application ports provide password hashing/verification; the domain never imports a JWT library, hashing package, GORM, Redis or HTTP. Hash work happens outside long database transactions; persist with the expected version. Username changes are privileged administrative updates, audited and revoke sessions by incrementing AuthVersion.

No public registration. An explicit bootstrap CLI provisions the first owner using a secret supplied outside Git; repeat runs cannot overwrite an existing account. Other accounts are created by an authorized admin. Temporary credentials are never returned by list/detail APIs or written to logs. Login counters/lockout telemetry and refresh sessions are supporting persistence records rather than User-owned unbounded collections.

### 3.9 Role aggregate — Phase 3

| Field | Type / meaning |
| --- | --- |
| `Id`, `Version`, `CreatedAt`, `UpdatedAt` | Standard aggregate identity and optimistic concurrency |
| `Name`, `NormalizedName` | Display name and unique canonical name |
| `Description` | Optional administrative purpose |
| `PermissionCodes` | Unique codes selected from a version-controlled application permission catalog |
| `IsSystem` | Protects built-in roles from deletion and changes to their reserved identity or permission set |

Methods: `Create`, `ChangeDetails`, `SetPermissions`, `Delete`. Permission codes are value objects, not a separate aggregate; there is no permission CRUD endpoint. No role inheritance or per-user permission overrides initially. Each root has its own domain repository interface and GORM implementation. User-role membership belongs to User; Role deletion is rejected while any User references it, until its assignments are removed; User deletion explicitly clears owned role assignments while retaining its account tombstone and audit attribution.

Bootstrap system roles: **Owner**, **Editor**, **Viewer**. Owner has the complete explicit permission set, including identity management; Editor manages portfolio content and inquiries; Viewer can read portfolio content in the admin API but cannot read inquiries or identity records. Custom roles use the same permission catalog. New permission codes require a deliberate migration/update of system-role grants; no implicit wildcard authorization.

Cross-aggregate policy: at least one active, unrestricted User must retain the protected Owner role. Serialize owner-affecting User changes under one PostgreSQL transaction-scoped lock and recheck this invariant in that transaction; concurrent demotion, disable, deletion and role assignment updates cannot remove the final owner. The reserved Owner role itself cannot be altered or deleted. Role privilege changes are privileged, audited operations; only callers with `roles.update` may change grants, and only callers with `users.assign_roles` may assign them. A caller cannot grant permissions or assign a role whose permissions exceed their own effective permissions; only an existing Owner may assign Owner or grant identity-management capabilities. Recheck these limits against current permissions inside the mutation transaction. These capabilities are owner-only in the initial role configuration.

### 3.10 Contact aggregate

Contact owns `Id`, root version/timestamps, `Email`, `Phone` and ordered unique `LinkIds`. At least one of Email/Phone is required; validate email, bound phone length and reject control characters. Contact has its own repository and CRUD use cases. It references Link roots by ID; removing Contact or a Link reference never deletes a Link. Contact is a collection aggregate, allowing multiple selected contact records without copying their values into Resume.

### 3.11 Link aggregate

Link owns `Id`, root version/timestamps, `Title`, `Url`, optional `LogoUrl` and `IconKey`. Accept validated HTTP/HTTPS destinations; email and phone values stay on Contact rather than being duplicated as `mailto:`/`tel:` Link records. Contact, Resume and Profile each hold ordered unique Link IDs. Display position belongs to each owner's reference row, not Link, so the same link may appear at different positions. Link CRUD uses `/api/v1/admin/links`; referenced roots cannot be deleted. There is no Resume-owned Link entity/repository anymore.

### 3.12 Shared rules and cross-aggregate references

- Use typed IDs (positive 32-bit integer keys represented as decimal strings at the HTTP boundary), URL/image references, dates and enums with validation. Permit approved site-relative asset paths as well as validated HTTPS/HTTP URLs where already required by existing content; reject unsafe schemes. Allow existing HTTP company link without rewriting it.
- Root constructors and methods establish invariants. Domain code validates local rules; application commands validate referenced roots via repository interfaces. Database foreign keys and unique constraints provide final protection against concurrent changes.
- Reject hard deletion of referenced Skills, Projects, Contacts or Links; remove references explicitly before deletion, or archive/unpublish as appropriate. Never cascade deletion into another aggregate. Public resume project queries hide unpublished/archived projects; the selection remains intact unless explicitly removed.
- Profile and Resume are singletons; public changes to them are atomic immediate updates in the future admin workflow. Project and Article have publication status distinct from Featured/Normal; CheatSheet has its own publication status and is not subject to either aggregate’s featured rules. Full draft revision history is outside Phase 2.

## 4. PostgreSQL schema and ORM

Use GORM persistence models in infrastructure, explicit mapping, prepared parameterized queries, explicit transaction boundaries and reviewed migrations. All root tables use integer primary keys from a shared PostgreSQL sequence, versions and audit timestamps. Migration 000009 preserves existing UUID-era rows and references using a deterministic seed/system mapping plus sequential allocations for other IDs. Ordered child tables contain owning foreign keys and position columns.

| Table(s) | Responsibility |
| --- | --- |
| `profiles`, `profile_highlight_skills`, `profile_links` | Profile singleton, image metadata, ordered Skill/Link references; no stored email/phone |
| `links`, `contacts`, `contact_links` | Independent Link/Contact roots; contact email/phone and ordered Link references |
| `skills` | Canonical Skill catalog; unique normalized name |
| `projects`, `project_skills` | Project roots and ordered Skill references; optional featured position on membership rows |
| `articles` | Article roots, body, metadata, display/featured order; JSONB allowed for structured SEO metadata/tags |
| `cheat_sheets`, `cheat_sheet_skills` | CheatSheet roots, canonical Markdown, source metadata, display order, status and ordered Skill references |
| `resumes` | Resume singleton, summary paragraphs, CV asset references |
| `resume_experiences` | Experience entities, ordered achievement text array or JSONB |
| `resume_education`, `resume_courses`, `resume_languages` | Resume-owned collections |
| `resume_link_refs`, `resume_contacts` | Ordered independent Link/Contact IDs with owner cascade and target restrict |
| `resume_projects` | Ordered Project IDs keyed by resume ID and project ID |
| `resume_skill_groups`, `resume_skill_group_skills` | Ordered groups and ordered Skill references |
| `inquiries` | Contact inquiries and status |
| `notification_jobs`, `cache_invalidation_jobs` | Durable side-effect jobs; infrastructure tables |
| `inquiry_idempotency` | Request key, request fingerprint and created inquiry reference, with bounded retention |
| `users`, `user_roles` (Phase 3) | User roots, unique normalized username, optional contact email, password verifier, status, AuthVersion and Role-ID memberships |
| `roles`, `role_permissions` (Phase 3) | Role roots with unique normalized name and unique permission-code memberships |
| `auth_sessions`, `auth_refresh_tokens` (Phase 3) | Session ID, User ID, expiry/revocation; hashed refresh tokens, family/rotation lineage, consumed/revoked timestamps; no plaintext tokens |
| `admin_audit_events` (Phase 3) | Append-only actor ID, action, resource ID, outcome, request ID and timestamp; no credentials or full inquiry bodies |

Use foreign keys and uniqueness for membership identity; cascade only within ownership boundaries. Singleton constraint for Profile and Resume. Index project/article/cheat-sheet slug, status/type/order as applicable, article published date, and relationship FKs. Store DisplayOrder and FeaturedOrder as integer columns with non-negative check constraints (nullable FeaturedOrder). Add article search index only if justified; begin with parameterized title/description search. Avoid N+1 queries by joining or batch loading referenced skill/project DTOs. Use PostgreSQL connection-pool settings and statement timeouts; keep transactions short and avoid external I/O inside them.

## 5. Public website API contracts

These routes are for the existing public website. Admin endpoints are separate and planned for Phase 3. All paths in this table share `/api/v1` except health checks.

| Method | Path | Query or command / response |
| --- | --- | --- |
| GET | `/profile` | GetProfile; name, title, short summary, image and public contact fields |
| GET | `/profile/image` | GetProfileImage; image URL, alt text and optional dimensions |
| GET | `/profile/links` | GetProfileLinks; resolve Profile-owned Link-ID selections |
| GET | `/profile/highlight-skills` | GetProfileHighlightSkills; ordered skill name/icon DTOs |
| GET | `/projects` | ListProjects; published projects, pagination and optional search |
| GET | `/projects/featured` | ListFeaturedProjects; ordered featured published cards |
| GET | `/projects/{slug}` | GetProjectBySlug; published project details |
| GET | `/articles` | ListArticles; published metadata, pagination and search, including `contentModifiedAt` for sitemap generation |
| GET | `/articles/featured` | ListFeaturedArticles; ordered featured published article cards |
| GET | `/articles/{slug}` | GetArticleBySlug; published detail, Medium URL, optional body, `contentLanguage` and `contentModifiedAt` |
| GET | `/cheat-sheets` | ListCheatSheets; ordered published metadata, section/command counts and optional pagination/search |
| GET | `/cheat-sheets/{slug}` | GetCheatSheetBySlug; published detail with structured sections/blocks, source metadata and counts |
| GET | `/resume/summary` | GetResumeSummary; summary paragraphs |
| GET | `/resume/experiences` | ListResumeExperiences; ordered experiences and derived date/duration display |
| GET | `/resume/education` | ListResumeEducation; ordered education entries |
| GET | `/resume/skills` | ListResumeSkills; ordered groups with resolved skill details |
| GET | `/resume/languages` | ListResumeLanguages; ordered language proficiency |
| GET | `/resume/projects` | ListResumeProjects; resolved ordered published project DTOs |
| GET | `/resume/certificates` | ListResumeCertificates; course/credential entries with preview/document URLs |
| GET | `/resume/contacts` | GetResumeContacts; ordered selected Contact projections with resolved links |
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

Implement content commands for seed/import and authenticated admin use cases; inquiries remain the only public mutation routes. Seed writes follow the same domain rules, use stable identities and run transactionally; they must not automatically overwrite subsequent owner edits. Initial content is installed by versioned migration 000008 from the CV preview and existing portfolio fixture: only empty aggregate tables are seeded, owned children are created with their new roots, and foreign-key references are inserted only when their stable targets exist. The explicit import command remains manual; startup never re-imports deleted content.

## 8. Phase 3 admin APIs, JWT authentication and authorization

Phase 3 exposes the existing content use cases and new identity/access use cases through `/api/v1/admin`. This section supersedes the earlier owner-session-only proposal. Implement the API first; the separate Next.js/React/TypeScript admin panel follows. The existing public frontend remains unchanged by this backend work.

### 8.0 Implementation status and concrete contracts

The Go API now exposes admin CRUD for all eleven aggregate roots, Resume-owned child/group CRUD and ordering, publication commands, independent-root references, JWT login/refresh/logout/logout-all, CSRF bootstrap, account reads, password changes/resets, user role assignments, role permission replacement and the permission catalog. HTTP adapters delegate to feature-owned application slices; permissions are rechecked under the identity lock for privileged identity writes. Profile/Resume remain singletons. Draft-only Project/Article/CheatSheet edits do not enqueue public rebuilds. Published changes enqueue invalidation, a deduplicated rebuild request and a redacted audit event transactionally. Identity and inquiry changes do not use the public cache/rebuild path.

The committed OpenAPI is the concrete contract. Selected conventions for client integration:

- Article and Project admin lists accept `search` for case-insensitive literal matching against title and description before pagination. Project list reads return all attached and featured Skill IDs for each result.

- Ordinary list/detail and child collection/detail reads return typed admin DTOs with private version ETags. Root PATCH accepts only fields declared in that feature's Fields DTO. Body IDs/versions/credentials cannot bypass dedicated commands.
- `PUT /resume/{summary,projects,skills,cv}` uses `{ "value": ... }`; CV additionally accepts `previewUrl`. Skills uses an array of `{id,name,displayOrder,skillIds}`. GET uses the matching versioned value shape. Empty replacement arrays must be supplied explicitly; omission is not an implicit clear.
- Child and group reorder PUT bodies are complete arrays of child IDs, using the Resume If-Match version. Content reorder bodies are arrays of `{id,expectedVersion,displayOrder,featuredOrder}`.
- Resume skill/contact/link and Profile link PATCH bodies contain `add` and `remove` ID arrays. Skill PATCH additionally requires an existing `groupId`. Each operation accepts at most 100 unique IDs; overlap is invalid. Membership addition/removal is idempotent, preserves retained order, appends additions and still checks/increments the owner version. References never mutate/delete their target aggregates.
- Admin Course CRUD uses `/resume/courses`; public `/resume/certificates` remains unchanged. SkillGroup CRUD/order uses `/resume/skills/groups`. Root Contact and Link CRUD is independent of Resume.
- Login requires the allowed Origin and a signed CSRF proof from GET `/auth/csrf`; the latter returns `csrfToken` and sets a host-only HttpOnly cookie. Send the token in X-CSRF-Token and include cookies for login/refresh/logout. Login returns an RS256 access JWT plus minimal User and sets the HttpOnly refresh cookie. Access expires after 15 minutes; refresh families have 7-day absolute and 24-hour idle expiry. Refresh rotation/replay detection is transactional. Logout works without an unexpired access token. Forced-password-change principals cannot access content or identity operations.
- Assets upload accepts raw PNG/JPEG/PDF bytes (not multipart), up to 5 MiB, at POST `/assets`. The response contains an asset ID, public URL, actual content type and size. Configure an external storage directory/volume and separately hosted public base URL; no public asset-file server is added to the API. JSON content-editor requests allow Markdown up to the domain's 2 MiB limit plus JSON overhead.
- GET `/publishing/jobs` shows Pending/Triggered/Failed trigger delivery, with bounded retries. Triggered means the configured HTTPS webhook accepted the request; actual website build completion must be verified with the external build provider. No webhook configuration means no outbound trigger calls; jobs remain pending.

Schema upgrades preserve old Link IDs and contact values in migration 000002 and create the identity/refresh/audit/asset/publishing schema in later migrations. 000002 deliberately refuses automatic downgrade: shared links cannot safely be collapsed back into Resume-owned rows without reviewed reconciliation. Back up before migration; use a reviewed restore/forward migration if necessary. User deletion is a tombstone; last-owner checks serialize concurrent demotion/disable/delete/reset operations. System roles and referenced roots cannot be deleted. Key rotation currently accepts one configured signing key at a time and requires re-login after replacement; multi-key overlap is a future operational enhancement.

Implementation checks: full Go compilation, unit/security tests, race checks and vet run locally. Real PostgreSQL/Redis integration and Docker runtime checks require available dedicated services; tests skip rather than use production resources when TEST_DATABASE_URL/TEST_REDIS_URL are absent. The public frontend and separate admin UI are not modified by this API implementation. Asset serving, webhook-provider build completion, backup/restore drills and production deployment remain operational work, not actions performed by this task.

### 8.1 Admin contracts and CRUD coverage

All paths below are relative to `/api/v1/admin`. List/detail reads use admin-only DTOs, include drafts/management fields, and bypass public Redis caches. Admin/auth responses use `Cache-Control: no-store`; no access/refresh tokens, password hashes, session secrets or internal credential fields appear in resource DTOs. User and Role reads are never public.

| Aggregate | Create | Read | Update | Delete |
| --- | --- | --- | --- | --- |
| Profile | `POST /profile` | `GET /profile` | `PATCH /profile` | `DELETE /profile` |
| Resume | `POST /resume` | `GET /resume` | `PATCH /resume` | `DELETE /resume` |
| Project | `POST /projects` | `GET /projects`, `GET /projects/{id}` | `PATCH /projects/{id}` | `DELETE /projects/{id}` |
| Article | `POST /articles` | `GET /articles`, `GET /articles/{id}` | `PATCH /articles/{id}` | `DELETE /articles/{id}` |
| CheatSheet | `POST /cheat-sheets` | `GET /cheat-sheets`, `GET /cheat-sheets/{id}` | `PATCH /cheat-sheets/{id}` | `DELETE /cheat-sheets/{id}` |
| Contact | `POST /contacts` | `GET /contacts`, `GET /contacts/{id}` | `PATCH /contacts/{id}` | `DELETE /contacts/{id}` |
| Link | `POST /links` | `GET /links`, `GET /links/{id}` | `PATCH /links/{id}` | `DELETE /links/{id}` |
| Skill | `POST /skills` | `GET /skills`, `GET /skills/{id}` | `PATCH /skills/{id}` | `DELETE /skills/{id}` |
| Inquiry | `POST /inquiries` | `GET /inquiries`, `GET /inquiries/{id}` | `PATCH /inquiries/{id}` | `DELETE /inquiries/{id}` |
| User | `POST /users` | `GET /users`, `GET /users/{id}` | `PATCH /users/{id}` | `DELETE /users/{id}` |
| Role | `POST /roles` | `GET /roles`, `GET /roles/{id}` | `PATCH /roles/{id}` | `DELETE /roles/{id}` |

Profile and Resume stay singletons: POST creates only when absent (otherwise 409), GET returns the configured root or 404, PATCH requires an existing root, DELETE removes it and its owned children. A new POST can recreate a deleted singleton. Do not silently upsert on PATCH or introduce multiple portfolio owners. Profile/Resume deletion is Owner-only in the initial policy; public section queries return 404 until recreated, with dependent composite projections treating optional sections as absent. Store asset references only; deleting a root never deletes shared physical files.

Ordinary collection creates return 201 with a Location header and admin DTO; reads and updates return 200; deletes return 204. All root DTOs carry `version` and a private strong ETag. Require `If-Match` containing the expected version for root PATCH/PUT/DELETE and lifecycle mutations; missing preconditions return 428, stale versions return 409 consistently with existing command conflict semantics. Do not reuse the public representation ETag for concurrency. Singleton section changes and child operations use the owning root's version. Batch reorders supply an expected version per affected root in the body and are all-or-nothing. Lists accept bounded page/limit and allowlisted filters/sorts; IDs are positive decimal strings, and literal action paths are reserved.

Use explicit field allowlists: User PATCH edits username, display name, optional contact email and status; password changes and role assignments use separate commands. Role PATCH edits name/description; permissions use a separate replacement command. User creation takes username, display name, an initial password, optional contact email and optional RoleIds; apply `users.assign_roles` and grant-ceiling checks when initial roles are supplied. Role creation with initial permissions applies the same grant-ceiling and reserved-capability rules as permission replacement; no create route bypasses authorization policy. Inquiry PATCH edits validated message/contact fields and status, recording who changed them; it does not fabricate a new public submission. Admin Inquiry POST is a manually recorded inquiry and does not enqueue outbound email unless a separate notification action is introduced. Inquiry deletion cancels pending notification work and removes related idempotency records transactionally; a notification already handed to SMTP cannot be recalled. User DELETE tombstones the account and revokes sessions, preserves audit attribution, and cannot delete the final active owner; account restoration is outside this phase. Role DELETE rejects system roles and referenced roles. Referenced Skill/Project deletion returns 409 instead of silently cascading across roots.

### 8.2 Content lifecycle, ordering and Resume-owned endpoints

#### Contracts used by the admin panel

- **Skill autocomplete.** Extend `GET /api/v1/admin/skills` with optional `q`. For example, `GET /api/v1/admin/skills?q=py&limit=8` powers the Projects and Profile pickers. Trim and normalize the query, perform case-insensitive partial matching against the normalized Skill name, and filter before pagination. Rank prefix matches first, then sort by normalized name and ID. A blank or omitted `q` preserves normal listing behavior. Use the existing paginated admin Skill DTO with ID and name, bounded page and limit, and the `skills.read` permission. Match query text literally, including any wildcard characters.
- **Article discovery metadata.** Accept `contentLanguage` on `POST /api/v1/admin/articles` and `PATCH /api/v1/admin/articles/{id}`, and return it on admin detail reads. Validate language tags and default existing articles to `en`. Return it on public article detail. Expose optional `contentModifiedAt` on public article list and detail responses. Set it in Go when substantive published content changes, such as the body, excerpt, title, or discovery metadata. Placement and display-order edits leave the timestamp unchanged. The public website uses it for sitemap and structured data after rebuilding.

See the [admin implementation plan](../admin/implementation-plan.md) for the screen-to-API mapping, including the existing Contact and Resume operations used by the Profile form.

| Method | Path | Command / behavior |
| --- | --- | --- |
| POST | `/{resource}/{id}/publish` | Publish Project, Article or CheatSheet after domain validation |
| POST | `/{resource}/{id}/unpublish` | Return the root to Draft and remove public visibility |
| POST | `/{resource}/{id}/archive` | Archive Project, Article or CheatSheet |
| PUT | `/{resource}/order` | Atomic reorder for projects, articles and cheat sheets; projects/articles accept display and featured order |
| GET, PATCH | `/profile/links` | Read/patch ordered Link-ID references on Profile |
| GET, PUT, DELETE | `/profile/image` | Read/set/remove the Profile-owned image reference |
| GET, PUT | `/profile/highlight-skills` | Read/replace ordered Skill IDs on Profile |
| GET, PUT | `/resume/summary` | Read/replace summary paragraphs |
| GET, POST | `/resume/{section}` | List/create owned experiences, education, courses or languages |
| GET, PUT, PATCH, DELETE | `/resume/{section}/{childId}` | Read/update/remove an owned child |
| PUT | `/resume/{section}/order` | Atomically reorder owned children using the Resume version |
| PATCH | `/resume/contacts` | Add/remove existing Contact-ID references |
| PATCH | `/resume/links` | Add/remove existing Link-ID references; not Link CRUD |
| PATCH | `/resume/skills` | Add/remove existing Skill IDs in a specified Resume SkillGroup |
| GET | `/resume/references` | Read all reference selections with Resume version |
| GET, PUT | `/resume/projects` | Read/replace selected Project IDs and selection order only; never edit Project records |
| GET, PUT | `/resume/skills` | Read/replace grouping and existing Skill-ID selections only; never edit Skill records |
| GET, POST | `/resume/skills/groups` | List/create a Resume-owned SkillGroup |
| GET, PATCH, DELETE | `/resume/skills/groups/{childId}` | Read/update/remove a SkillGroup and its ordered Skill IDs |
| PUT | `/resume/skills/groups/order` | Reorder SkillGroups using the Resume version |
| GET, PUT, DELETE | `/resume/cv` | Read/set/clear CV document and preview references |
| POST | `/assets` | Upload a validated image/PDF and return a reusable reference |

`{resource}` expands **only** to `projects`, `articles`, `cheat-sheets`; `{section}` expands **only** to `experiences`, `education`, `courses`, `languages`. Generate an explicit OpenAPI path for every expansion, not a runtime arbitrary-resource handler. Public `certificates` maps to Resume-owned Course entities; admin CRUD uses `courses`. Resume root PATCH changes summary/CV fields; nested routes change children/selections. Profile PATCH changes identity/location/highlight fields and image; the image/highlight routes are focused commands with the same version checks. Project/Article PATCH accepts domain `type` (`Normal`/`Featured`), `displayOrder`, `featuredOrder`; public `featured` remains a derived DTO boolean, not another stored flag.

Resume admin root/selection write DTOs accept IDs and grouping/order metadata, never nested Project/Article/Skill/Contact/Link create/update payloads. Updating or deleting Resume affects its owned children and selection rows only; it cannot change/delete referenced roots. Updating a Project or Skill uses that root's version and does not increment Resume.Version merely because a read projection changes. Removing a selection never deletes the selected root. Public Resume query projections may resolve Project/Skill details using joins/batch reads without changing aggregate ownership. `resume.update` cannot authorize Project, Article or Skill mutation; their own permissions and handlers are required.

All Resume-owned child writes load and mutate Resume through its domain methods/repository; no child aggregate repositories or separate child versions. Query handlers can use narrow section read repositories. Reject unknown children, duplicate IDs, invalid dates and missing reference roots; reorder requires exactly the relevant collection membership. Reserve `order`, `groups`, `publish`, `unpublish`, `archive` and other literal routes so they never resolve as IDs.

Persist successful public content changes, public-cache invalidation jobs and deduplicated website rebuild requests in one transaction. Cache ownership stays in the application layer. The static website shows changes after a successful rebuild; a database save and a failed rebuild must be distinguishable. Authentication, User/Role and Inquiry writes never populate or invalidate the public content cache. Use external asset storage, validate content types/sizes, generate storage keys server-side, and refuse deletion of referenced assets if asset deletion is later added.

### 8.3 JWT authentication API

| Method | Path | Input / result |
| --- | --- | --- |
| GET | `/auth/csrf` | Bootstrap a CSRF token cryptographically bound to a host-only HttpOnly cookie; no session required |
| POST | `/auth/login` | Username/password; return short-lived JWT access token, `tokenType: Bearer`, `expiresIn` and minimal User; set refresh cookie |
| POST | `/auth/refresh` | Refresh cookie plus CSRF/origin protection; atomically rotate refresh token and return a new access token |
| POST | `/auth/logout` | Revoke the session identified by the refresh cookie and clear it; idempotent even when access token has expired |
| POST | `/auth/logout-all` | Valid bearer token; revoke all sessions for the current User and increment AuthVersion |
| GET | `/auth/me` | Current User identity, effective roles/permissions and password-change requirement; no secrets |
| PUT | `/auth/password` | Current/new password with valid bearer token; update verifier, revoke all sessions, require login again |
| PUT | `/users/{id}/roles` | Replace User RoleIds with expected User version; requires `users.assign_roles` |
| PUT | `/users/{id}/password` | Privileged reset with expected User version; requires `users.reset_password`, sets MustChangePassword and revokes sessions |
| PUT | `/roles/{id}/permissions` | Replace codes from permission catalog with expected Role version; requires `roles.update` |
| GET | `/permissions` | Read fixed permission catalog for role editors; requires `roles.read` |

**Username/password login contract**

`POST /api/v1/admin/auth/login` with `Content-Type: application/json`:

```json
{
  "username": "nikoo",
  "password": "<password>"
}
```

The password above is a placeholder, not a configured/default credential. The account must already exist through owner bootstrap or authorized User creation. Browser requests also supply the CSRF proof from `/auth/csrf` as `X-CSRF-Token` and include the corresponding cookie.

On success return **200 OK**, `Cache-Control: no-store`, the refresh cookie, and:

```json
{
  "accessToken": "<jwt>",
  "tokenType": "Bearer",
  "expiresIn": 900,
  "user": {
    "id": "<user-id>",
    "username": "nikoo",
    "displayName": "Nikoo",
    "mustChangePassword": false
  }
}
```

`expiresIn` is seconds and derives from the configured access TTL; JWT/User IDs above are illustrative placeholders. The refresh token is only in the HttpOnly cookie. A forced-password-change account receives restricted access as defined below.

Username policy: 3–64 ASCII letters, digits, dot, underscore or hyphen; trim surrounding whitespace and lowercase for canonical lookup. Store the submitted display spelling separately in Username. Apply the same rules in bootstrap, User create/update and login; enforce a unique database index on NormalizedUsername. Password is required and passed unchanged to the password-verification adapter; never trim, lowercase or otherwise normalize it. Requests contain exactly `username` and `password`, not `email`, a User object, Role IDs or client-supplied permissions.

The `Login` application slice validates the request, looks up the User by NormalizedUsername through a narrow authentication reader, verifies its password hash, checks account eligibility, persists the refresh session and issues a JWT through injected ports. Missing/invalid fields return 400; unknown usernames, wrong passwords, disabled or deleted accounts return the same **401** error code `invalid_credentials` and message `Invalid username or password.` Use equivalent password-verification work for unknown usernames to reduce timing differences, bounded by login rate/concurrency limits. Throttling returns 429 and required storage failures return 503. Successful login never creates a User implicitly. Tests cover case-insensitive username lookup, unchanged password handling, generic credential errors and safe token/session creation.

Login and refresh do not require an access token; they validate credentials or refresh proof respectively. Logout authenticates its session with the refresh proof and applies the same CSRF/origin protections as refresh. All other endpoints require a valid access token and applicable permissions; a User marked MustChangePassword can only inspect `/auth/me`, change its own password or log out. There is no public signup and no anonymous password-reset endpoint in this phase.

Chosen initial settings (configurable and subject to deployment review): access TTL **15 minutes**, refresh family absolute TTL **7 days**, idle TTL **24 hours**, maximum allowed clock skew **30 seconds**. Rotation does not extend the family absolute expiry. Use a maintained Go JWT library and an infrastructure signing/verification adapter with **RS256**, a fixed algorithm allowlist, managed signing keys and `kid`-based rotation from a configured local key set. Do not resolve arbitrary token-supplied key URLs. JWT claims: `iss`, `aud`, `sub` (User ID), `sid` (session ID), `jti`, `iat`, `nbf`, `exp`, `auth_version`; use a distinct access-token type. Validate signature, type, required claims, issuer, audience and time claims before accepting a principal. JWT payloads contain identifiers, not credentials or confidential profile data.

The admin browser sends the access token as `Authorization: Bearer ...` and keeps it in memory only. Use a host-only HttpOnly, Secure-in-production, SameSite=Strict refresh cookie scoped to `/api/v1/admin/auth`; never return refresh secrets in JSON or persist tokens in local/session storage. Same-site admin/API hosting is the initial deployment assumption. Check allowed Origin and a CSRF token on cookie-authenticated refresh/logout/login flows; login obtains the CSRF token through a small no-store `GET /auth/csrf` bootstrap endpoint (no session required). Allow only explicit admin origins for credentialed CORS. Logout clears the cookie with the same attributes/path used to set it. A future Next.js BFF can keep both tokens server-side without changing the Go authorization contract.

Store a hash of each cryptographically random opaque refresh token in PostgreSQL. Associate tokens with a session/family and retain consumed token hashes until family expiry to detect replay. Refresh locks/checks and consumes the current token, creates its successor and commits atomically; reuse of a consumed token revokes the family. Serialize refresh in the client (including cooperating tabs), and test concurrent requests so duplicate rotation cannot create two valid successors. Missing, expired, disabled, revoked and replayed authentication returns 401 without leaking credential details.

JWT access is intentionally backed by an authoritative PostgreSQL check on every protected use case: session active/not expired, User active, AuthVersion equal and current Role permissions allowed. Logout, disable, password reset and Role changes therefore take effect on subsequent requests without waiting for JWT expiry. Logout cannot stop a request already authorized/in flight; critical identity writes recheck relevant permissions/invariants inside their transaction. Do not trust stale role claims or Redis for access decisions. If identity/session storage is unavailable, return 503 and perform no protected operation. Redis remains a public-content cache; session revocation is durable in PostgreSQL.

Password verification uses a maintained Argon2id implementation behind a password-service port, random salts, encoded parameters and a cost benchmark on deployment hardware. Reject oversized requests before hash work, rate-limit login/refresh by account and trusted client IP with bounded infrastructure storage, and use generic invalid-credential errors. Do not log passwords, Authorization/cookie values, tokens or their hashes. Rehash on successful login when policy parameters change. Protect bootstrap secrets and private signing keys with deployment secret management; no default admin passwords or checked-in keys.

### 8.4 Roles and application authorization

Permissions use resource/action codes; API route guards and application policies share the same explicit mapping. A valid JWT alone never grants admin access. Default deny, validate authorization for every use case and constrain projections to permitted fields. The application receives a verified Actor context through an injected interface, so commands invoked outside HTTP cannot accidentally bypass authorization. Bootstrap/import are explicitly privileged CLI contexts, not an anonymous bypass flag accepted from clients.

| Permission family | Codes | Initial role grants |
| --- | --- | --- |
| `profile`, `resume` | `.read`, `.create`, `.update`, `.delete` | Owner all; Editor read/create/update; Viewer read |
| `projects`, `articles`, `cheat_sheets`, `skills`, `contacts`, `links` | `.read`, `.create`, `.update`, `.delete` | Owner and Editor all; Viewer read |
| Publication for `projects`, `articles`, `cheat_sheets` | `.publish` | Owner and Editor |
| `inquiries` | `.read`, `.create`, `.update`, `.delete` | Owner and Editor; Viewer none |
| `assets` | `.create` | Owner and Editor |
| `users` | `.read`, `.create`, `.update`, `.delete`, `.assign_roles`, `.reset_password` | Owner only |
| `roles` | `.read`, `.create`, `.update`, `.delete` | Owner only |

These are finite code expansions, not wildcard grants. Reserve `cheat_sheets` as the permission family for the `/cheat-sheets` route. Ordering/features use the corresponding `.update`; publish/unpublish/archive require `.publish`. Child CRUD and selection changes use `resume.update` and child reads use `resume.read`; root creation/deletion use their distinct permissions. Image mutation uses `profile.update`, image reads use `profile.read`; uploads require `assets.create`. Authenticated self-service auth endpoints have identity/session checks rather than arbitrary content permissions. Owner is an admin role, not ownership of a different public Profile or Resume.

Return 401 for missing/invalid authentication, 403 for insufficient permission, 404 for absent permitted resources, 409 for uniqueness/reference/last-owner/concurrency conflicts, 428 for missing write preconditions, 429 for throttling, and 503 for required dependency failures. Authorization precedes resource lookup where possible. Record successful mutations and credential/session/security events with safe metadata; rejected requests use a separate audit transaction/log sink so rollback cannot erase evidence. Define retention and cleanup for sessions, refresh lineage and audit records.

### 8.5 Vertical slices and infrastructure work

Keep `internal/application/features/<feature>/` and add a file per admin use case: `create.go`, `list_admin.go`, `get_admin.go`, `update.go`, `delete.go`, plus dedicated `publish.go`, `assign_roles.go` or `set_permissions.go` as appropriate. Command/query request DTOs, response DTOs and narrow consuming interfaces belong with their slice; share a feature DTO only where contracts actually match. Do not create a monolithic admin handler, DTO registry or generic resource controller. Keep public queries and admin queries separate even when they read the same tables.

Add domain repository contracts for User and Role, plus infrastructure implementations under `persistence/postgres/user_repository.go`, `role_repository.go` and per-query read files. Extend the unit of work with transaction-bound User/Role repositories, session writes and audit/outbox writers. Token/password/session/permission-resolution ports belong to their consuming application slices; infrastructure provides JWT/password adapters and PostgreSQL session storage. HTTP middleware parses and validates authentication using these application services, maps errors, and delegates to typed handlers; it does not run queries or own business rules/caching.

Add reviewed migrations for identity/session/audit tables and constraints, including unique normalized usernames/role names, unique memberships and token hashes, FK restrict for Role references, user/session expiry indexes, and cascade cleanup only inside owned membership/session records. Tombstoning User keeps audit attribution intact. Extend OpenAPI with explicit admin schemas, bearer security for protected routes, cookie/CSRF requirements for auth routes, and documented preconditions/error contracts; generate TypeScript admin types only after the contract is reviewed.

### 8.6 Phase 3 delivery sequence and acceptance

| Milestone | Work items | Acceptance criteria |
| --- | --- | --- |
| A — Identity domain and persistence | User/Role roots, repositories, migrations, permission catalog, owner bootstrap and audit persistence | Unique identities; no secrets in DTOs/logs; referenced/system roles protected; concurrent last-owner changes cannot lock out administration |
| B — JWT and refresh lifecycle | Login, CSRF bootstrap, refresh, logout/all, me, own/reset password, session storage and signing-key configuration | Invalid signature/type/issuer/audience/time rejected; cookie/CSRF rules verified; refresh single-use/replay and key rotation tested; logout/disable/reset revoke subsequent access; dependency outage fails closed |
| C — User/Role CRUD and authorization | Admin identity slices, role assignments, permission replacement, route/application policies | Owner can manage accounts/custom roles; Editor/Viewer restrictions enforced; no self-escalation, no stale-role bypass, and no unauthenticated admin mutations |
| D — Content/admin CRUD | All eleven aggregate CRUD contracts, Resume-owned child commands, publication, ordering, image/CV references and inquiry management | Every listed endpoint has contract and relevant integration coverage; optimistic conflicts are atomic; referenced roots cannot be deleted; singleton recreation and public absence behave consistently |
| E — Assets and publishing | Upload validation, external storage and rebuild outbox/status | Save survives notification/rebuild failure; published changes invalidate cache and enqueue rebuild; identity/inquiry data stays outside public responses and caches |
| F — Admin client and operations | Separate Next.js admin panel, token handling, permission-aware controls, CI and Docker config | Login/edit/publish/logout flow tested; direct calls cannot bypass UI restrictions; no frontend changes as part of API implementation; no automatic production deployment |

Required tests focus on authorization boundaries, concurrent owner/refresh/reorder updates, transactional rollback, field allowlists, root/child ownership and public/private separation. Extend architecture tests to prevent JWT/ORM/HTTP dependencies in domain/application, and prohibit Redis/repository access in HTTP adapters. Re-run existing public API tests to preserve Phase 2 contracts.

Security references used for this design: [JWT best current practices (RFC 8725)](https://www.rfc-editor.org/rfc/rfc8725.html), [refresh-token replay/rotation guidance (RFC 9700 §4.14)](https://www.rfc-editor.org/rfc/rfc9700.html#section-4.14), [OWASP authorization](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html), [OWASP password storage](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html), and [OWASP browser storage](https://cheatsheetseries.owasp.org/cheatsheets/HTML5_Security_Cheat_Sheet.html). The refresh design adopts the cited replay protection; this local login API is not a full OAuth authorization server.

## 9. Docker, configuration and security

- Multi-stage Dockerfile builds a Go binary and runs it as a non-root user in a small runtime image. Docker Compose includes `api`, `postgres`, `redis`, plus a one-shot migration service before the API starts. Persist PostgreSQL data with a volume; Redis cache persistence is optional. Expose API only by default; database/cache stay on internal networks.
- `DATABASE_URL`, `REDIS_URL`, `HTTP_PORT`, request/DB/cache timeouts, cache TTL, allowed frontend origins, logging and notification settings via environment variables. Phase 3 adds JWT issuer/audience, signing-key file/secret references and active key ID, access/refresh lifetimes, admin-origin allowlist, cookie security, password cost and bootstrap secret inputs; validate these at startup without logging values. `.env.example` contains placeholders, never secrets. Production uses managed secrets, TLS, restricted credentials, and backups.
- Startup checks required configuration and DB connectivity. Cache outage is a degraded condition. Configure HTTP body limits, read/write/idle timeouts, recovery, graceful shutdown for requests and workers, CORS allowlist if cross-origin requests are required, and log redaction. Avoid leaking stack traces and connection strings through error responses.
- CI: formatting, `go vet`, tests/race checks, build, migration checks, API contract checks, Docker build. Add structured metrics for request latency/errors, DB pool pressure, cache hit/miss/failure, notification backlog and failures.

## 10. Phase 2 implementation roadmap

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
- Decisions for review: GORM as ORM, standard Go HTTP router, logical CQRS in one DB, independent Contact/Link roots and Resume-owned SkillGroup metadata, global public cache generation, and conventional Go folder layout. Phase 3 is specified in section 8, including separate Skill CRUD from Resume skill selection. Implemented reference defaults: ordered ContactIds, first selected Contact supplies backwards-compatible public Profile email/phone; owner-specific Link-ID ordering; Skill PATCH targets an existing group. Additional target defaults for review: separate User/Role roots, Owner/Editor/Viewer roles, RS256 JWTs with 15-minute access expiry, rotating refresh cookies with 7-day absolute/24-hour idle expiry, PostgreSQL authorization checks per protected request, and tombstoned User deletion. See section 8.0 for the implemented subset; the full target authentication/identity workflows remain incomplete.
