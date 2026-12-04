# Activity Tracker

A personal fitness tracker — and an experiment in building software with an
**AI software factory**: issues and production errors go in, tested changes
come out, and a human steps in only at the approval points.

The first phases of the app (auth, activities, sharing, media) were written
by hand in Spring while learning it. Since November 2026 the application and its
infrastructure are written by AI agents; the developer owns the factory,
decides what gets built, and approves what ships. In December 2026 the
agents rewrote the backend in Go (same database, same API, about 20 MB
of memory instead of about 960 MB), and Spring was removed.

## Status

Running in production. The factory loop works end to end: an issue gets
a spec from an agent, an approved spec becomes a pull request, CI and a
review agent check it, it is put on staging, and a merge deploys it.
The current state is always in [`.claude/ROADMAP.md`](.claude/ROADMAP.md);
how close the factory is to running on its own is scored in
[`docs/factory-audit.md`](docs/factory-audit.md).

## How the factory is meant to work

1. An issue is opened.
2. A triage agent labels it; a spec agent writes a short spec.
3. The developer approves the spec.
4. An implementation agent opens a pull request; CI and a review agent
   check it.
5. The change is deployed to staging; the developer tests and merges.
6. Merge deploys to production; production errors become new issues.

Only the owner can trigger agents. Nothing reaches production without a
human approval.

## Where to look

| | |
|---|---|
| [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) | What runs where today, and how a change flows |
| [`docs/superpowers/specs/`](docs/superpowers/specs/) | The design behind the factory |
| [`.claude/ROADMAP.md`](.claude/ROADMAP.md) | Phases and product backlog |
| [`.claude/DECISIONS.md`](.claude/DECISIONS.md) | Decision log with reasoning, including the hand-written phase |
| [`CLAUDE.md`](CLAUDE.md) | Operating instructions for the agents |
| [`docs/design/prototype/`](docs/design/prototype/) | Design prototype the product is built towards (sample data is fictional) |

## Stack

Go (`net/http`, `pgx`, plain SQL) · PostgreSQL 17 + Liquibase · React 19 +
Vite + TypeScript + Ant Design · JWT auth · GitHub Actions.

## Running locally

Requires Docker, Go (the version in `backend-go/go.mod`), Node 22 and Yarn 1.x.

```bash
make dev
```

That starts the database (Docker), applies the Liquibase changelog in
`db/changelog/` with the migrate image, the backend on port 8080 with a
throwaway signing secret, and the frontend on http://localhost:5173. The
demo account with made-up data is there at once: open `/demo`. The CSV
import needs real `OPENROUTER_API_KEY`, `OPENROUTER_BASE_URL` and
`OPENROUTER_MODEL` in the environment; everything else works without.

All checks, as CI runs them:

```bash
make check
```

## License

[MIT](LICENSE)
