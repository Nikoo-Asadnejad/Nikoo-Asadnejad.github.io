# Portfolio administration

Separate Next.js application using the existing Go admin API and the layouts in `design/`.

## Run locally

Use Node.js 22 or newer and install with `npm ci`. Copy `.env.example` to `.env.local` and set `API_ORIGIN` to the Go service, which defaults to `http://localhost:8080`. Start the service with its PostgreSQL and Redis dependencies using the backend instructions. Set the Go `ALLOWED_ORIGINS` to include `http://localhost:3001` for the CSRF origin check, and provision an owner using the backend bootstrap command.

Run `npm run dev`, then open `http://localhost:3001/admin/login`. The app proxies `/api/v1/admin` to Go and preserves the refresh cookie path. Production requires HTTPS and the actual admin origin in the Go allowlist. Configure `API_ORIGIN` at build time for the Next.js rewrite.

Run `npm run typecheck` and `npm run build` to validate. Run `npm start` to serve the production build on port 3001.

## Workflows

Articles, projects and skills support listing, search, pagination, creation and editing. Article and project publication actions become available after saving. The article editor supports Markdown with a safe preview and discovery metadata. Profile edits include skill autocomplete and portrait uploads. Save uploaded image references with the Profile form. Contact details have their own save action and use the first Contact attached to Resume.

Resume sections manage summary, experience, education, languages, courses and skill group attachments. Existing root writes send their version in `If-Match`, and Resume child writes use the owning Resume version. A conflict keeps form input available and offers a reload. Permission checks shape available actions, and Go authorizes each operation.

The public article export and sitemap integration are implemented in the public frontend. Set its `CONTENT_API_ORIGIN` during the normal build. Other public sections continue to use their existing static content sources. An admin save confirms persistence to Go. The deployment pipeline and asset host require operational configuration.

## API contract and checks

Run `npm run generate:api` after reviewing changes to `../backend/api/openapi.yaml`. Generated types are used for session, skill, Resume references, upload receipts and publishing jobs. Run `npm run lint`, `npm run typecheck` and `npm run build` before packaging.

Set `NEXT_PUBLIC_SITE_URL` to the public portfolio origin so site-relative image references and article URL previews resolve correctly. The API's `ASSET_PUBLIC_BASE_URL` must be served by your asset host. The portrait chooser provides a local preview and an explicit upload/retry action before the Profile is saved.

Publication status reads the Go publishing job API. `Triggered` confirms that the build webhook accepted a request. Verify completed deployment with the build provider.
