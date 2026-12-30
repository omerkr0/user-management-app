# Directory · User Management

A full-stack, local user directory with a Next.js / React / TypeScript dashboard and a Go REST API backed by SQLite. This iteration upgrades the original CRUD exercise into a demonstrable portfolio project.

## What it does

- Search by full name, username or email, including case-insensitive Turkish characters; filter with interactive status cards and role distribution, sort and paginate on the server, and change the page size.
- Switch between English and Türkçe with a persistent language preference. All UI, dialogs, validation feedback and statuses are translated; stored role/status values remain canonical and user-entered text is preserved. Mobile records use complete cards with direct edit/delete controls.
- Read real database totals and role distribution from the dashboard.
- Create, edit and delete records through labeled forms and a confirmation dialog; server-side field validation, duplicate protection and useful missing-record and failed-request states.
- SQLite migrations preserve existing records and enforce case-insensitive uniqueness; parameterized search treats wildcard characters literally.
- Test HTTP routes against isolated temporary SQLite databases and smoke-test the complete UI using a browser.

## Run locally

Requirements: Go 1.21.5+ (CGO enabled, C compiler available for libSQL), Node.js 20.9+ and npm.

Terminal 1:
```sh
cd backend
SEED_DEMO=1 go run .
```

Terminal 2:
```sh
cd frontend
npm ci
npm run dev
```

Open **http://127.0.0.1:3000**. Optional seed creates twelve fictional records with `example.test` addresses only on an empty database. No email is sent. To start empty simply omit `SEED_DEMO`.

The API defaults to **127.0.0.1:8000** and a new local `backend/directory.db` (ignored by Git). The Next.js proxy serves the API from the same origin. Set `PORT` for the Go port and `DIRECTORY_API_URL=http://127.0.0.1:<port>` when starting/building Next if necessary. Bindings are loopback-only.

The old tracked `backend/users.db` is left intact and is **not opened by default**. If you intentionally want to migrate a legacy database, first make a backup and use `DIRECTORY_DB=/path/to/backup-copy.db go run .`. Migration adds role/status/timestamp columns transactionally; if old usernames or emails have duplicates, migration rolls back instead of dropping records. Newly assigned timestamps are populated for new or edited users; the original creation date of legacy records is unknown.

## API

| Method | Route | Description |
| --- | --- | --- |
| GET | /api/health | Local service readiness response |
| GET | /api/users?q=&role=&status=&sort=newest&page=1&pageSize=10 | Filtered, paginated records and count |
| GET | /api/users/:id | One record |
| POST | /api/users | Add record, 201 and Location |
| PUT | /api/users/:id | Update record |
| DELETE | /api/users/:id | Remove record, 204 |
| GET | /api/stats | Unfiltered status and role totals |

POST/PUT accept JSON fields `username`, `fullname`, `email`, `birthdate` (optional YYYY-MM-DD or empty string), `role` (Admin/Member/Viewer), `status` (Active/Invited/Inactive). JSON error responses include the original message, an additive machine-readable code and optional field errors keyed by input name. The client translates known codes and safely handles unknown errors without displaying raw upstream text. Old exercise endpoints were replaced; front end and backend upgrade together.

## Verification

```sh
cd backend
go test ./...
go vet ./...
```
```sh
cd frontend
npm run lint
npm run typecheck
npm run build
```

Browser test (optional Python Playwright + Chromium installed): run the app against a **fresh dedicated test database** seeded with twelve demo rows, then from root:
```sh
python qa/smoke.py
```
Optionally set `DIRECTORY_FRONTEND` to a different local URL, `CHROMIUM_PATH` for a system browser, and `DIRECTORY_SCREENSHOTS` to save desktop/mobile screenshots in both languages.

## Hosted full-stack portfolio demo

The normal run instructions above still use the real local Next.js + Go + SQLite app on loopback. The separate hosted build also uses the actual Go REST API and persistent SQLite. It serves the compiled Next.js/React frontend and the backend from **one same-origin service**; no browser-only data store, fake login, or shared unauthenticated directory is used.

### What visitors can do

- Open a temporary anonymous workspace containing twelve fictional example records. A cryptographically random 256-bit opaque session cookie is HttpOnly, Secure, SameSite=Strict, host-only, and expires after 24 hours; only its SHA-256 hash is persisted. The same browser sees its server records after reload or service restart.
- Create/edit/delete/search/filter fictional records with the bilingual interface and reset only their own workspace. Every read/write/count is scoped by workspace ID in SQL, and other workspaces' row IDs return 404. No actual user-account registration, invitations, or login/authorization hierarchy is implied.
- Use only fictional names and @example.test email addresses. The live demo rejects other email domains and birth dates. Do not enter real personal information. This remains a portfolio demo, not production identity/access management.

### Deployment package (one Docker service)

The root Dockerfile builds the Next.js frontend with `npm run build:hosted` and builds the Go binary, then includes only the generated static frontend and binary in the runtime image, not the repository database or dependencies. Go serves the built frontend and real /api endpoints. The old browser-only GitHub Pages workflow was removed; **do not deploy this project through Pages as if it had a backend**.

#### Render Free + Turso (remote libSQL)
Use a dedicated empty **libSQL** database in Turso, not the newer Turso Database engine or any other project's database. Create a database-scoped token with read/write access; put it only in Render's encrypted environment configuration. The official `go-libsql` driver is pinned in `backend/go.mod`.

Create a Render Docker web service, Free instance, one instance, root Dockerfile, branch `portfolio-upgrade-2026` for review, health path `/health`. No persistent disk is required in explicit remote mode. Disable automatic deploys while checking the review commit. Set these environment variables:

| Variable | Value |
| --- | --- |
| PUBLIC_STORAGE | `turso` |
| TURSO_DATABASE_URL | `libsql://<dedicated-database>.turso.io` (no path/query) |
| TURSO_AUTH_TOKEN | secret database-scoped token |
| PUBLIC_ORIGIN | `https://<service>.onrender.com` (no trailing slash) |
| PORT | Render-provided |
| DIRECTORY_MODE, PUBLIC_BIND_HOST, PUBLIC_STATIC_DIR | Docker defaults; `public`, `0.0.0.0`, `/app/public` |

Startup refuses missing or malformed remote configuration, failed DB initialization, and existing unrelated schemas. It never falls back to local disk. SQL migrations initialize a dedicated marker atomically; the remote path does not use SQLite file-level PRAGMAs or a custom SQLite UDF. Expired child rows and workspaces are deleted together in transactions, with record caps and bounded tenant-only Unicode search. Direct SQLite mode uses pure-Go modernc SQLite to avoid conflicting bundled C symbols with native go-libsql, and retains its file marker and disk-specific controls. Remote physical reclamation and provider backups/retention are provider-controlled; the 24h expiry is application access expiry, not a guarantee of provider backup deletion. Free-tier sleeping, quotas and provider outages are possible. Do not enable paid upgrades; keep the database dedicated and fictional-only. A failed network transaction is surfaced as an error, not silently retried as success; the native driver may not promptly cancel in-flight operations, so public API concurrency is also capped.

Verify startup and HTTPS health, then create/edit/delete fictional records using two independent browsers, verify isolation, and confirm data survives service restart. Never publish the token or use an unrelated database. The offline Go tests exercise the native libSQL driver locally, not the actual hosted Turso endpoints. See [Turso Go](https://docs.turso.tech/sdk/go/quickstart), [official Go driver](https://github.com/tursodatabase/go-libsql) and [Render Docker deploys](https://render.com/docs/docker).

#### Railway persistent SQLite (alternative)
Configure a separate Railway service from the reviewed source, root Dockerfile, one replica only, and a dedicated persistent volume mounted at **/data**. The checked-in `railway.toml` uses Dockerfile and `/health`. Required runtime variables:

| Setting | Value |
| --- | --- |
| PORT | platform-assigned service port (required; Railway provides it) |
| PUBLIC_ORIGIN | actual HTTPS public service origin, e.g. `https://your-generated.railway.app`; no trailing slash |
| DIRECTORY_MODE | `public` (Docker default) |
| PUBLIC_BIND_HOST | `0.0.0.0` (Docker default; loopback for standalone tests) |
| PUBLIC_DATA_DIR | `/data` (Docker default; actual mounted volume required) |
| PUBLIC_STATIC_DIR | `/app/public` (Docker default) |

Railway mounts volumes as root. The Docker entrypoint checks the actual /data mount, checks Railway's mount path when supplied, changes **only** the mounted directory owner to uid 10001, then drops privileges and starts the Go process with no extra capabilities. If the runtime overrides the image user, configure `RAILWAY_RUN_UID=0` to allow the short startup gate; the long-running Go service still runs as uid 10001. No recursive chown is performed. A missing volume, invalid HTTPS origin or wrong frontend build fails startup. The reverse proxy must terminate HTTPS and preserve the configured Host; forwarded origin/host headers are not trusted.

In SQLite mode the only dedicated database file is /data/public-demo.db. Public DB initialization checks the SQLite application marker **before opening any existing non-demo database for writes**. The tracked legacy users.db and local development directory.db are not copied into the container. Keep the service/database on one instance; do not configure replicas or reuse another application's volume.

### Limits and security model

- Absolute 24-hour session lifetime, maximum 80 active workspaces, 100 records per workspace, and database page-count cap. Expired workspaces are inaccessible immediately and deleted with cascade on subsequent API activity (cleanup is opportunistic, not a background task); idle periods can retain expired fictional rows until the next API request. No periodic requests are made by the service.
- Global API cap 1200/min, workspace cap 120/min, new session creation capped at 12/min and 60/hour, strict request body and time limits. Fixed-window rate counters are in memory (restart clears them); SQLite's workspace/row caps persist. This is a bounded single-instance demo, not a production DDoS defense or per-account login.
- Only same-origin API requests are allowed; unsafe methods require the exact HTTPS Origin, foreign hosts and cross-site fetches are rejected, no wildcard CORS. CSP restricts network and executable content to the same origin and blocks embedding. No raw session cookies or record contents are written to logs.
- GET /health has no cookie, tenant allocation, DB writes or cleanup and is safe for platform rollout checks. Public-only POST /api/session bootstraps an anonymous workspace, POST /api/reset resets the current workspace after UI confirmation.

### Local verification of both paths

First run the normal Go API + Next production build with a fresh seeded test DB, as documented above, and `python qa/smoke.py`. Then build the hosted export:

```sh
cd frontend
npm ci
npm run lint
npm run typecheck
npm run build:hosted
cd ../backend
go test ./...
go vet ./...
go build -o /tmp/directory-public-v4 .
cd ..
DIRECTORY_HOSTED_BINARY=/tmp/directory-public-v4 python qa/hosted_smoke.py
```

The hosted smoke test uses a temporary SQLite directory, local self-signed TLS reverse proxy and two independent browser contexts. It exercises the actual built frontend and Go binary, secure cookie flags, tenant isolation and cross-tenant ID denial, real CRUD and persistence after restarting Go, EN/TR mobile flow and workspace reset. No hosting account or real records are needed. Container image compilation/rollout still requires the actual hosting builder; never claim the site is live before verifying the resulting HTTPS URL.

Official deployment references: [Railway Dockerfiles](https://docs.railway.com/builds/dockerfiles), [volume mounting and permissions](https://docs.railway.com/volumes), and [health checks](https://docs.railway.com/deployments/healthchecks).

## Scope and limitations

The local full-stack app and the hosted anonymous demo are **not production identity or access management systems**. Roles/status are directory labels, not authorization decisions. Do not expose the ordinary localhost API publicly, use real customer data, add SMTP invitation delivery, or use an unrelated application's DB. The hosted mode is a bounded, anonymous, fictional portfolio demonstration that performs real server-side CRUD.
