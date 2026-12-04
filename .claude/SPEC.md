# Current Scope

What the system is today: the data it keeps, the API, and how it is run
and tested. It describes reality, not history; history lives in git and
`.claude/DECISIONS.md`. Product target: `docs/design/prototype/`.

## Parts

| Part | Where | What |
|---|---|---|
| Backend | `backend-go/` | Go, `net/http`, `pgx` pool, plain SQL. One binary, `main.go`. |
| Schema | `db/changelog/` | Liquibase XML changesets, master file `db.changelog-master.xml`. |
| Migrations | `backend-go/migrate.Dockerfile` | Liquibase image with the changelog baked in; runs `update`. |
| Frontend | `frontend/` | React 19, Vite, TypeScript, Ant Design, React Router. |

Backend packages under `backend-go/internal/`:

- `web` — router, role rules, JWT, JSON decoding, validation, error answers.
- `api` — the handlers (`Server.Routes()` in `server.go`).
- `importer` — CSV decoding and parsing, table/day-grid/workout-grid
  readers, OpenRouter mapper (`llm/` holds the prompts and JSON schemas).
- `workout` — the workout `details` shape and its validation.
- `demo` — generator for the demo account's data.
- `garmin` — HTTP client for Garmin's personal API.
- `errorreport` — opens GitHub issues for unexpected errors.
- `javafmt` — decimal, instant and duration formatting that keeps the
  JSON identical to what the Spring backend produced.

## Domain model

All tables have a `BIGINT` auto-increment `id` primary key. Every
`user_id`/`owner_id`/`viewer_id`/`activity_id` is a foreign key. Dates
(`entry_date`) are calendar days with no time zone. Timestamps are
`timestamptz`.

### `users`

| Column | Type | Notes |
|---|---|---|
| `first_name`, `last_name` | varchar(255), not null | Viewers and demo get `last_name = ''`. |
| `email` | varchar(255), not null, unique | Stored lower case. Login matches case-insensitively. |
| `password` | varchar(255), not null | BCrypt hash. |
| `enabled` | boolean, not null | A disabled user cannot log in. |
| `role` | varchar(16), not null, default `USER` | `USER`, `DEMO` or `VIEWER`. |
| `steps_goal` | integer, not null, default 8000 | Daily step goal, 1–100000. |
| `created_at`, `updated_at` | timestamptz, not null, default `now()` | |
| `deleted_at` | timestamptz | Nothing reads or writes it. |

Roles:

- **USER** — owns a log. Created by hand; there is no signup endpoint.
- **VIEWER** — created when an owner shares with an address that has no
  account. Can only read logs shared with it.
- **DEMO** — the single demo account `demo@demo.invalid`. Anyone can get
  a token for it. Its data is regenerated (see Background jobs).

### `activities`

One finished session: "on Tuesday at 18:00 I did 45 minutes of weights".

| Column | Type | Notes |
|---|---|---|
| `user_id` | bigint, not null | Owner. Indexed. |
| `activity_type` | varchar(255), not null | `RUNNING`, `WEIGHTS`, `WALKING`, `AEROBIC`, `CYCLING`, `SWIMMING`, `ROWING`, `TREADMILL`. |
| `started_at` | timestamptz, not null | Not in the future. Stored to the microsecond. |
| `duration` | numeric | Nullable. Stored in **nanoseconds**; the API speaks ISO-8601 (`PT45M`). |
| `details` | jsonb | Nullable. Workout content, shape below. |
| `notes` | varchar(255) | Nullable. |
| `import_fingerprint` | varchar(64) | Set only for workouts saved by CSV import. Index on (`user_id`, `import_fingerprint`). |
| `created_at`, `updated_at` | timestamptz, not null | |

`details` shape (`internal/workout`):

```
{ version: "1", exerciseList: [ { name, targetReps, repsInReserve,
  targetSets, comment, videoUrl, workoutSetList: [ { weight, reps } ] } ] }
```

Rules: `version` not blank; at most 12 exercises; `name` not blank;
`targetSets` 1–12 when given; at most 12 sets per exercise; `weight` and
`reps` not negative. `targetReps` and `repsInReserve` are strings because
the sheet holds ranges like `8-10` and `1-2`.

### `media`

A photo attached to an activity. Files live on disk under
`STORAGE_ROOT_PATH` (default `./storage`), named by a random UUID.

| Column | Type | Notes |
|---|---|---|
| `activity_id` | bigint, not null | Indexed. |
| `storage_key` | text, not null, unique | The file name. |
| `content_type` | text, not null | Always `image/jpeg` today. |

Deleting an activity deletes its media rows and files.

### `shares`

A whole-log grant: the owner lets the viewer read every activity and
photo the owner has. Nothing else (weight, steps, body fat, diet) is
shared.

| Column | Type | Notes |
|---|---|---|
| `owner_id`, `viewer_id` | bigint, not null | Check `owner_id <> viewer_id`. Index on `viewer_id`. |
| `created_at` | timestamptz, not null | |
| `deleted_at` | timestamptz | Revoked when set. |

Partial unique index: one active share per (`owner_id`, `viewer_id`)
where `deleted_at is null`.

### Daily entries

Each table holds at most one row per user per day: unique on
(`user_id`, `entry_date`). Writes are upserts.

| Table | Value column | Range | `source` |
|---|---|---|---|
| `weight_entries` | `weight_kg` numeric(4,1) | 20.0–400.0, one decimal | `MANUAL`, `APPLE_HEALTH` |
| `body_fat_entries` | `body_fat_percent` numeric(3,1) | 3.0–60.0, one decimal | `MANUAL`, `APPLE_HEALTH` |
| `step_entries` | `steps` integer | 0–100000 by hand or import | `MANUAL`, `GARMIN` |
| `diet_entries` | `status` varchar(16), `comment` varchar(500) | status `ON_PLAN`, `MORE`, `LESS`, `OUTSIDE` | — |

`source` is varchar(16), not null, default `MANUAL`. Every table also has
`created_at` and `updated_at`.

Source rules:

- A manual write or import sets the value and sets `source = MANUAL`,
  replacing whatever came from a sync.
- Garmin sync writes only where there is no row or the row is already
  `GARMIN`. A manual step count is never overwritten.
- Apple Health sync writes only where there is no row or the row is
  already `APPLE_HEALTH`. A manual value is never overwritten.

Date rule: a date later than **tomorrow in UTC** is rejected (400,
"Entry date cannot be in the future"). Tomorrow is allowed because a
user east of UTC is already on the next day for part of every day.

A diet comment is trimmed; an empty comment is stored as null.

### `garmin_connections`

One per user (unique `user_id`). `api_key` varchar(4096) not null —
the user's Garmin personal API key, stored as given (plain text).
`created_at`, `last_sync_at`, `last_sync_status` (`OK` or `FAILED`).

### `apple_health_connections`

One per user (unique `user_id`). `token_hash` varchar(64), unique —
SHA-256 hex of the sync token; the token itself is shown once and never
stored. `token_created_at`, `last_sync_at`, and the counts of the last
sync: `last_weights_saved/unchanged/skipped`,
`last_body_fat_saved/unchanged/skipped`.

## API

Roles are enforced in `internal/web/router.go` (`ruleFor`) before the
handler runs; handlers then scope every query to the caller's user id.
"All" means USER, DEMO and VIEWER.

### Auth and health

| Method | Path | Roles | Does |
|---|---|---|---|
| POST | `/api/auth/login` | public | `{email, password}` → `{token, role}`. 401 "Unauthorized" for wrong password, unknown email or disabled user. |
| POST | `/api/auth/demo` | public | Token for the demo account → `{token, role}`. 404 when the demo is off. |
| GET | `/actuator/health` | public | `{"status":"UP"}` 200, or `DOWN` 503 when the database does not answer within 2 s. |

### Activities and media

| Method | Path | Roles | Does |
|---|---|---|---|
| GET | `/api/activities?ownerId=` | All | Activities of `ownerId` (default: caller). 403 unless the caller is the owner or has an active share. No order guaranteed. |
| POST | `/api/activities` | USER, DEMO | Create. 201 + `Location`. |
| GET | `/api/activities/{id}` | USER, DEMO | Own activity only; 404 otherwise. |
| PUT | `/api/activities/{id}` | USER, DEMO | Replace all fields; null `details` clears them. 404 if not own. |
| DELETE | `/api/activities/{id}` | USER, DEMO | Delete with its media. 204, 404 if not own. |
| GET | `/api/activities/{id}/media` | All | `[{id}]`. 403 if missing or not readable. |
| POST | `/api/activities/{id}/media` | USER | Multipart part `file`, `image/jpeg` only, ≤ 10 MiB. 201 `{id}`; 415 other types; 413 too large; 404 not own. |
| GET | `/api/media/{id}` | All | The image bytes. 403 if missing or not readable. |
| DELETE | `/api/media/{id}` | USER, DEMO | 204; 403 if missing or not own. |

Activity JSON: `{id, ownerId, activityType, startedAt, duration,
details, notes, createdAt, updatedAt}`. Request: `activityType` and
`startedAt` required, `duration` and `details` optional, `notes` ≤ 255.

### Daily entries

All USER and DEMO, always the caller's own data.

| Method | Path | Does |
|---|---|---|
| GET | `/api/weights?from=&to=` | `[{date, weightKg}]` ascending. Default: last 12 weeks to tomorrow. |
| GET / PUT / DELETE | `/api/weights/{date}` | Read (404 if none), upsert `{weightKg}`, delete (204, 404 if none). |
| GET | `/api/body-fat?from=&to=` | `[{date, bodyFatPercent}]`. Default: last 12 weeks. |
| GET / PUT / DELETE | `/api/body-fat/{date}` | As weights, with `{bodyFatPercent}`. |
| GET | `/api/steps?from=&to=` | `[{date, steps}]`. Default: last 8 weeks. |
| GET | `/api/steps/summary?from=&to=` | Both required, ≤ 366 days. `{from, to, daysLogged, totalSteps, averagePerLoggedDay, bestDay}`. |
| GET / PUT | `/api/steps/goal` | `{goal}`, 1–100000. |
| PUT / DELETE | `/api/steps/{date}` | Upsert `{steps}` (whole number); delete. |
| GET | `/api/diet?from=&to=` | Both required, ≤ 366 days. `[{date, status, comment}]`. |
| PUT / DELETE | `/api/diet/{date}` | Upsert `{status, comment}`; delete. |

`from` after `to` → 400.

### Shares

| Method | Path | Roles | Does |
|---|---|---|---|
| POST | `/api/shares` | USER | `{email, name?}` (name ≤ 100). 201 `{id, email, name, password}`. |
| GET | `/api/shares` | USER | Shares I gave: `[{id, ownerId, email, name}]`, `email` = viewer. |
| GET | `/api/shares/received` | USER, VIEWER | Shares I received: `[{id, ownerId, email}]`, `email` = owner. |
| DELETE | `/api/shares/{id}` | USER | Revoke (sets `deleted_at`). 204, 404 if not mine. |

Share semantics:

- Unknown address: a VIEWER account is created with a random
  20-character password. The password is in the 201 answer once, and
  `password` is null in every other case. The owner passes it on.
- Existing address: allowed only if that account is a VIEWER. Owner's
  own address, the demo address or a USER/DEMO account → 400. An active
  share already there → 409.
- Revoking the viewer's last active share deletes that viewer account
  and all its share rows.

### Integrations

| Method | Path | Roles | Does |
|---|---|---|---|
| GET | `/api/garmin` | USER | `{connected, connectedAt, lastSyncAt, lastSyncStatus}`. |
| POST | `/api/garmin` | USER | `{apiKey}` (not blank, ≤ 4096). 201; 409 if a key exists. |
| DELETE | `/api/garmin` | USER | Remove the key. 204, 404 if none. |
| GET | `/api/apple-health` | USER | `{tokenExists, tokenCreatedAt, lastSync}`. |
| POST | `/api/apple-health/token` | USER | New token, replacing any old one. 201 `{token, status}`. |
| DELETE | `/api/apple-health/token` | USER | 204, 404 if none. |
| POST | `/api/apple-health/sync` | sync token | See below. |

Apple Health sync (`internal/api/applehealth.go`): called by an iPhone
Shortcut with `Authorization: Bearer <sync token>` — not a JWT; the
router lets this one path through and the handler checks the token hash.
Body `{weights: [{date, value}], bodyFat: [{date, value}]}`, at most
1000 entries in all. `value` may be a number or a string with `.` or
`,`. Body fat below 1 is read as a fraction and multiplied by 100. Values
are rounded to one decimal; out-of-range values, bad dates and dates after
tomorrow count as skipped. The latest sample of a day wins. Answer:
`{weights: {saved, unchanged, skipped}, bodyFat: {...}}`. 401 on a bad
token, 400 on an unreadable body.

### Import and client errors

| Method | Path | Roles | Does |
|---|---|---|---|
| POST | `/api/imports/preview` | USER | Read a CSV, write nothing. See CSV import. |
| POST | `/api/imports/confirm` | USER | Save chosen rows in one transaction. |
| POST | `/api/client-errors` | All | Browser reports an uncaught error. 204. |

Client error body: `{name, frames[1..20], route}`, each field matched
against a strict pattern so no user text gets through.

## Auth

- JWT, HS256, signed with `JWT_SECRET` (base64, must decode to at least
  32 bytes, or the server does not start). Claims: `sub` (user id),
  `iat`, `exp`, `authorities: [role]`. 60 s clock skew allowed.
- Lifetime: `JWT_EXPIRATION` (default 24h); demo tokens
  `DEMO_TOKEN_EXPIRATION` (default 2h). No revocation before expiry.
- No token on a protected path → 401. Wrong role → 403. Malformed or
  bad token → 401 with a `WWW-Authenticate` error.
- Login compares against a dummy hash for unknown emails, so timing does
  not reveal which addresses exist.
- Test account: when `E2E_PASSWORD` is set (≥ 24 characters) the server
  creates or resets `e2e@e2e.invalid` as a USER with that password and
  logs a warning. `dev.sh` sets it; it must never be set on staging or
  prod.
- Every answer carries no-cache, `X-Frame-Options: DENY` and
  `X-Content-Type-Options: nosniff`.

## Error handling

Handlers return an `error`; `web.WriteError` turns it into the answer.

- `*web.Error` decides the shape:
  - **plain text** (`web.Text`) — e.g. 404 "Activity does not exist",
    409 "Share already exists". Content type follows `Accept`.
  - **ProblemDetail** (`web.Problem`) — `application/problem+json`
    `{detail, instance, status, title}`. Used for unreadable JSON ("Failed
    to read request"), wrong content type (415), bad path or query values,
    missing multipart part, unknown route (404), wrong method (405).
  - **validation** (`web.Invalid`) — 400 JSON map of field to messages,
    e.g. `{"weightKg": ["must be less than or equal to 400.0"]}`. Nested
    fields use paths like `details.exerciseList[0].name`.
- A unique, foreign-key or check violation in the database → 409
  "Request conflicts with existing data".
- Anything else, and a panic → 500 "Internal server error", logged, and
  handed to the error reporter.

Error reporter (`internal/errorreport`): when
`ERROR_REPORT_GITHUB_TOKEN` and `ERROR_REPORT_GITHUB_REPO` are set, it
opens a GitHub issue labelled `prod-error` with the route, error type and
the app's stack frames — never the message. Same fingerprint already
open → no new issue. At most `ERROR_REPORT_MAX_PER_HOUR` (default 5) an
hour; a queue of 10, extra reports dropped. Browser reports from
`/api/client-errors` go the same way.

## Background jobs (`main.go`)

- **Demo reset** — when `DEMO_ENABLED` is `true` (default): once at
  start and daily at 03:30 server-local time. In one transaction it
  creates or resets the demo user (new random password, goal 8000),
  deletes all its data, shares and connections, and inserts freshly
  generated weights, body fat, steps, diet and activities. Media files
  are removed after commit. If a non-DEMO user holds the demo address,
  nothing happens and an error is logged.
- **Garmin sync** — every hour on the hour (UTC), for every connection:
  get an access token from the API key, fetch yesterday's and today's
  step counts (never days before the key was added), skip counts ≤ 0 or
  > 999999, upsert as `GARMIN`. Records `OK` or `FAILED` and the time.

## CSV import (`internal/importer`, `internal/api/imports.go`)

Preview (`multipart/form-data`, part `file`, optional `year`):

1. Checks: file name ends in `.csv` (else 415), not empty (400), no NUL
   bytes (415), ≤ 10 MiB upload, ≤ `IMPORT_MAX_TEXT_BYTES` of text
   (default 200000; 413). `year` must be 2000–2100.
2. Decode: UTF-8, else Windows-1257; BOM dropped. Delimiter guessed
   from tab, `;` and `,` over the first 20 lines.
3. Limit: `IMPORT_DAILY_PREVIEW_LIMIT` previews per user per UTC day
   (default 20; 429). Counted in memory.
4. The model is asked what the file is, given the first
   `IMPORT_ANALYSIS_ROWS` non-blank lines (default 40). Answer kinds:
   - `TABLE` — dates down a column, weight and/or steps columns.
   - `DAY_GRID` — days across the columns in week blocks. Year from the
     `year` field, else a single year in the file name, else the latest
     year that puts no value in the future; returned as `assumedYear`.
     The answer's `kind` is `TABLE`.
   - `WORKOUT_GRID` — a training-plan sheet. A second question asks for
     the layout (name, target reps, video columns; week blocks with
     weight/reps/RIR/comment columns; workout row ranges).
   - `UNKNOWN` — empty preview.
5. The model only says **where** things are; Go reads every value from
   the cells. Each answer is parsed against a strict JSON schema and
   checked (columns in range, labels present in the sheet, no exercise
   row left out). Rejected answers are sent back with the problems; 2
   attempts in all, then 502.
6. Answer: `{kind, workouts[{label, details, alreadyImported}],
   weights[{date, weightKg, existingWeightKg}], steps[...],
   unchangedWeights, unchangedSteps, unreadableRows, skippedEntries,
   assumedYear}`. Rows equal to what is stored are only counted; future
   dates count as unreadable. More than 200 workouts → 413.

`alreadyImported`: SHA-256 fingerprint over exercise names (trimmed,
lower case), weights and reps, compared with `import_fingerprint` of the
user's activities. Later edits do not change the stored fingerprint.

Confirm: `{workouts[{startedAt, details, notes}] ≤ 200, weights ≤ 5000,
steps ≤ 5000}`, all validated first; then one transaction. Workouts are
saved as `WEIGHTS` with a fingerprint; weights and steps are upserted as
`MANUAL`. Answer: counts saved.

OpenRouter (`importer/mapper.go`): `POST {OPENROUTER_BASE_URL}/chat/completions`,
model `OPENROUTER_MODEL`, temperature 0, `response_format` strict
`json_schema`, timeout `OPENROUTER_TIMEOUT` (default 60s). Without
`OPENROUTER_API_KEY` and base URL every preview answers 502.

Not built: Excel, body fat, aerobic and diet rows, workout dates from
the file.

## Frontend (`frontend/src`)

- `api/` — one module per backend area over a `fetch` wrapper
  (`client.ts`). The user's token and role live in `localStorage`
  (`token`, `role`); the demo token is kept in memory only. A 401 clears
  the token.
- `auth/` — `AuthContext`, `RequireAuth` (to `/login`), `RequireOwner`
  (a VIEWER is sent to `/shares`), `DemoGate` (fetches a demo token and
  fetches again when it expires).
- Routes (`lib/routes.ts`): `/login`; owner pages `/` (dashboard),
  `/activities`, `/activities/:id` (workout), `/aerobic`, `/diet`,
  `/import`, `/garmin`, `/apple-health`; shared pages `/shares` and
  `/shared/:ownerId` (read-only log of another owner); demo pages under
  `/demo` (dashboard, activities, workout, aerobic, diet).
- Dashboard cards: weight, body fat, steps (with goal), calendar,
  aerobic weeks.
- Languages: Estonian and English (`locales/et`, `locales/en`), choice
  stored in `localStorage` (`language`).
- Uncaught browser errors are sent to `/api/client-errors`.
- Dev server proxies `/api` to the backend (`vite.config.ts`).

## Local run and tests

| What | Command |
|---|---|
| Database | `docker compose up -d` — `postgres:17-alpine`, db/user/password `tracker`, port 5432. |
| Migrate | `docker compose run --rm --build migrate` — the `migrate` profile service; `MIGRATE_DATABASE` picks the database. |
| Whole app | `./dev.sh` — random `JWT_SECRET` and `E2E_PASSWORD` (written to `build/e2e-password`), migrate, build and start the backend on 8080, then `yarn dev` on 5173. |
| Backend checks | `.factory/check.sh backend` — `gofmt`, `go vet`, fresh `tracker_test` database migrated by Liquibase, then `go test -p 1 ./...`. |
| Frontend checks | `.factory/check.sh frontend` — `yarn lint` (oxlint), `yarn test` (Vitest), `yarn build`. |
| End to end | `.factory/check.sh e2e` — starts `dev.sh`, runs Playwright (`frontend/e2e/`: demo, demo pages, owner flows as the test account). |

Backend tests that need a database read `TEST_DATABASE_URL`
(`internal/api/db_test.go`); without it they are skipped. Handler tests
in `internal/api/handler_test.go`; pure unit tests in `importer`,
`demo`, `garmin`, `errorreport`, `web`, `workout`, `javafmt`.

Backend settings (env): `DATABASE_URL`, or `SPRING_DATASOURCE_URL`
(jdbc form) with `SPRING_DATASOURCE_USERNAME`/`PASSWORD` — the old names,
still used by `infra/compose.yml`; `DB_MAX_CONNECTIONS` (10);
`SERVER_PORT` (8080); `STORAGE_ROOT_PATH`; `GARMIN_BASE_URL`,
`GARMIN_TIMEOUT`; plus the JWT, demo, import, OpenRouter and error-report
settings above.

## Known gaps

- `POST /api/activities/{id}/media` and `/api/imports/preview` answer
  500 (and file an error report) for a malformed multipart body; the
  media endpoint also does so for a non-multipart request.
- `GET /api/activities` has no `ORDER BY`; the frontend sorts.
- The import preview limit is in memory: a restart resets it.
- Garmin API keys are stored in plain text in the database.
- No token revocation: a disabled user or revoked role keeps access
  until the JWT expires (24h).
- `users.deleted_at` exists but nothing uses it.
