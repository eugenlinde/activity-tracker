# AI Factory Audit

## Summary

- **Date:** 2026-12-03
- **Project:** activity-tracker (Spring Boot 4 / Java 26 / Gradle, React 19 + Vite + TypeScript, PostgreSQL + Liquibase, Bash factory scripts, GitHub Actions)
- **Autonomy level:** L3 — Agent delivers a PR that is validated automatically before human review
- **Binding cap:** capped at L3 by D4 = 1
- **Next target:** L4 — needs D4 ≥ 2 (D6 = 2 already holds)
- **Verdict:** The writing agents never run anything: the implementation and fix agents have no `Bash`, so every compile error or failing test costs a full push → CI → fix round, and the app cannot be started locally with one command.

## Scores

| Dimension | Score | Evidence | Gaps |
|-----------|-------|----------|------|
| D1 Agent context & skills | 2 | `CLAUDE.md` (role, hard rules, conventions, roadmap, `.claude/` memory rules); `docs/ARCHITECTURE.md` (2158 lines, kept current per CLAUDE.md rule) gives `./gradlew bootRun`, `./gradlew test`, `yarn lint`, `yarn test`, `yarn build` (lines 50–72); conventions repeated in `factory/implement/prompt.md`, `factory/fix/prompt.md`, `factory/spec/prompt.md`. Commands pass in CI (see D3). Not 3: no `.claude/skills/` or `.claude/commands/` (checked), no scoped instructions in subdirectories (`frontend/README.md` is Vite boilerplate), `README.md` "Status" still says deployment, staging, agent loop and monitoring "are not built yet". | F-01, F-02 |
| D2 Guardrails | 2 | Backend (F-03, 2026-12-03): `build.gradle` has Spotless 8.11.0 (`removeUnusedImports`, `trimTrailingWhitespace`, `leadingTabsToSpaces`, `endWithNewline`; `spotlessCheck` runs in `./gradlew build`) and Error Prone 2.53.0 (build fails on ERROR-level bug patterns; about 20 warnings stay warnings); run on branch `f03-backend-format-lint`: `./gradlew build` BUILD SUCCESSFUL, 841 tests, 0 failures; a planted unused import failed `spotlessCheck`. Frontend (F-04): `"strict": true` in both tsconfig files, `yarn lint` is `oxlint --deny-warnings` with three React rules off (`.claude/DECISIONS.md`, 2026-12-03); `yarn lint` exit 0, `yarn test` 339 passed, `yarn build` exit 0. Shell: `shellcheck` in required CI job `infra`. All run in CI on every PR. Not 3: the formatter is light (no full code style, see F-15); no project-level agent hooks (`.claude/settings.local.json` holds only a permission); no custom lint rules from review comments. | F-15 |
| D3 Automated validation | 2 | 73 backend test files, 678 `@Test` methods, 12.4k test LOC vs 7.4k main LOC; Testcontainers Postgres (`TestcontainersConfiguration.java`); 28 Vitest files under `frontend/src/lib/` and `frontend/src/api/`; factory/infra script suites (`factory/test/*.sh`, `infra/test/run.sh`, rules mutation-checked per ROADMAP). One command each: `./gradlew build`, `yarn test`. CI on `main`: last 8 runs green (`gh run list --workflow ci.yml --branch main`); PR runs 10 success / 5 failure of last 15 (includes factory first attempts and a GitHub outage, commit `c718508`). Specs list tests before implementation (`factory/spec/prompt.md` `## Tests`). Not 3: no e2e/browser test of a user path; staging is checked by hand; Testcontainers image `postgres:latest` not pinned (`docs/ARCHITECTURE.md` line 55). Suite not run locally in this audit (CI evidence used). | F-05, F-06 |
| D4 Agent-runnable environment | 1 | `docker-compose.yml` (Postgres 17 only); `README.md` setup is 3 terminals and manual exports (`JWT_SECRET` has no default in `application.properties` line 6); no `Makefile`/`justfile`/devcontainer; `infra/env.example` is for the server, no local `.env.example`; tests need only Docker (no secrets). Seed data exists as the demo account (issue 154). Factory agents run in GitHub Actions and "run no commands" (`factory/spec/prompt.md` line 13), so they cannot run the app or tests themselves; CI is their only feedback. Self-check (rubric D4 since 2026-12-03): the implementation and fix agents get `--tools "Read,Grep,Glob,Edit,Write"` with edits limited to `src/`, `frontend/src/`, `http/`, `docs/` (`.github/workflows/factory-agent.yml` lines 118–119); spec and review agents get `Read,Grep,Glob` (`factory/run-agent.sh` line 72). No `Bash` tool, so the agent that writes a change never runs the tests on it before pushing; the first test run is CI after the push. Developer's decision, 2026-11-23/24 (ROADMAP F4 slice 2: "the agent runs no commands"). | F-07, F-13, F-14 |
| D5 Spec & triage | 3 | `spec.yml` + `factory/spec/`: every issue gets a triage+spec agent that answers questions, out-of-reach, or a spec with `## Product`, `## Tech`, `## Tests`, `## Done when`, listed assumptions and a computed risk (`factory/spec/prompt.md` lines 15–56); developer approves with label `approved`; labels `needs-info`, `spec-ready`, `approved`, `queued`, `needs-human`. Last 30 issues: 17 `enhancement,approved,spec-ready`. Plans/specs in `docs/superpowers/plans/` and `docs/superpowers/specs/`. No `.github/ISSUE_TEMPLATE` (not needed: the spec agent normalises input). | — |
| D6 Review gates & human checkpoints | 2 | `ci.yml` on every PR (backend, frontend, infra); branch protection on `main`: required checks `backend`, `frontend`, `infra` (`infra` added 2026-12-03, F-08), strict, enforced for admins (`gh api …/branches/main/protection/required_status_checks`); review agent + gate + fix agent (`review.yml`, `factory/gate.sh`, `factory/review/rubric.md` with `security` and `cannot-start` severities); PR deployed to staging (`staging.yml`); every merge is the developer's; agents cannot touch `build.gradle`, package files, workflows, `infra/`, `factory/` (`factory/implement/prompt.md` line 7) so new dependencies always need a human. Not 3: no CODEOWNERS and no flag that a PR touches Liquibase changelogs or security/auth code, so those merges look like any other; PR evidence is CI + review text, no screenshots. | F-09 |
| D7 Measurement | 1 | Per-run numbers only: `factory/implement/run-numbers.sh` extracts turns, seconds, cost, denials per agent run and `factory/implement/report.sh` posts them on the issue/PR. Nothing aggregates them; no cycle time, throughput or agent-share report (git shows `claude[bot]` 45 and `github-actions[bot]` 33 of 275 commits since 2026-11-12, but nobody computes it). | F-10 |
| D8 Self-improvement | 1 | Incident → rule edits exist: prompts forbid the `Bearer` wording after GitHub dropped answers (commit "factory: prompts forbid the wording GitHub's runner drops as a secret", 2026-11-27); Vitest + "where frontend logic and its test go" after `no test` findings on #81/#83 (ROADMAP F4 2c); `.claude/DECISIONS.md` and `.claude/NOTES.md` log reasons. No written routine or lessons log; no golden tasks/evals rerun when prompts or the model change (the one rehearsal on planted defects, 2026-11-23, was one-off). | F-11, F-12 |

## Gaps

### F-01 – Bring README status up to date and put the exact commands in CLAUDE.md
- **Dimension:** D1
- **Impact:** medium
- **Effort:** S
- **Status:** done (2026-12-03)
- **Resolution:** `README.md` (status), `CLAUDE.md` ("Commands" block).
- **Why it matters:** An agent arriving cold reads `README.md` first and is told staging, the agent loop and monitoring do not exist; the commands it needs are buried in a 2158-line architecture doc.
- **Fix idea:** Replace the README "Status" paragraph with a pointer to `.claude/ROADMAP.md`; add a short "Commands" block to `CLAUDE.md` (`docker compose up -d`, `./gradlew build`, `cd frontend && yarn lint && yarn test && yarn build`, `bash factory/test/run.sh` …).

### F-02 – Add a project skill for the most repeated interactive task
- **Dimension:** D1
- **Impact:** low
- **Effort:** M
- **Status:** open
- **Why it matters:** Interactive sessions redo the same steps by hand (writing a factory issue, drilling a factory change, updating ROADMAP/NOTES/ARCHITECTURE at session end) and can drift from how it was done last time.
- **Fix idea:** `.claude/skills/session-close/` (or `factory-drill/`) that lists exactly which docs to update and how drills are recorded.

### F-03 – Add a Java formatter and linter, check-only, to the backend build
- **Dimension:** D2
- **Impact:** high
- **Effort:** M
- **Status:** done (2026-12-03)
- **Resolution:** `build.gradle` (Spotless 8.11.0 light rules, Error Prone 2.53.0), six Java files fixed, `factory/implement/prompt.md` and `factory/fix/prompt.md` (the new rules), `.claude/DECISIONS.md`, `docs/ARCHITECTURE.md`; issue 165.
- **Why it matters:** Backend code from the implementation and fix agents is checked only by `javac`, tests and an LLM reviewer; style and common bug patterns are caught by luck.
- **Fix idea:** A Gradle plugin is a new dependency, so the developer decides which (e.g. Spotless with palantir-java-format in `check`, or Error Prone). Format the codebase once in a separate PR, then `./gradlew build` fails on drift. Agents cannot run the formatter, so the fix loop absorbs a format failure — measure how often before adding more rules.

### F-04 – Make frontend checks strict: TypeScript `strict` and oxlint `--deny-warnings`
- **Dimension:** D2
- **Impact:** high
- **Effort:** S
- **Status:** done (2026-12-03)
- **Resolution:** `frontend/tsconfig.app.json`, `frontend/tsconfig.node.json` (`strict`), `frontend/package.json` (`oxlint --deny-warnings`), `frontend/.oxlintrc.json` (three React rules off), `.claude/DECISIONS.md`; issue 163.
- **Why it matters:** `tsconfig.app.json` lacks `"strict": true` and `yarn lint` passes with warnings, so agent-written frontend code can introduce implicit `any`, null slips and lint warnings without CI noticing.
- **Fix idea:** Fix the open oxlint warnings, change `lint` to `oxlint --deny-warnings`, turn on `"strict": true` in `frontend/tsconfig.app.json` and fix what `tsc -b` reports. Already in the ROADMAP backlog ("CI hardening").

### F-05 – Add one end-to-end test of the critical user path
- **Dimension:** D3
- **Impact:** medium
- **Effort:** L
- **Status:** open
- **Why it matters:** Unit and slice tests pass while the running app can still be broken end to end (routing, auth header, frontend↔API contract); today only the developer on staging finds that.
- **Fix idea:** One Playwright test (new dependency → developer's decision): log in to the demo account, add a workout, see it on the dashboard; run it in CI against the built images or against the PR's staging slot.

### F-06 – Pin the Testcontainers Postgres image to 17
- **Dimension:** D3
- **Impact:** low
- **Effort:** S
- **Status:** open
- **Why it matters:** Tests run on `postgres:latest` while prod runs 17; a new Postgres major can turn CI red for reasons unrelated to the change, and the fix agent will chase it.
- **Fix idea:** Use `postgres:17-alpine` in `TestcontainersConfiguration.java` (already in the ROADMAP backlog).

### F-07 – One command to run the app locally
- **Dimension:** D4
- **Impact:** medium
- **Effort:** M
- **Status:** open
- **Why it matters:** An interactive agent needs three terminals and hand-made exports (`JWT_SECRET` has no default) to see a change running, so verification in the browser is often skipped.
- **Fix idea:** A local `.env.example` with dev-only values and a `make dev` (or compose profile) that starts Postgres, the backend with the demo data, and the Vite dev server.

### F-08 – Make the `infra` CI job a required check
- **Dimension:** D6
- **Impact:** medium
- **Effort:** S
- **Status:** done (2026-12-03)
- **Resolution:** `infra` added to the required status checks on `main` (GitHub branch protection, by the builder with the developer's ok); `docs/ARCHITECTURE.md`.
- **Why it matters:** Shellcheck and the factory/infra script tests run on every PR but branch protection requires only `backend` and `frontend`, so a PR that breaks the factory's own scripts can be merged green.
- **Fix idea:** Add `infra` to the required status checks on `main` (developer's action in repo settings).

### F-09 – Flag pull requests that touch protected areas
- **Dimension:** D6
- **Impact:** medium
- **Effort:** S
- **Status:** done (2026-12-03)
- **Resolution:** `.github/workflows/protected.yml` adds the label `protected-area`; `docs/ARCHITECTURE.md`.
- **Why it matters:** The factory may write Liquibase changesets and security/auth code; the developer merges every PR, but nothing tells them this one changes the schema or access rules, so it gets the same look as a label tweak.
- **Fix idea:** In `factory/review/collect.sh` (or a small CI step), add label `protected-area` and a line in the review comment when the diff touches `src/main/resources/db/changelog/`, security config, or authentication packages. Keep the human merge; this only makes it explicit.

### F-10 – A weekly factory numbers report
- **Dimension:** D7
- **Impact:** medium
- **Effort:** S
- **Status:** done (2026-12-03)
- **Resolution:** `factory/stats.sh`, `.github/workflows/stats.yml` (weekly, table on the run page); `docs/ARCHITECTURE.md`.
- **Why it matters:** The per-run cost and turns are posted and then lost; nobody can say whether the factory got faster, cheaper or needed fewer fix rounds after a prompt change.
- **Fix idea:** `factory/stats.sh` using `gh`: per week, issues approved → PR merged (cycle time), merged factory PRs, fix rounds and `needs-human` count, sum of posted costs, share of commits by `claude[bot]`.

### F-11 – Write down the lessons routine
- **Dimension:** D8
- **Impact:** medium
- **Effort:** S
- **Status:** open
- **Why it matters:** Prompt fixes after incidents happen, but only when someone remembers; the same agent mistake can return after a model change without anyone noticing it is a repeat.
- **Fix idea:** `docs/agent-lessons.md` (one line per mistake: date, issue/PR, what the agent did, which prompt/rubric/lint rule now prevents it) and a rule in `CLAUDE.md`: a mistake seen twice becomes a prompt, rubric or lint change that cites the lesson.

### F-12 – Golden tasks to rerun when prompts or the model change
- **Dimension:** D8
- **Impact:** low
- **Effort:** M
- **Status:** open
- **Why it matters:** Prompt and model changes are validated by script tests (which check the shell, not the agent) and by the next real issue; a regression in agent quality shows up only in production work.
- **Fix idea:** Three replayable past issues (e.g. a clear small request like #74, a vague one like #72, the planted-defect PR from 2026-11-23) with expected outcomes, rerun by hand via `workflow_dispatch` before switching model or merging a prompt change.

### F-13 – Let the writing agent run the build and tests on its change before pushing
- **Dimension:** D4
- **Impact:** high
- **Effort:** M
- **Status:** done (2026-12-03)
- **Resolution:** `factory/check.sh`, `.github/workflows/factory-agent.yml` (Java, Node, two allowed `factory-check` commands), `factory/implement/prompt.md`, `factory/fix/prompt.md`, `docs/ARCHITECTURE.md`. First real agent run with it: see History.
- **Why it matters:** The implementation and fix agents have no `Bash` tool, so every compile error or failing test costs a full push → CI → gate → fix-agent round (up to 3) instead of being caught in the agent's own session; this also keeps D4 below 2, which caps L4.
- **Fix idea:** This reverses part of the developer's 2026-11-23/24 decision ("the agent runs no commands"), so it is the developer's call. Smallest version: in `.github/workflows/factory-agent.yml` add only exact commands to `--allowedTools` (`Bash(./gradlew build)`, `Bash(yarn --cwd frontend lint)`, `Bash(yarn --cwd frontend test)`), tell the agent in `factory/implement/prompt.md` and `factory/fix/prompt.md` to run them before committing, and post the result in `factory/implement/report.sh`. Risk to weigh first: the agent's code then runs in a job that holds the app's token — run it in a job without secrets, or accept it explicitly. Workflow files are out of the agent's reach, so this is built in an interactive session.

### F-14 – Have the writing agent check its change in the running app and attach evidence
- **Dimension:** D4
- **Impact:** low
- **Effort:** L
- **Status:** open
- **Why it matters:** Tests can pass while the screen or endpoint the issue asked for is still wrong; today only the developer on staging sees the change running.
- **Fix idea:** After F-13: the agent starts the app with the demo data (needs F-07), calls the changed endpoint or opens the page with a headless browser, and attaches the API response or a screenshot to the PR comment. A browser tool is a new dependency → developer's decision.

### F-15 – Full Java formatting once agents can run the formatter
- **Dimension:** D2
- **Impact:** low
- **Effort:** M
- **Status:** open
- **Why it matters:** The backend formatter checks only imports and whitespace, so code style still drifts between agent runs and review comments about layout cannot be turned into rules.
- **Fix idea:** After F-13: add `palantirJavaFormat()` to the Spotless block, reformat the codebase in one pull request, let the writing agents run `./gradlew spotlessApply` before committing; consider turning chosen Error Prone warnings into errors.

## Next steps

1. F-13 – Lifts the binding cap (D4) and removes a CI round per agent mistake. Needs the developer's decision on letting agents run commands.
2. F-07 – The other D4 condition: one command to run the app locally with the demo data.
3. F-09 – Small change that makes every schema or auth change visible at merge time, the remaining D6 gap.

## History

| Date | Level | D1 | D2 | D3 | D4 | D5 | D6 | D7 | D8 | Note |
|------|-------|----|----|----|----|----|----|----|----|------|
| 2026-12-03 | L2 | 2 | 1 | 2 | 1 | 3 | 2 | 1 | 1 | Initial audit |
| 2026-12-03 | L2 | 2 | 1 | 2 | 1 | 3 | 2 | 1 | 1 | Re-run after rubric D4 change (writing agent checks its own change): scores unchanged, D4 stays 1; new gaps F-13, F-14 |
| 2026-12-03 | L2 | 2 | 1 | 2 | 1 | 3 | 2 | 1 | 1 | F-04 fixed (frontend strict, lint warnings fail CI); D2 stays 1 until F-03 |
| 2026-12-03 | L2 | 2 | 1 | 2 | 1 | 3 | 2 | 1 | 1 | F-08 fixed (`infra` is a required check); D6 stays 2 (F-09 open) |
| 2026-12-03 | L3 | 2 | 2 | 2 | 1 | 3 | 2 | 1 | 1 | F-03 fixed (Spotless light rules, Error Prone); D2 1→2, level L2→L3; new gap F-15 |
