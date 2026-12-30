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

Requirements: Go 1.21.5+ (CGO enabled, C compiler available for SQLite), Node.js 20.9+ and npm.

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

## Safe public portfolio demo (static build)

The regular run instructions above remain the real Next.js + Go + SQLite application, intended for loopback only. **Do not deploy that backend or the ordinary application build.** Instead, the explicit public-demo build uses the same bilingual interface, search/filtering, validation, pagination, and mobile cards with twelve fictional seeded records. It has **no backend, shared database, authentication, or external data requests**. Browser-only changes persist in localStorage for this site, and the reset action replaces only that demo's records after confirmation while preserving the language preference. Use fictional names/dates and @example.test email addresses only; the public demo rejects real email domains and limits the directory to 200 records. Browser storage is not secure or cross-device synchronized, and concurrent browser tabs are not a production transaction system.

Build for this repository's GitHub Pages subpath:

```sh
cd frontend
npm ci
npm run build:demo
```

This creates **frontend/out/**, including .nojekyll for GitHub Pages. Publish only the contents of this static folder (no source checkout, DB, backend, .env or node_modules). The default base path is /user-management-app and all assets are served from that subpath. For a different static host, set NEXT_PUBLIC_DIRECTORY_BASE_PATH explicitly (empty for a root-domain host) before running the demo build.

To verify both modes, run the existing local smoke test against the normal Go API + Next production build. Then build the public export and serve it under its base path using a local static HTTP server; run `qa/demo_smoke.py` with DIRECTORY_DEMO_URL set to that address. The static smoke test verifies all requested resources remain under the demo subpath, no API/fetch/write/external request is made, independent browsers have independent records, changes reload locally, and reset and EN/TR mobile CRUD work.

GitHub Pages is a candidate static host; enabling Pages and publishing the exported artifact are separate hosting actions. The included **Publish static public demo** workflow is manually triggered only on the original public repository's main branch, with official actions pinned by commit SHA, read-only build permissions and separate Pages deployment permission. It never enables Pages automatically or deploys the backend.

Once the owner has enabled **Settings → Pages → Build and deployment → Source: GitHub Actions** and the reviewed changes are merged, manually run the **Publish static public demo** workflow on main. The workflow uses the existing Pages base path, builds only the demo, and uploads only frontend/out; no additional token, paid hosting plan or compiled-artifact commit is required. The standard GitHub-hosted runner is free for public repositories, subject to GitHub's usage limits. Check the workflow result and test the actual Pages URL before describing it as live.

Official setup references: [GitHub Pages workflow configuration](https://docs.github.com/en/pages/getting-started-with-github-pages/using-custom-workflows-with-github-pages) and [GitHub Actions billing and usage](https://docs.github.com/en/actions/concepts/billing-and-usage).

## Scope and limitations

The local full-stack app and the static browser demo are **not production identity or access management systems**. Role/status are directory labels — there are no login credentials, authentication, authorization or invitation delivery. Never expose the localhost Go API or regular Next.js backend build publicly without proper authentication, authorization, CSRF policy and a production data strategy. Only the separate static build is intended for public portfolio viewing, using fictional demo records.
