# Nikoo Asadnejad Portfolio

Personal portfolio website for Nikoo Asadnejad, a Senior Software Engineer specializing in C#, .NET, distributed systems, software architecture, and cloud-native engineering.

The current release is a fully static, responsive Next.js website containing professional experience, education, certifications, technical skills, selected GitHub projects, contact information, and a downloadable CV.


## Technology stack

- Next.js App Router
- React
- TypeScript
- Tailwind CSS
- React Icons
- Static export
- Nginx and Docker for optional container hosting


## Run the complete local stack

From this directory, run:

```sh
docker compose up --build -d
```

Open the website at `http://localhost:3000` and the admin panel at `http://localhost:3001/admin/login`. The API is available at `http://localhost:8080`. PostgreSQL data, uploaded assets, signing keys and the initial owner credentials use Compose-managed volumes. Redis provides the API cache. Startup initializes the schema, seeds empty portfolio content tables through the versioned migration and provisions an owner only when the user store is empty.

The initial username is `nikoo`. Retrieve the generated initial password with:

```sh
docker compose exec api cat /run/auth/admin-password
```

The file contains the original bootstrap password. Subsequent password changes use the admin panel. Optionally copy `.env.example` to `.env` before the first start to choose credentials or ports. When changing a website or admin port, update its matching URL as well so links and sign-in origins agree. Use URL-safe characters in `POSTGRES_PASSWORD` because it is interpolated into the database URL.

This setup uses HTTP and loopback ports for local testing. The admin image forwards its API calls to the Go service, and the website serves uploaded files from `/uploads/` using the shared assets volume.

Check startup and stop the stack with:

```sh
docker compose ps -a
docker compose logs initialize website-build api admin
docker compose down
```

To export newly published articles into the running website:

```sh
docker compose run --rm website-build
```

The website serves the resulting export from its shared volume. Article content comes from Go during that build. Other public sections use their existing static sources. Normal shutdown preserves the data volumes. The backend-only configuration remains available in `backend/compose.yaml`.
