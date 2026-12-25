# Portfolio admin implementation plan

## Scope and stack

Build a separate Next.js App Router, React and TypeScript application in `admin/`. Keep its build and packaging independent of the public homepage's static export. The panel calls the existing Go service from `backend/go.mod` over versioned REST JSON. Go 1.24 `net/http` owns authentication, authorization, validation and commands. PostgreSQL and GORM handle durable storage, and Redis serves the public read cache.

The admin application in `src/` consumes the current Go admin routes. Session, content edits, publication commands, Resume child edits, skill selections, portrait uploads and contact saves have been exercised against an isolated PostgreSQL-backed Go API. The public frontend exports first-party articles, their discovery metadata and sitemap entries from a fresh API snapshot during its normal build. Production asset hosting, build webhook setup and Search Console verification remain operational setup. See [README.md](README.md) for running the panel.

References · [Backend Go module](../backend/go.mod) · [Backend plan, Phase 3](../backend/plan.md#8-phase-3-admin-apis-jwt-authentication-and-authorization) · [Portfolio plan](../spec/portfolio-website-plan.md#phase-3---authenticated-administration) · [Current OpenAPI](../backend/api/openapi.yaml)

## Designs

| Screen | Prototype | Next.js routes and workflow |
| --- | --- | --- |
| Sign in | [Login](design/login.html) | `/admin/login` accepts username and password. Add a required-password-change state when the API flags it. |
| Articles | [Articles](design/articles.html) | `/admin/articles`, `/new`, `/{id}` within the article area. Search and filter records, write or preview Markdown, edit discovery metadata, preview the public URL and search snippet, save drafts and publish. Medium-only entries keep an empty body. |
| Projects | [Projects](design/projects.html) | `/admin/projects`, `/new`, `/{id}` within the project area. Edit title, slug, description, repository, selected skills and featured subset. Manage status and display order. |
| Skills | [Skills](design/skills.html) | `/admin/skills`, `/new`, `/{id}` within the skill area. Create or edit name, optional level and icon key in the shared catalog. |
| Profile | [Profile](design/profile.html) | `/admin/profile`. Edit identity, homepage summary, profile image, contact details and homepage skills. Provide first-time setup when the singleton is absent. |
| Resume | [Resume](design/resume.html) | `/admin/resume` with addressable sections for Summary, Experience, Education, Languages, Skills and Courses & certificates. Support initial setup when absent. |

The HTML designs use the website's navy, cream, cyan, blue and magenta palette with existing local site assets. Open the pages directly. Sample data is editable in the browser, and session storage keeps the edits in the tab where available. Login is simulated and file selection previews the image locally. The deployed panel should never include the prototype or its fixtures. Take the approved layouts into React components and use a shared CSS token file within the admin app. Match the site's Manrope and Space Grotesk typography.

## Go API mapping

All paths in this table are relative to `/api/v1/admin`. Start with versioned permission-aware admin DTOs in OpenAPI. Generate TypeScript types from the reviewed contract. Use admin detail reads for edits and include drafts in management lists.

| Workflow | Proposed Go calls | Form and ownership notes |
| --- | --- | --- |
| Session | `GET /auth/csrf`, `POST /auth/login`, `POST /auth/refresh`, `GET /auth/me`, `POST /auth/logout`, `PUT /auth/password` | `login` takes exactly `{username, password}`. Read role permissions and password-change requirement through `me`. |
| Articles | `GET/POST /articles`, `GET/PATCH /articles/{id}`, `POST /articles/{id}/{publish,unpublish,archive}` | Persist Markdown as the canonical body. Support headings, emphasis, links, lists and code in the toolbar. Require date and Markdown body or Medium URL to publish per current domain validation. Carry slug, excerpt, metadata, cover and placement. |
| Projects | `GET/POST /projects`, `GET/PATCH /projects/{id}`, `POST /projects/{id}/{publish,unpublish,archive}`, `GET /skills` | Search the shared Skills catalog from a keyboard-accessible autocomplete. Display selected skills as removable tags and save their UUIDs. Draw featured choices from the attached skills and enforce that subset in Go. Display order and featured order are editable fields. |
| Skills | `GET/POST /skills`, `GET/PATCH /skills/{id}` | Search and page through the catalog for both forms and pickers. Use API values for optional proficiency and the website's supported icon keys. |
| Profile | `GET/POST/PATCH /profile`, `PUT /profile/image`, `PUT /profile/highlight-skills`, `GET /skills`, `POST /assets` | When present, PATCH the fields owned by Profile. Upload a portrait, obtain the returned reference, then set the image and alt text. Reuse the Projects autocomplete for ordered homepage skill IDs. Use the Contact and Resume operations below for email and phone. |
| Resume setup and summary | `GET/POST /resume`, `GET/PUT /resume/summary` | Map paragraphs to the API's ordered list. After setup, the resume summary and homepage summary remain separate domain fields. |
| Resume experience, education and certificates | `GET/POST /resume/{section}`, `GET/PATCH /resume/{section}/{childId}` | Use `experiences`, `education` and `courses` literally. The public `/resume/certificates` read projects Course records. Preserve a nullable end date for ongoing employment or education. |
| Resume languages | `GET/POST /resume/languages`, `GET/PATCH/DELETE /resume/languages/{childId}` | Confirm a language removal and refresh the section using the new Resume version. |
| Resume skill attachments | `GET /skills`, `GET /resume/references`, `PATCH /resume/skills` | Send `groupId` and the Skill IDs to add or remove. Detach changes a Resume selection. The same Skill remains available in the catalog and elsewhere on the site. |

### Search and article discovery contracts

The [backend plan §8](../backend/plan.md#8-phase-3-admin-apis-jwt-authentication-and-authorization) and committed OpenAPI now define these contracts. TypeScript contracts are generated with `npm run generate:api`.

| Contract | Endpoints | Used for |
| --- | --- | --- |
| Skill name search | `GET /api/v1/admin/skills?q=py&limit=8` | Power autocomplete in Projects and Profile and search in the Skills catalog. Use the existing `skills.read` permission and paginated Skill DTO with ID and name. |
| `contentLanguage` | Admin `POST /api/v1/admin/articles`, `GET/PATCH /api/v1/admin/articles/{id}`; public `GET /api/v1/articles/{slug}` | Persist the editor's language selection and expose it for article HTML and structured data. |
| Content modification date | Public `GET /api/v1/articles` and `GET /api/v1/articles/{slug}` | Feed sitemap `lastmod` and structured data `dateModified` when substantive published content changes. Compute it server-side. |

Define `q` as an optional case-insensitive partial match against the normalized skill name. Apply it before pagination. Rank prefix matches first, then sort by normalized name and ID. An omitted or blank `q` uses normal list behavior. The picker sends a bounded limit, ignores stale responses and hides already selected IDs.

The backend plan already includes the SEO title, description, tags, publication date, image reference and published detail API. The canonical URL, search preview, author markup, public article HTML and sitemap are frontend responsibilities.

### Profile contact workflow

Use admin `GET /api/v1/admin/resume/references` to resolve the first selected Contact ID. Read and edit email and phone through `GET/PATCH /api/v1/admin/contacts/{id}`. For first-time setup, create a Contact with `POST /api/v1/admin/contacts` and attach it through `PATCH /api/v1/admin/resume/contacts`. Apply Contact and Resume version checks independently. If attachment fails after creation, retain the returned Contact ID for retry. Give the production form a dedicated contact save action and its own result message. Identity, location, image and homepage skills use the planned Profile operations.

## Public article discovery

The public article index, detail pages and sitemap use one snapshot produced by `frontend/scripts/snapshot-articles.mjs` at the start of the normal build. Set `CONTENT_API_ORIGIN` for API-backed content. With that variable empty, the current static Medium listing is preserved.

1. **Define the publishable record.** Save a stable unique slug, title, excerpt, Markdown body and publication date for first-party pages. Allow optional SEO title, SEO description, topics and cover URL with descriptive alt text. Fall back to the title and excerpt for search metadata. Extend the Go contract with a validated content-language tag, defaulting existing content to English, and a public content-modification date when applicable. Derive the author name and stable profile URL from the portfolio identity. A Medium-only entry links directly to the external article. When syndicating a full copy, choose which URL should be canonical before creating the duplicate.
2. **Generate crawlable public HTML.** Build `/articles/{slug}/` pages for published first-party articles from the Go public API during static export. Share the published slug inventory with the listing and sitemap. Render the complete article in the initial response with one page title, a byline and date, semantic headings, stable section anchors, descriptive links to sources and related pages, and text-based lists, tables and code. Use the article language in metadata and on the article container, and apply matching text direction when appropriate. Keep the slug stable after publication or configure a permanent redirect from the previous URL. Published detail pages return 200. Draft and archived article URLs have no public page and return a genuine 404. Use real links from the article index and relevant portfolio pages. [SEO for web developers](https://developers.google.com/search/docs/fundamentals/get-started-developers)
3. **Emit metadata from the same record.** Set an absolute self-canonical URL, unique HTML title and description, and Open Graph and Twitter metadata. Generate `BlogPosting` JSON-LD with the visible headline, description, author and profile URL, publication date, meaningful modification date when available, language, canonical page URL and a crawlable cover image when present. Ensure the structured data describes the page readers see. Include only canonical, public first-party article URLs in the sitemap, with accurate `lastmod` values based on substantive changes. [Article structured data](https://developers.google.com/search/docs/appearance/structured-data/article) · [Google sitemap guidance](https://developers.google.com/search/docs/crawling-indexing/sitemaps/build-sitemap)
4. **Support agent retrieval with the public page.** Make the summary, full body, author, dates, source links and section anchors readable in fetched HTML without executing JavaScript or signing in. Keep public article pages crawlable under the site's crawler policy and allow normal snippets for those pages. Keep the admin and draft content behind authentication. Google Search AI features use the same crawlable and indexable pages. [Google guidance for AI features](https://developers.google.com/search/docs/fundamentals/ai-optimization-guide)
5. **Verify after publish and rebuild.** Fetch the deployed URL without JavaScript and check status, visible content, canonical URL, metadata, structured data and sitemap membership. Check Googlebot and page-level indexing directives. Submit the production sitemap in Search Console, validate a representative page with the Rich Results Test and use URL Inspection to confirm Google can access the article. Track indexing separately from the admin's saved and published status. [Google technical SEO and verification](https://developers.google.com/search/docs/fundamentals/get-started)

## Implementation order

1. **Finalize the backend contract.** Implement admin authentication and role checks in Go, then wire the in-scope admin queries and commands. Add write schemas, stable field errors, pagination and the private strong ETag to OpenAPI. Include asset upload responses and the resolved contact workflow. Confirm how the backend returns the new Resume root ETag after child mutations. Reuse existing public cache invalidation and website rebuild jobs for changes that affect published content.
2. **Build the shell and API client.** Scaffold the separate app and shared navigation, buttons, form fields, status labels and confirmation dialog. Keep forms and DTO mapping close to each screen. Use one typed fetch client to handle headers, session bootstrap, refresh, request cancellation and normalized errors. Implement the login and password-change flow before enabling management pages.
3. **Implement Skills, Projects and Articles.** Start with Skills so the other forms can use the live catalog. Add list search, supported filters, pagination, create/edit and role-aware actions. Keep explicit saves and publish confirmation where appropriate. For a new record, create the draft then call publish using its returned version. If publish fails, show the saved draft and its validation or permission error. Use a maintained Markdown renderer configured to escape or omit raw HTML and restrict unsafe URL schemes. Verify preview behavior against the published article renderer. Ship the public detail and discovery work with first-party publishing.
4. **Implement Profile and Resume.** Load singleton edit or setup states from their respective admin APIs. Implement portrait selection, preview, upload and attaching the asset reference, with a retry after upload if setting the reference fails. Give each Resume section its own validation and mutation state. Refresh the shared Resume ETag after each write. Use existing IDs and explicit add/remove actions for skill attachments. Scope the first UI to the six designed screens.
5. **Verify with the real Go API.** Run lint, type checking and a production build. Exercise local end-to-end flows with seeded content and authorized and read-only users. Package the admin app with an HTTPS deployment route and document the development proxy and configuration.

## Session, errors and publishing state

- Use the existing planned browser contract. Bootstrap CSRF and include credentials for login, refresh and logout. Send access JWTs as Bearer tokens from memory and keep the refresh cookie HttpOnly. Serialize refresh, including cooperating tabs, and retry a rejected request at most once when the first response definitively rejected authorization. Route a failed refresh to login. Use `/auth/me` to shape navigation and actions, with permission checks enforced in Go.
- Prefer serving the admin app and proxying `/api/v1/admin` on the same origin. Keep the Go route prefix and refresh cookie path intact through the proxy. Use admin `Cache-Control: no-store` and avoid caching authenticated data in Next.js. If hosting on distinct same-site origins, configure explicit credentialed CORS and expose the required response headers, including ETag and Location.
- Send the strong admin ETag in `If-Match` on existing-root updates and lifecycle changes. Use the Resume ETag for owned child updates, creation, deletion and skill selection writes. For a stale version, retain form input, offer to load the latest state and let the editor decide what to reapply. Refresh the record when a precondition is missing. Suppress duplicate submissions while a request is pending.
- Provide accessible loading, empty, stale revision, forbidden, validation, throttled and service-unavailable states. Preserve unsaved input when a request fails and warn on navigation that would discard changes. Keep error announcements and focus management usable with the keyboard.
- Report when Go has saved or published content. Public visibility follows the static website rebuild. Show rebuild status only if a verified source for it is exposed.

## Acceptance checks

- Sign in with an authorized username/password. Verify invalid credentials, expiry and refresh, sign-out and forced password change. A viewer can read records and is denied write requests.
- Create an article draft, edit Markdown, preview it, publish it with a date, and reopen a Medium-only article without adding a body. The preview safely handles raw HTML and invalid links.
- Confirm each published first-party article exports full HTML, a matching canonical URL and BlogPosting record, and a sitemap entry. Confirm drafts and Medium-only entries have no generated detail pages.
- Add and edit a project with an attached skill and featured subset. Add and edit a catalog skill and confirm the new label appears in reference pickers.
- Edit the profile summary, preview and save a portrait, and verify contact edits reach the public Profile projection with the approved contact model.
- Edit the resume summary. Add and edit experience, education, language and course/certificate entries. Remove a language and attach/detach a catalog skill. Verify unrelated Resume sections survive each save and a second editor gets the expected stale-version response.
- Verify navigation, keyboard completion, error announcements and dialog focus on desktop and narrow layouts. Confirm published edits appear on the public site following a successful rebuild.

## Verification completed

- Admin lint, TypeScript and production compilation.
- Real Go/PostgreSQL checks for login, refresh/logout, forced password change, Viewer permissions, content CRUD/publication, stale versions, Resume children, references and raw portrait upload.
- Browser checks for sign-in, project edit/save, both autocomplete pickers, Profile skill save and preserving a year-only education date.
- A PostgreSQL regression test covers project skill membership on paginated results and literal article/project search.
- Public static export from the real API, including full article HTML, canonical metadata, structured data and sitemap membership.

Redis and external webhook/asset hosting were unavailable in the isolated verification environment. Their production integration requires the configured services.
