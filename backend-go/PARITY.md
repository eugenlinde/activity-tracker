# Go backend — parity with the Spring backend

**History.** This file records how the Go backend was shown to answer
like the Spring backend before it replaced it (December 2026). Spring and
the parity oracle (`backend-go/parity/`) were removed on 2026-12-04; the
commands below that need them work only on older commits (up to
`8c595d4`).

The Go app in `backend-go/` is meant to replace the Spring app in `src/`
without changing the database or the HTTP API: same Postgres schema
(Liquibase still creates it), same paths, status codes and JSON bodies,
same environment variables. Production switches to it with the pull
request after 205; rollback and restore are in `docs/ARCHITECTURE.md`
("Go backend in production").

## How it was checked

| Check | Command (from `backend-go/`) | Result on 2026-12-04 |
|---|---|---|
| Go unit tests | `go vet ./... && go test ./...` | all packages pass |
| Go tests that need a database | `TEST_DATABASE_URL=postgres://tracker:tracker@localhost:5432/gopar_test go test -p 1 ./...` (a database copied from one Liquibase migrated) | pass |
| Parity oracle | `go run ./parity -java <JDK 26 java> -spring-jar <bootJar> -go-binary <built Go app> -work-dir <tmp>` | **210 of 210 requests the same**, report in `parity/RESULT.md` |
| Browser tests against Go | `GO_BINARY=<built Go app> parity/e2e.sh go` | **5 of 5 Playwright tests pass** |
| Browser tests against Spring (for the RAM baseline) | `SPRING_JAR=<jar> JAVA=<java 26> parity/e2e.sh spring` | 5 of 5 pass |
| Container | `docker build -t tracker-go .`, then 1,200 API requests | starts, serves, 16 MiB |
| Migrate image on an empty database | `docker build -f backend-go/migrate.Dockerfile -t tracker-migrate .` (from the repo root), run against an empty database | 26 changesets applied; schema (`pg_dump -s`) and `databasechangelog` rows (id, author, file name, checksum) identical to the Spring-migrated database |
| Migrate image on a Spring-migrated database | same image against a copy of `gopar_base` | 0 run, 26 previously run |
| Parity and e2e on a database only the migrate image built | `-base-db gopar_mig_new`, `BASE_DB=gopar_mig_new parity/e2e.sh go` | 210/210, Playwright 5/5; Spring started on it too and found nothing to run |
| Compose wiring | `infra/compose.yml` + `compose.staging.yml` (the overlay `compose.go.yml` at the time, now folded in), empty volume | migrate exits 0, then the Go api starts and answers UP; api 12 MiB, database 29 MiB |
| Handler tests | `go test -p 1 ./internal/api/` with `TEST_DATABASE_URL` | login, entry ownership, activities, shares, media; a mutation that drops the user filter from `GET /api/activities/{id}` is caught |
| CI | job `go` in `ci.yml` (was `go.yml`) on every pull request and push to `main` | gofmt, vet, all tests with a database built by the migrate image, the parity oracle; `e2e` runs the browser tests against Go |
| Staging, by hand (2026-12-04, commit `dabee5e`) | overlay deploy on the staging slot | health UP over HTTPS; migrate exit 0; staging api 13 MiB (Spring there: about 322 MiB); server available memory 1615 → 1901 MB; prod container not restarted, prod health 200 before and after |
| Switch and rollback rehearsal, laptop (2026-12-04) | the real `deploy.sh` in a copy of `/opt/tracker`, local images, `docker compose pull` skipped | failing migration → automatic rollback to Spring and its compose; Spring → Go (0 changesets) → Spring → Go keeps all data, each reads workouts and images the other wrote; pre-switch dump restores to the Spring state |

**What the parity oracle does.** It copies one Liquibase-migrated database
(`gopar_base`) into `gopar_spring` and `gopar_go`, seeds the same users
into both, starts the Spring jar and the Go binary side by side with the
same secrets and a fake OpenRouter, sends the same 210 requests to both
in lockstep (tokens, ids and passwords captured from each app's own
answers), and compares status code, content type and body. JSON is
compared as data; values that differ by nature (`createdAt`,
`updatedAt`, tokens, generated passwords, connection timestamps) are
only checked for being set or null. Validation-error lists are compared
as sets, since Hibernate returns them in no fixed order.

**The e2e run** points the Vite dev proxy at the Go port through the
existing `API_TARGET` variable; no frontend file changed.

## RAM

Resident memory of the backend process, sampled every 0.5 s while the
Playwright suite ran against it (same machine, same database, same
tests):

| Backend | Idle after start | Peak during e2e | Average |
|---|---|---|---|
| Spring (JDK 26, no heap limit set) | 834 MB | 834 MB | 702 MB |
| Go | 20 MB | 23 MB | 19 MB |
| Go in its container, after 1,200 requests (`docker stats`) | — | 16 MiB | — |

Prod runs Spring with `-XX:MaxRAMPercentage=60` on a 4 GB box and was
measured at about 960 MB, so the local Spring number is in the same
range. The Go image is 31 MB; the Spring image carries a JRE.

## Endpoints

Every endpoint is **parity green**: the oracle sent the listed cases to
both apps and got the same answers. The numbers are rows in
`parity/RESULT.md`.

| Endpoint | Status | Rows in `parity/RESULT.md` |
|---|---|---|
| `GET /actuator/health` | green | 1; HEAD 200 |
| `POST /api/auth/login` | green | 2–14 (ok, email normalised, wrong password, unknown, disabled, validation, empty, blank, malformed JSON, missing and wrong content type, e2e account); viewer 105, 115, 117 |
| `POST /api/auth/demo` | green | 15; bad token on an open path 18 |
| Authentication and routing in general | green | 16–17 (no token, bad token), 19–20 (unknown path), 21 (wrong method), 22 (trailing slash), 197 (HEAD), 198–199 (OPTIONS) |
| `GET /api/weights` | green | 36–39, 109 (viewer → 403), 159, 201 |
| `GET /api/weights/{date}` | green | 40–43, 196 (Accept text/html) |
| `PUT /api/weights/{date}` | green | 23–35, 187, 210 |
| `DELETE /api/weights/{date}` | green | 44–45 |
| `GET /api/body-fat` | green | 49, 160, 202 |
| `GET /api/body-fat/{date}` | green | 50, 52 |
| `PUT /api/body-fat/{date}` | green | 46–48 |
| `DELETE /api/body-fat/{date}` | green | 51 |
| `GET /api/steps` | green | 59, 203; unmapped `GET /api/steps/{date}` → 405 in 60 |
| `GET /api/steps/summary` | green | 61–65, 204 |
| `GET /api/steps/goal` | green | 66, 69, 207 |
| `PUT /api/steps/goal` | green | 67–68 |
| `PUT /api/steps/{date}` | green | 53–58, 70 (`summary` as a date) |
| `DELETE /api/steps/{date}` | green | 71–72 |
| `GET /api/diet` | green | 78–80, 205 |
| `PUT /api/diet/{date}` | green | 73–77 |
| `DELETE /api/diet/{date}` | green | 81–82 |
| `GET /api/activities` | green | 89, 96–97, 107–108 (viewer), 138, 173, 206 (demo) |
| `POST /api/activities` | green | 83–88, 188–190 |
| `GET /api/activities/{id}` | green | 90–92, 95, 110 (viewer → 403) |
| `PUT /api/activities/{id}` | green | 93–94 |
| `DELETE /api/activities/{id}` | green | 136–137 |
| `GET /api/activities/{id}/media` | green | 126–128 |
| `POST /api/activities/{id}/media` | green | 120–125, 135, 191 (JSON body → 500, as Spring), 192 (11 MB → 413), 209 (demo → 403) |
| `GET /api/media/{id}` | green | 129–131, 134 (file bytes compared) |
| `DELETE /api/media/{id}` | green | 132–133 |
| `POST /api/shares` | green | 98–103, 113, 193 |
| `GET /api/shares` | green | 104, 111 (viewer → 403), 208 (demo → 403) |
| `GET /api/shares/received` | green | 106, 119 |
| `DELETE /api/shares/{id}` | green | 114, 116 (last share removes the viewer account), 118 |
| `GET /api/garmin` | green | 139, 144, 147 (demo → 403) |
| `POST /api/garmin` | green | 140–143 |
| `DELETE /api/garmin` | green | 145–146 |
| `GET /api/apple-health` | green | 148, 158 |
| `POST /api/apple-health/token` | green | 149 |
| `DELETE /api/apple-health/token` | green | 162–163 |
| `POST /api/apple-health/sync` | green | 150–157 (no or bad token, empty, not JSON, not a list, mixed samples with skips, repeat → unchanged, manual entry not overwritten); GET → 405 in 161 |
| `POST /api/client-errors` | green | 112, 164–167, 194–195 |
| `POST /api/imports/confirm` | green | 168–172 |
| `POST /api/imports/preview` | green | 174–186 (content type, no file, not CSV, empty, blank, binary, year checks, TABLE, DAY_GRID, WORKOUT_GRID, UNKNOWN, unusable model answer → 502) |
| Demo account reads | green | 201–208: the 90 days of generated demo data are identical, because the Go app ports `java.util.Random` |

There are **no 501 stubs**: Garmin, Apple Health and OpenRouter are all
implemented.

## Background work (not reachable through the oracle)

| Job | Spring | Go | How checked |
|---|---|---|---|
| Demo reset at start and daily at 03:30 server time | `DemoResetScheduler` | `main.go` `daily`, `ResetDemo` | oracle rows 201–208 (data after the start reset), DB test `TestResetDemoReplacesData`, `TestResetDemoLeavesForeignAccountAlone` |
| Garmin step sync hourly at :00 UTC | `GarminSyncScheduler` | `main.go` `hourly`, `GarminSyncAll` | DB test `TestGarminSync` with a fake Garmin client; client against an `httptest` server. **Not run against real Garmin.** |
| Test account from `E2E_PASSWORD` | `TestAccountService` | `EnsureTestAccount` | e2e signs in with it; DB test |
| Error reports to GitHub issues | `ErrorReporter` | `internal/errorreport` | against an `httptest` GitHub; **not run against real GitHub** |

## Known differences

None of these showed up in the oracle or the browser tests; they are what
reading the two codebases side by side turned up.

1. **JSON field names**: Go's decoder matches field names without regard
   to case (`WEIGHTKG` is accepted); Jackson does not. Lenient, harmless.
2. **Enum as a number, date as an array**: Jackson accepts
   `"activityType": 0` and `"date": [2026,11,1]`; Go answers 400.
   The frontend sends neither.
3. **`WWW-Authenticate` header wording** on 401/403 differs slightly; the
   status codes and the empty bodies are the same.
4. **List order**: the activity list is ordered in Go (newest start
   time first, then newest id first) while Spring's was unordered; the
   share lists are ordered by id in Go and unordered in Spring.
5. **500 error reports**: the issue title and fingerprint come from Go
   type and function names, so an issue opened by Spring for the same bug
   will not be recognised as a duplicate after the switch.
6. **`JWT_SECRET` shorter than 32 bytes**: Go refuses to start; Spring
   starts and then fails every login.
7. **OpenRouter not configured**: Spring refuses to start without
   `OPENROUTER_*`; Go starts and answers the import preview with the
   usual 502.
8. **Importer, messages back to the model**: Hibernate's wording for a
   null list element was guessed; message order may differ. Users never
   see these. A null `headerRows`/`dateColumn`/`labelColumn` is read as 0.
9. **JSON request bodies** are capped at 10 MB in Go (uploads and the
   Apple Health sync too); Spring has no cap for JSON.
10. **Logs** are Go `slog` text lines, not Logback.

## Schema: who applies Liquibase changesets

The changelog stays in `src/main/resources/db/changelog` (one source of
truth). `backend-go/migrate.Dockerfile` builds a one-shot image: the
Liquibase CLI 5.0.3 (the version Spring Boot uses, pinned by digest),
the PostgreSQL driver 42.7.11 (the one Spring uses), and the changelog
copied in at `db/changelog/...`, so the file names Liquibase records
are the same as Spring's (`db/changelog/2026/...`). Spring and the CLI
can therefore take turns on one database: neither re-runs the other's
changesets. `infra/compose.yml` runs it as the service `migrate`
before `api` starts (`service_completed_successfully`). If the
migration fails, the api is not started, the health check never says
UP and `deploy.sh` goes back to the previous version.

## Not done

- **Real outside services**: Garmin, GitHub issues and OpenRouter were
  only exercised against fakes. No paid call was made. In production
  they meet the real services for the first time.
- **The factory still writes Spring.** `factory-check`, `dev.sh` and the
  agent prompts build and run Spring. After the switch a feature written
  only in Spring makes the parity oracle red. Moving the factory to Go
  is a separate change.
