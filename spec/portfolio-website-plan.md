# Portfolio Website Specification

## Target architecture

- `backend/`: Go HTTP API containing all business logic, validation, authentication, public website endpoints, and protected admin endpoints.
- PostgreSQL: persistent storage for website content, resume data, inquiries, notification jobs, and admin sessions.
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

All admin endpoints use `/api/v1/admin`. Except login, every endpoint requires a valid owner session. Login still requires origin/CSRF protection and rate limiting. Admin reads include drafts and management metadata; public website endpoints never expose these fields. Use stable IDs for admin operations and slugs for public detail routes.

In the table, `{resource}` stands for each explicitly listed resource and expands into a separate endpoint in OpenAPI.

| Methods | Endpoint | Purpose |
| --- | --- | --- |
| POST | `/api/v1/admin/auth/login` | Authenticate the owner and establish a secure session. |
| POST | `/api/v1/admin/auth/logout` | Revoke the current session. |
| GET | `/api/v1/admin/auth/me` | Return the authenticated owner's minimal profile. |
| GET, POST | `/api/v1/admin/{resource}` | List/create projects, articles or cheat sheets. |
| GET, PATCH, DELETE | `/api/v1/admin/{resource}/{id}` | Read, update, or delete a project, article or cheat sheet. |
| POST | `/api/v1/admin/{resource}/{id}/publish` | Publish a project, article or cheat sheet. |
| POST | `/api/v1/admin/{resource}/{id}/unpublish` | Remove a project, article or cheat sheet from public responses. |
| PUT | `/api/v1/admin/{resource}/order` | Atomically reorder projects, articles or cheat sheets using expected versions. |
| GET, PUT | `/api/v1/admin/resume/summary` | Read or replace the professional summary. |
| GET, POST | `/api/v1/admin/resume/{resource}` | List/create experiences, skills, languages, or certificates. |
| GET, PATCH, DELETE | `/api/v1/admin/resume/{resource}/{id}` | Read/update/delete an experience, skill group, language, or certificate. |
| PUT | `/api/v1/admin/resume/{resource}/order` | Atomically reorder experiences, skill groups, languages, or certificates. |
| GET, PUT | `/api/v1/admin/resume/projects` | Read/replace the ordered selection of shared project IDs shown on the resume. |
| GET, PUT, DELETE | `/api/v1/admin/profile/image` | Read, set, or remove the profile image reference and alternative text. |
| POST | `/api/v1/admin/assets` | Upload a validated profile image, certificate, or preview asset. |
| GET | `/api/v1/admin/inquiries` | Paginate and filter stored inquiries. |
| GET, PATCH | `/api/v1/admin/inquiries/{id}` | Read an inquiry or update its management status. |

Project and article updates include `featured`, `displayOrder` and `featuredOrder`. Cheat sheets have their own `displayOrder` and Markdown editing workflow. Each resume skill resource represents a group with its ordered skill items, updated atomically. Reserve literal `order` paths so they cannot be interpreted as IDs. Resume project selection validates unique IDs and does not create duplicate projects. Public responses still exclude unpublished selected projects.

Use session cookies with HttpOnly, Secure in production, and an appropriate SameSite policy; enforce CSRF/origin checks on mutations and server-side authorization on every protected endpoint. Bootstrap a single owner securely without public registration. Include session expiry/revocation and concurrent-edit checks using record versions. Stale writes return 409, unauthenticated requests return 401, and forbidden requests return 403.

Store uploaded files outside the application container filesystem and keep their metadata/references in PostgreSQL. Validate actual file types and sizes, generate storage keys server-side, and prevent deletion of referenced assets. Initially support only image and PDF types required by the website.

### Admin panel - Next.js, React, TypeScript

Build the panel in `admin/`, independently of the public website's static export configuration. Use the existing portfolio design language with accessible forms and responsive navigation.

| Admin route | Function |
| --- | --- |
| `/admin/login` | Owner sign-in. |
| `/admin` | Dashboard with content and inquiry overview. |
| `/admin/projects` | Project CRUD, draft/publish actions, featuring, display and featured ordering. |
| `/admin/articles` | Article metadata CRUD, draft/publish actions, featuring, display and featured ordering. |
| `/admin/cheat-sheets` | Cheat-sheet Markdown and source management, display ordering, draft/publish actions. |
| `/admin/resume` | Edit summary, experiences, skill groups/items, languages, resume project selection, and certificates. |
| `/admin/profile` | Upload/select the profile image and edit its alternative text. |
| `/admin/inquiries` | Review/filter inquiries and change their status. |

Provide loading, empty, validation, error, and save-success states; warn before discarding unsaved edits; confirm destructive actions; and display version conflicts without silently overwriting changes. Client route guards improve navigation only; the Go API remains the authorization boundary.

### Admin implementation sequence and acceptance criteria

1. **Authentication and API contracts:** implement owner bootstrap, sessions, authorization, CSRF protection, and explicit admin schemas. Acceptance: unauthenticated mutations are rejected and logout revokes access.
2. **Content management APIs:** implement CRUD, publishing, featuring, resume ordering/selection, profile assets, and inquiry status changes. Acceptance: draft data stays private, stale writes fail, and reorder/selection updates are atomic.
3. **Admin application:** build the Next.js, React, and TypeScript panel using generated API types. Acceptance: the owner can manage each listed section through the UI, including uploads and recoverable error states.
4. **Publishing integration:** successful public content changes enqueue a deduplicated frontend rebuild, including unpublishing, deletion, resume edits, and profile image changes. Show rebuild status/failures separately from database save success; allow retry. Acceptance: published changes appear after a successful build, and private drafts do not trigger publication.
5. **Verification and delivery:** run Go checks/integration tests, admin lint/type checks and production build, and end-to-end checks for login, edit, publish, public visibility, inquiry management, and logout. Package the API, database, and admin panel for reproducible local operation. Do not deploy automatically.
