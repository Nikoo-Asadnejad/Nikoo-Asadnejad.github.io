# Portfolio Website Specification

## Target architecture

- `backend/`: Go HTTP API containing all business logic, validation, authentication, public website endpoints, and protected admin endpoints.
- PostgreSQL: persistent storage for website content, resume data, inquiries, notification jobs, and admin users, roles and refresh sessions.
- `frontend/`: existing public website using Next.js, React, and TypeScript; consumes the website APIs.
- `admin/`: separate administration panel using Next.js App Router, React, and TypeScript; consumes the protected admin APIs.
- The Go service owns database access and authorization. Neither Next.js application connects directly to PostgreSQL. Next.js route handlers, if needed for integration, do not duplicate backend business logic.
- Maintain distinct public and admin request/response contracts in OpenAPI. Generate TypeScript API types for both clients from those contracts.

Phase 1 below describes the static baseline. Phases 2 and 3 describe the target backend and admin implementation.

## Phase 1 - Static portfolio

Build a host-ready Next.js App Router site in `frontend/` with TypeScript, Tailwind CSS, static data, and no API or backend dependency. `npm run build` must generate a portable `out/` directory.

### Routes

- `/` - portrait-led introduction, professional summary, technology icons, featured projects, social links, CV download, and contact call to action.
- `/projects/` - six GitHub projects with accurate descriptions, technologies, featured state, and repository links.
- `/resume/` - complete experience, grouped skills, education, certifications, and CV download.
- `/contact/` - public contact details and a validated form that prepares a message in the visitor's email application.

### Content source

The supplied CV and cover letter are authoritative for the summary, experience, education, certifications, project descriptions, and contact information. The GitHub profile supplies the current pinned project set. The supplied portrait is the only profile image used.

### Design and accessibility

Use the supplied navy portfolio references as direction: deep navy backgrounds, lighter blue surfaces, cyan and magenta accents, rounded panels, restrained motion, responsive layouts, semantic HTML, keyboard focus states, reduced-motion support, and readable body text of at least 16px. Do not invent metrics, skill percentages, testimonials, awards, client counts, project totals, or demo links.

### Hosting

Keep Phase 1 fully static. Include static export configuration, Nginx configuration, a multi-stage Docker image, and README instructions for serving `out/` directly or with the container. Do not deploy automatically.

### Verification

Run ESLint, TypeScript checking, a production build, route checks against the exported site, asset and link checks, and a Docker build when a Docker daemon is available. Keep `backend/` untouched.

## Later phases

Phase 2 will introduce the Go API, PostgreSQL-backed website content, articles, cheat sheets, resume/profile data, and work-together inquiries. Phase 3 will add protected administration APIs in Go and a separate Next.js, React, and TypeScript admin panel. Neither is part of the Phase 1 implementation.

## Phase 2 - Backend implementation plan

Use a single modular Go API backed by PostgreSQL and Redis for public read caching. Keep content, cheat sheets, resume, profile, and inquiries as separate modules within the same application. See [the detailed backend plan](../backend/plan.md) for aggregate boundaries, ordering, CQRS, and implementation details.

### Public website API endpoints

These are the APIs consumed by the public website, including all requested resume, profile image, and featured endpoints. They are not admin APIs. All content endpoints below use GET and return published content only; inquiry submission uses POST. Paths share the `/api/v1` prefix, except infrastructure health checks.

| Method | Endpoint | Purpose |
| --- | --- | --- |
| GET | `/api/v1/projects` | Paginated published portfolio projects, with stable ordering. |
| GET | `/api/v1/projects/featured` | Published projects marked as featured, ordered for the homepage. |
| GET | `/api/v1/projects/{slug}` | Published project details; unknown or unpublished slugs return 404. |
| GET | `/api/v1/articles` | Paginated published article metadata with search. |
| GET | `/api/v1/articles/featured` | Published articles marked as featured, ordered for the homepage. |
| GET | `/api/v1/articles/{slug}` | Published article metadata and its external article URL. |
| GET | `/api/v1/cheat-sheets` | Ordered published cheat sheets and summary counts. |
| GET | `/api/v1/cheat-sheets/{slug}` | Published cheat sheet with structured sections, blocks and source metadata. |
| GET | `/api/v1/resume/experiences` | Ordered work experience, including employer, role, dates, and achievement bullets. |
| GET | `/api/v1/resume/summary` | Professional summary text. |
| GET | `/api/v1/resume/skills` | Ordered skill groups and their skills. |
| GET | `/api/v1/resume/languages` | Languages and their stated proficiency levels. |
| GET | `/api/v1/resume/projects` | Ordered projects selected for the resume, referencing the shared project records. |
| GET | `/api/v1/resume/certificates` | Ordered certificates with title, issuer, optional issue date, credential URL, and document/preview URLs when available. |
| GET | `/api/v1/profile/image` | Profile image metadata: image URL, alternative text, and dimensions. Image bytes are served as static assets. |
| POST | `/api/v1/inquiries` | Validate and persist a contact or work-together inquiry. |
| GET | `/health/live` | Process liveness. |
| GET | `/health/ready` | Readiness, including database connectivity. |

Register or reserve the literal `featured` paths so they cannot be interpreted as project or article slugs. Featured endpoints reuse the same records as listing endpoints. Resume selection and homepage featuring are independent flags/orderings; do not duplicate project content.

### Storage and contracts

- Store projects, article metadata, cheat-sheet Markdown and source metadata, work experiences, resume summary, skill groups and skills, languages, certificates, profile image metadata, inquiries, and notification jobs in PostgreSQL.
- Import existing frontend content without inventing or changing professional claims. Preserve article destination URLs and certificate assets.
- Use explicit display ordering for projects, articles, cheat sheets and resume collections. Projects and articles also have independent featured ordering; use a unique secondary key for deterministic ordering.
- Model current employment with a nullable end date. Preserve stated language levels without inventing numeric scores.
- Use unique project/article slugs and UTC timestamps. Define response schemas, validation limits, pagination bounds, and consistent error responses in OpenAPI.
- Return empty arrays for empty collections. Define missing singleton responses explicitly; return 404 when summary or profile image is not configured.
- Apply public cache headers and conditional requests for published content. Never cache inquiries or authenticated responses publicly.

### Implementation sequence and acceptance criteria

1. **Foundation:** configuration, routing, database migrations, structured logs, request IDs, health checks, graceful shutdown, and Docker Compose. Acceptance: API and database start locally with one command.
2. **Content and resume storage:** migrations and repeatable imports for existing project, article, resume, certificate, and profile data. Acceptance: imports preserve existing content without duplicate records.
3. **Public read APIs:** implement every GET endpoint above, published-content filtering, ordering, pagination/search where specified, and cache behavior. Acceptance: integration checks cover drafts, featured route resolution, resume project selection, empty collections, and missing records.
4. **Inquiries and notifications:** server validation, request-size limits, spam protection, rate limits, and duplicate-submission handling. Persist each inquiry and its notification job in one transaction. Process jobs asynchronously with bounded retries; retain failed jobs for review. Acceptance: an email failure cannot lose a stored inquiry.
5. **Frontend integration:** replace file-backed data with API responses during static builds; submit the contact form to the API at runtime. Import cheat-sheet Markdown into PostgreSQL and serve it through the API; retain the original Markdown as import sources and keep downloadable CV assets in Git initially. Acceptance: exported pages contain resume and featured content, and contact submissions show clear success/failure states.
6. **Production readiness:** CI, relevant integration tests, deployment configuration, database backups and restore verification, and monitoring. Acceptance: reproducible deployment and a verified recovery procedure. Do not deploy automatically.

Keep static generation initially. Published content changes require a frontend rebuild; Phase 3 publishing should trigger that rebuild. Immediate content updates without rebuilds would require a separate move to server rendering. Keep API and website under one origin where practical.

## Phase 3 - Authenticated administration

### Admin API endpoints - Go backend

All paths use `/api/v1/admin`. The [detailed backend plan, section 8](../backend/plan.md#8-phase-3-admin-apis-jwt-authentication-and-authorization) is authoritative for admin contracts, domain ownership, permission codes, JWT/session behavior, migrations and acceptance criteria. The detailed backend plan distinguishes the implemented Contact/Link and Resume child APIs plus JWT access login/logout from the remaining target admin/identity workflows.

Use JWT bearer access tokens and role-based authorization for protected endpoints. Bootstrap the first Owner through an explicit CLI; there is no public registration. Authentication uses short-lived access JWTs and rotating opaque refresh tokens backed by PostgreSQL. This replaces the earlier session-cookie-only proposal; only the refresh proof is stored in a browser cookie.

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

**Project, Article and Skill are independent aggregate roots with their own CRUD, repositories, versions and lifecycle.** Resume stores Project/Skill/Contact/Link IDs and selection/grouping metadata only; it does not own their records, and has no Article relationship in the current model. Resume endpoints cannot create/update/delete Project, Article or Skill records; resolved public query DTOs do not imply aggregate ownership. Deleting Resume removes only owned children and reference rows, never the referenced roots.

Profile and Resume remain singletons: POST only when absent, PATCH only when present, deletion removes owned children only, and recreation is explicit. User is independent of the public Profile and owns Role-ID assignments; Role owns permission codes from a fixed catalog. User deletion disables/tombstones the account and revokes sessions. Protect the last active Owner against concurrent deletion, disable or demotion. Reject deletion of system/referenced roles and referenced Project/Skill records. Every mutation checks permissions and concurrency in the application use case.

| Method | Additional endpoint | Purpose |
| --- | --- | --- |
| GET | `/auth/csrf` | No-session CSRF bootstrap for browser authentication flows |
| POST | `/auth/login` | Validate `username`/`password`, return JWT access token, set refresh cookie |
| POST | `/auth/refresh` | Rotate refresh token and issue access JWT |
| POST | `/auth/logout` | Revoke refresh session and clear cookie, including when access has expired |
| POST | `/auth/logout-all` | Revoke all current User sessions |
| GET | `/auth/me` | Current identity, roles, permissions and forced-password-change status |
| PUT | `/auth/password` | Change own password and revoke sessions |
| PUT | `/users/{id}/roles` | Replace User role assignments |
| PUT | `/users/{id}/password` | Privileged password reset, force change and revoke sessions |
| PUT | `/roles/{id}/permissions` | Replace permission codes |
| GET | `/permissions` | Read the fixed permission catalog for role management |
| POST | `/{resource}/{id}/publish`, `/{resource}/{id}/unpublish`, `/{resource}/{id}/archive` | Project/Article/CheatSheet lifecycle commands; each suffix is a separate full path |
| PUT | `/{resource}/order` | Atomic expected-version reorder for projects, articles and cheat sheets |
| GET, PUT, DELETE | `/profile/image` | Manage the Profile-owned image reference |
| GET, PUT | `/profile/highlight-skills` | Replace ordered catalog Skill references |
| GET, PUT | `/resume/summary` | Read/replace professional summary |
| GET, POST | `/resume/{section}` | List/create owned experiences, education, courses or languages |
| GET, PUT, PATCH, DELETE | `/resume/{section}/{childId}` | Read/update/remove an owned entity through Resume |
| PUT | `/resume/{section}/order` | Atomic Resume-owned section reorder |
| GET | `/resume/references` | Read selections and owning Resume version |
| PATCH | `/resume/contacts`, `/resume/skills`, `/resume/links` | Add/remove references; Skill PATCH targets an existing group |
| GET, PATCH | `/profile/links` | Read/patch Profile Link-ID references |
| GET, PUT | `/resume/projects` | Replace selected Project IDs/order only, without modifying Project roots |
| GET, PUT | `/resume/skills` | Read/replace grouping and selected Skill IDs only, without modifying Skill roots |
| GET, POST | `/resume/skills/groups` | List/create owned SkillGroups |
| GET, PATCH, DELETE | `/resume/skills/groups/{childId}` | Manage a Resume-owned SkillGroup |
| PUT | `/resume/skills/groups/order` | Reorder SkillGroups |
| GET, PUT, DELETE | `/resume/cv` | Read/set/clear document and preview references |
| POST | `/assets` | Upload a validated image/PDF to external storage |

Expand `{resource}` only to projects, articles and cheat sheets, and `{section}` only to the explicitly listed Resume collections. Use the complete paths and explicit schemas in OpenAPI; literal action routes cannot be interpreted as IDs. Resume children stay inside the Resume aggregate and use its expected version; they are not independent roots. Skill catalog CRUD is separate from resume grouping. Project/Article write contracts use `type` (`Featured`/`Normal`), `displayOrder` and `featuredOrder`; public `featured` remains derived.

Login is explicitly `POST /api/v1/admin/auth/login` with JSON `{ "username": "nikoo", "password": "<password>" }`. The example password is a placeholder; users are provisioned beforehand. Add required `Username` and unique `NormalizedUsername` to User; email is optional contact data, not a login identifier. Normalize username consistently for case-insensitive lookup and pass passwords unchanged. Success returns 200 with `accessToken`, `tokenType: Bearer`, `expiresIn` (seconds) and minimal User, plus the refresh cookie. Invalid credentials return a generic 401; see the detailed backend plan for the complete contract.

Initial roles are Owner (all permissions), Editor (portfolio and inquiry management, without identity management or singleton deletion), and Viewer (read-only portfolio administration, no inquiries or identities). Custom roles can be created through Role CRUD. Permission and role grants cannot exceed the actor's current authority; only an existing Owner grants Owner or identity-management capabilities. Default deny, with permission checks in every application use case. All protected requests validate current User/session status, security version and current Role permissions from PostgreSQL, so subsequent requests respect logout, disabling, password reset and permission changes immediately. Redis remains exclusively a public read cache.

Chosen authentication defaults: RS256, 15-minute JWT access tokens, 7-day absolute refresh family lifetime and 24-hour idle expiry. Validate signatures, fixed algorithm/type, issuer, audience and required claims; use managed keys and planned rotation. The browser keeps access JWTs in memory and sends Bearer headers; the refresh cookie is host-only, HttpOnly, Secure in production, SameSite=Strict, scoped to `/api/v1/admin/auth`. Refresh/logout/login require explicit origin and CSRF protections. Refresh rotation is transactional with replay detection and family revocation; passwords use an Argon2id adapter. No tokens in browser local/session storage. See the backend plan for security references and configuration details.

Admin reads include drafts and management metadata and use `Cache-Control: no-store`; public responses never expose these records or credentials. Require write preconditions using expected aggregate versions: missing precondition returns 428 and stale versions return 409. Unauthenticated requests return 401, insufficient permission 403, and unavailable identity storage 503 with no protected operation. Maintain redacted admin audit events. Validate actual upload content types and sizes, keep files outside the application container, and prevent deletion of referenced assets. Published changes persist cache-invalidation/rebuild jobs transactionally and appear on the static website after rebuilding.

### Admin panel - Next.js, React, TypeScript

Build the panel in `admin/`, independently of the public website's static export configuration. Use the existing portfolio design language with accessible forms and responsive navigation.

| Admin route | Function |
| --- | --- |
| `/admin/login` | Sign-in, refresh/logout and required password change |
| `/admin` | Permission-aware content and inquiry overview |
| `/admin/projects` | Project CRUD, draft/publish actions, featuring and ordering |
| `/admin/articles` | Article CRUD, publication, featuring and ordering |
| `/admin/cheat-sheets` | CheatSheet CRUD, Markdown/source management and ordering |
| `/admin/skills` | Shared Skill catalog CRUD |
| `/admin/resume` | Resume lifecycle, summary, children, groups, selections and CV assets |
| `/admin/profile` | Profile lifecycle, identity/contact/highlight data and image |
| `/admin/inquiries` | Inquiry CRUD and status changes |
| `/admin/users` | Owner account CRUD, role assignment and password reset |
| `/admin/roles` | Owner role CRUD and permission selection |

Provide loading, empty, validation, error and save-success states; warn before discarding unsaved edits; confirm destructive actions; and display conflicts without overwriting changes. Controls reflect effective permissions; Go API/application policies remain authoritative.

### Admin implementation sequence and acceptance criteria

1. **Identity foundations:** User/Role aggregates, repository interfaces, GORM implementations, SQL migrations, owner bootstrap and audit. Acceptance: unique identities and concurrent last-owner protection; no credentials in DTOs/logs.
2. **JWT authentication:** login, CSRF bootstrap, refresh, logout/all, me and password flows. Acceptance: claim validation, rotation/replay, expiry, revoked access, browser protections and signing-key rotation tested.
3. **Admin CRUD and authorization:** all eleven aggregate contracts, identity assignments/permissions, Resume-owned commands, lifecycle and ordering. Acceptance: permission matrix enforced through direct API calls, stale writes rejected, root boundaries and rollback preserved.
4. **Assets and publishing:** external storage and durable cache/rebuild work. Acceptance: public changes appear after rebuilding; failed external work cannot lose saves or expose drafts.
5. **Admin application and verification:** separate Next.js panel, generated API types, relevant Go integration/race checks, client checks and end-to-end flows. Acceptance: complete authorized management through the UI and reproducible local packaging. Keep existing public frontend unchanged during backend/admin API work; do not deploy automatically.

### Contact/Link ownership and current Resume endpoints

Contact and Link are independent aggregate roots. Contact stores email, phone and ordered Link IDs. Profile and Resume reference Link IDs; Resume also references ordered Contact IDs. Resume no longer owns Link entities, and Profile no longer stores duplicated email/phone values. Existing public Profile contact fields are projected from the first selected Resume Contact. Public `GET /api/v1/profile/links` and `/api/v1/resume/contacts` expose selected references as resolved DTOs.

Implemented admin child CRUD uses `/api/v1/admin/resume/{experiences|education|languages|courses}`, with GET list/detail, POST, PUT, PATCH and DELETE. Each child write uses the Resume version via If-Match. Public `/resume/certificates` remains unchanged. Resume contact/skill/link PATCH accepts `add` and `remove` ID arrays; skill changes also require `groupId`. These operations never change the referenced aggregate. Contact/Link CRUD and Profile link reference APIs are implemented separately. Referenced roots cannot be deleted; per-owner membership rows cascade only with their owner.

The backend now includes admin CRUD, identity management, CSRF-protected JWT/refresh/password flows, audit persistence, validated asset uploads and durable build-trigger delivery. The admin UI remains separate work. Migration details, exact payloads, verification limits and deployment configuration are documented in backend plan section 8.0 and backend README. Build-trigger acknowledgement does not represent completion of an external build; key replacement currently requires re-login.
