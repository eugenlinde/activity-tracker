# AI Factory Audit

## Summary

- **Date:** 2026-12-03
- **Project:** activity-tracker (Spring Boot 4 / Java 26 / Gradle, React 19 + Vite + TypeScript, PostgreSQL + Liquibase, Bash factory scripts, GitHub Actions)
- **Autonomy level:** L5 — Unattended delivery; humans decide only at protected-area checkpoints and on what to build
- **Binding cap:** none
- **Next target:** none above L5; the open gaps below lift single dimensions from 2 to 3
- **Verdict:** Every level prerequisite holds by the rubric's rules, on thin evidence in two places: the agents' own check (D4) has one real run behind it (issue 175, pull request 177: CI green on the first attempt, review passed in round 1), and the weekly numbers (D7) and the lessons routine (D8) are one day old. What still holds agents back is polish, not plumbing: full code formatting, a contract test, replaying the golden tasks.

## Scores

| Dimension | Score | Evidence | Gaps |
|-----------|-------|----------|------|
| D1 Agent context & skills | 3 | `CLAUDE.md` (role, rules, "Commands", "Lessons"); `docs/ARCHITECTURE.md` updated in every change of 2026-12-03 (PRs 164–178); project skill `.claude/skills/factory-lead/SKILL.md`; scoped instructions `frontend/CLAUDE.md`, `factory/CLAUDE.md`; conventions repeated in the agents' prompts under `factory/`. Commands pass in CI. | — |
| D2 Guardrails | 2 | Backend: Spotless 8.11.0 light rules and Error Prone 2.53.0 inside `./gradlew build`. Frontend: TypeScript `strict`, `oxlint --deny-warnings`. Shell: `shellcheck` in required job `infra`. All run on every PR and, since F-13, by the writing agent before it commits (`factory-check`). Not 3: no full code style, no hook after each interactive edit, no custom lint rules from review comments. | F-15 |
| D3 Automated validation | 2 | Backend 841 tests (Testcontainers on `postgres:17-alpine`), frontend 339 Vitest tests, factory/infra script suites, and one browser test of the demo (`frontend/e2e/demo.spec.ts`, required CI job `e2e`, green on PRs 176–178 and `main`). Specs name the tests before implementation (`factory/spec/prompt.md`, `## Tests`). Not 3: no contract test between the frontend's API client and the backend; the browser test covers the demo's read path only. | F-16 |
| D4 Agent-runnable environment | 2 | `make dev` starts database, backend and frontend with the demo data (README; run 2026-12-03). The implementation and fix agents run `factory-check backend|frontend|e2e` on a fresh GitHub runner each (`.github/workflows/factory-agent.yml`); first real run, issue 175: `tools=Bash.5,...`, CI green on the first attempt, review passed in round 1. Not 3: the agent's look at the running app (`factory-check e2e`) has not yet been used on a real issue and attaches no screenshot. | F-18 |
| D5 Spec & triage | 3 | Unchanged: spec agent on every issue (questions / out of reach / spec with tests and "done when"), approval by label. On 2026-12-03 four issues (162, 167, 168, 175) went issue → spec → approved → PR without edits to the spec. | — |
| D6 Review gates & human checkpoints | 2 | Required checks `backend`, `frontend`, `infra`, `e2e`, strict, enforced for admins; review agent, gate and fix agent; staging per PR; label `protected-area` set after CI (`.github/workflows/protected.yml`); agents cannot touch dependencies, workflows, `infra/`, `factory/`. Not 3: PR evidence is CI and review text, no screenshot; since 2026-12-03 the developer has delegated approvals, protected areas included, to the project-lead session (`.claude/DECISIONS.md`) — a decision is still made by someone outside the writing agent, but not always by a human. | F-19 |
| D7 Measurement | 2 | `factory/stats.sh` and the weekly workflow "Factory numbers" (first run 2026-12-03, success): merged PRs, factory share (61% that week), open→merge time, fix rounds, estimated agent cost. The numbers were used once to decide (F-13: 10 of 33 factory PRs needed a fix round). Not 3: no cost per change, no revert rate, no regular review yet. | F-20 |
| D8 Self-improvement | 2 | Rule in `CLAUDE.md` ("Lessons"); `docs/agent-lessons.md` with five dated lessons and the rule each led to; history shows the prompt, rubric and tooling edits (Bearer wording, Vitest rule, agents' own check). `docs/golden-tasks.md` describes three replayable tasks. Not 3: the golden tasks have not been replayed; no change to the factory has been validated against them. | F-17 |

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
- **Status:** done (2026-12-03)
- **Resolution:** `.claude/skills/factory-lead/SKILL.md`; scoped instructions `frontend/CLAUDE.md`, `factory/CLAUDE.md`.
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
- **Status:** done (2026-12-03)
- **Resolution:** `frontend/e2e/demo.spec.ts`, `frontend/playwright.config.ts` (Playwright 1.65.1), CI job `e2e` (required check; images wait for it); PR 176.
- **Why it matters:** Unit and slice tests pass while the running app can still be broken end to end (routing, auth header, frontend↔API contract); today only the developer on staging finds that.
- **Fix idea:** One Playwright test (new dependency → developer's decision): log in to the demo account, add a workout, see it on the dashboard; run it in CI against the built images or against the PR's staging slot.

### F-06 – Pin the Testcontainers Postgres image to 17
- **Dimension:** D3
- **Impact:** low
- **Effort:** S
- **Status:** done (2026-12-03)
- **Resolution:** `TestcontainersConfiguration.java` uses `postgres:17-alpine`; built by the factory, issue 162, PR 169.
- **Why it matters:** Tests run on `postgres:latest` while prod runs 17; a new Postgres major can turn CI red for reasons unrelated to the change, and the fix agent will chase it.
- **Fix idea:** Use `postgres:17-alpine` in `TestcontainersConfiguration.java` (already in the ROADMAP backlog).

### F-07 – One command to run the app locally
- **Dimension:** D4
- **Impact:** medium
- **Effort:** M
- **Status:** done (2026-12-03)
- **Resolution:** `Makefile` (`make dev`, `make check`), `dev.sh`, README; PR 174. Run: health UP, frontend 200, demo login returns a token.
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
- **Status:** done (2026-12-03)
- **Resolution:** `docs/agent-lessons.md` (built by the factory, issue 167, PR 172) and the rule in `CLAUDE.md`, "Lessons".
- **Why it matters:** Prompt fixes after incidents happen, but only when someone remembers; the same agent mistake can return after a model change without anyone noticing it is a repeat.
- **Fix idea:** `docs/agent-lessons.md` (one line per mistake: date, issue/PR, what the agent did, which prompt/rubric/lint rule now prevents it) and a rule in `CLAUDE.md`: a mistake seen twice becomes a prompt, rubric or lint change that cites the lesson.

### F-12 – Golden tasks to rerun when prompts or the model change
- **Dimension:** D8
- **Impact:** low
- **Effort:** M
- **Status:** done (2026-12-03)
- **Resolution:** `docs/golden-tasks.md` (built by the factory, issue 168, PR 171). Not yet replayed: see F-17.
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
- **Status:** done (2026-12-03)
- **Resolution:** `factory/check.sh e2e`, agents may write `frontend/e2e/`, Chromium in the agent job; PR 178. Not yet used by an agent on a real issue: see F-18.
- **Why it matters:** Tests can pass while the screen or endpoint the issue asked for is still wrong; today only the developer on staging sees the change running.
- **Fix idea:** After F-13: the agent starts the app with the demo data (needs F-07), calls the changed endpoint or opens the page with a headless browser, and attaches the API response or a screenshot to the PR comment. A browser tool is a new dependency → developer's decision.

### F-15 – Full Java formatting once agents can run the formatter
- **Dimension:** D2
- **Impact:** low
- **Effort:** M
- **Status:** open
- **Why it matters:** The backend formatter checks only imports and whitespace, so code style still drifts between agent runs and review comments about layout cannot be turned into rules.
- **Fix idea:** After F-13: add `palantirJavaFormat()` to the Spotless block, reformat the codebase in one pull request, let the writing agents run `./gradlew spotlessApply` before committing; consider turning chosen Error Prone warnings into errors.

### F-16 – A contract test between the frontend's API client and the backend
- **Dimension:** D3
- **Impact:** low
- **Effort:** M
- **Status:** open
- **Why it matters:** An agent can change a response field on one side only; unit tests on both sides stay green and only the demo's read path is covered by the browser test.
- **Fix idea:** Extend `frontend/e2e/` with one test per main API area that reads through the real client against the demo account, or generate the frontend types from the backend's DTOs.

### F-17 – Replay the golden tasks once and after every prompt or model change
- **Dimension:** D8
- **Impact:** medium
- **Effort:** S
- **Status:** open
- **Why it matters:** The prompts changed three times on 2026-12-03 and were checked only by the next real issue.
- **Fix idea:** Open the three issues from `docs/golden-tasks.md`, compare with the expected outcomes, record the result in `docs/agent-lessons.md`; repeat before changing `FACTORY_MODEL_*` or a prompt.

### F-18 – See the agent's browser check work on a real issue, with a screenshot on the pull request
- **Dimension:** D4
- **Impact:** low
- **Effort:** M
- **Status:** open
- **Progress (2026-12-03):** issue 180 → pull request 181 (tab titles): the agent wrote a browser test under `frontend/e2e/` together with the change, made 3 Bash calls, CI `e2e` was green on the first attempt and the review passed in round 1. The run's summary counts tool calls but does not name which `factory-check` mode ran, and no screenshot is attached — that part stays open.
- **Why it matters:** `factory-check e2e` is wired but unproven under the agent; without a picture the merger still has to open staging to see a visual change.
- **Fix idea:** Send one small demo-page change through the factory and read the run's tool list; then have `factory/check.sh e2e` keep Playwright's screenshot and the report step attach it.

### F-19 – Write down which merges stay with the developer
- **Dimension:** D6
- **Impact:** medium
- **Effort:** S
- **Status:** open
- **Why it matters:** With approvals delegated to the project-lead session, nothing in the repository says which protected-area changes still wait for the developer in person.
- **Fix idea:** The developer's call: either keep the full delegation, or make `protected-area` pull requests wait for the developer (a `CODEOWNERS` line or a rule in `CLAUDE.md`).

### F-20 – Look at the numbers monthly; add reverts and cost per pull request
- **Dimension:** D7
- **Impact:** low
- **Effort:** S
- **Status:** open
- **Why it matters:** Numbers nobody reads change nothing; without reverts and cost per change a worse model or prompt shows up late.
- **Fix idea:** Add two rows to `factory/stats.sh` (reverted merges, cost per factory pull request) and a monthly note in `.claude/NOTES.md` with one decision taken from the table.

## Next steps

1. F-17 – Cheapest proof that today's prompt changes did not make the agents worse; turns the golden tasks from a document into a habit.
2. F-19 – The developer's decision on how far the delegation of approvals goes; the only gap about who decides.
3. F-18 – Proves the last unverified piece built today.

## History

| Date | Level | D1 | D2 | D3 | D4 | D5 | D6 | D7 | D8 | Note |
|------|-------|----|----|----|----|----|----|----|----|------|
| 2026-12-03 | L2 | 2 | 1 | 2 | 1 | 3 | 2 | 1 | 1 | Initial audit |
| 2026-12-03 | L2 | 2 | 1 | 2 | 1 | 3 | 2 | 1 | 1 | Re-run after rubric D4 change (writing agent checks its own change): scores unchanged, D4 stays 1; new gaps F-13, F-14 |
| 2026-12-03 | L2 | 2 | 1 | 2 | 1 | 3 | 2 | 1 | 1 | F-04 fixed (frontend strict, lint warnings fail CI); D2 stays 1 until F-03 |
| 2026-12-03 | L2 | 2 | 1 | 2 | 1 | 3 | 2 | 1 | 1 | F-08 fixed (`infra` is a required check); D6 stays 2 (F-09 open) |
| 2026-12-03 | L3 | 2 | 2 | 2 | 1 | 3 | 2 | 1 | 1 | F-03 fixed (Spotless light rules, Error Prone); D2 1→2, level L2→L3; new gap F-15 |
| 2026-12-03 | L5 | 3 | 2 | 2 | 2 | 3 | 2 | 2 | 2 | Re-audit after F-01, F-02, F-05–F-07, F-09–F-14 fixed (six by hand, three built by the factory): D1 2→3, D4 1→2, D7 1→2, D8 1→2; L3→L5 by the cap rules, on one day of evidence for D4, D7, D8; new gaps F-16–F-20 |
| 2026-12-03 | L5 | 3 | 2 | 2 | 2 | 3 | 2 | 2 | 2 | Evidence added, no score change: factory PRs 177 (bug fix) and 181 (visible change with its own browser test) both green on the first CI run and passed review in round 1; "Protected areas" runs after CI (first run: success) |
