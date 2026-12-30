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

## Scope and limitations

This is a local demonstration, **not a production identity or access management system**. Role/status are directory labels — there are no login credentials, authentication, authorization or invitation delivery. Do not expose either port or deploy publicly without implementing proper authentication, authorization, CSRF policy and a production data strategy. Only use fictional demo records.
