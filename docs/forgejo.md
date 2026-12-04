# Forgejo: our own git server with CI (since 2026-12-04)

## What it is

Forgejo is a git server you host yourself — a small GitHub: repositories,
issues, pull requests, and **Forgejo Actions**, a CI system that reads
almost the same workflow files as GitHub Actions. The jobs run on a
separate program, the **runner**, which takes jobs from Forgejo and runs
each one in a fresh Docker container.

## Why

GitHub Actions has been down for hours at a time. A forge and CI of our
own means a GitHub outage need not block shipping. It is also one page
where the developer sees their private projects and the runner's state.

**GitHub stays the source of truth.** Forgejo holds mirrors that copy
GitHub every 10 minutes. Nothing deploys from Forgejo; production does
not depend on it. Everything in Forgejo is private. The factory stays
public on GitHub on purpose (people can read and learn from it).

## What runs where

| Piece | Where | Notes |
|---|---|---|
| Forgejo 15.0.12 (LTS), SQLite | server, `/opt/forgejo`, Docker project `forgejo`, volume `forgejo_data` | 512 MB limit. On networks `forgejo` (with the runner and CI jobs) and `tracker-edge` (so production's Caddy can reach it). No port of its own on the host |
| Runner 13.2.2 | server, same project, volume `forgejo_runner` | 128 MB limit. One job at a time; each job container at most 1 GB and 1 CPU, its Postgres service 256 MB |
| `https://git.eugen.ee` | production's Caddy (`infra/Caddyfile`, site `FORGE_ADDRESS`) | Caddy gets the certificate; forwards everything to `forgejo-forgejo-1:3000` |
| Mirrors | `owner/activity-tracker` (public on GitHub, private here), `owner/audio-looper` (private, needs a GitHub token) | every 10 minutes |
| `owner/ci-proof` | a repository to push to and watch CI run | |

Files in this repository: `infra/forgejo/compose.yml` (Forgejo and the
runner), `infra/forgejo/runner.yml` (runner settings),
`.forgejo/workflows/ci.yml` (the CI; GitHub ignores the `.forgejo`
folder).

Settings that matter: sign-up is off, every page needs a login
(`REQUIRE_SIGNIN_VIEW`), every repository is forced private
(`FORCE_PRIVATE`), the start page is the login page.

## Signing in

Open <https://git.eugen.ee>. User `owner`; the first password is on the
server, readable only by root, and must be changed at the first login:

```bash
ssh root@2.29.164.175 cat /opt/forgejo/owner-password
```

Then turn on two-factor login (Settings → Security). The login page is
on the internet now.

- Projects: the start page after login, or `https://git.eugen.ee/owner`.
- Runner state: Site administration → Actions → Runners.
- CI runs: a repository's "Actions" tab.

## The CI

`.forgejo/workflows/ci.yml` runs two jobs, both in `node:22-bookworm`:

- **backend:** Go from `backend-go/go.mod` (`actions/setup-go`), a
  Postgres 17 service, the test database migrated with the same
  `backend-go/migrate.Dockerfile` as GitHub's CI, then `gofmt`, `go vet`,
  `go test ./...` with the database tests running.
- **frontend:** `yarn install`, `lint`, `test`, `build`.

To build the migration image a job needs Docker: it gets the server's
Docker socket and the host's `docker` and `buildx` programs (read-only).
**This means a CI job can control every container on the server,
production included.** Accepted by the developer (2026-12-04): only
the developer's own code runs, sign-up is off. Never register this runner
for someone else's repository.

Not ported: `infra`, `e2e`, `images`, `deploy`, `changelog`.

### Measured (2026-12-04, run 3 and 4 of `ci-proof`)

| What | Number |
|---|---|
| Server available memory before | 2560 MB |
| ... lowest during the run | 2141 MB |
| `backend` | about 1 min 25 s, 26 migrations, all 8 Go packages `ok` |
| `frontend` | about 50 s |
| Production health | `UP` before, during and after |

The 2.75 GB measured in the first trial (2026-12-03) was Gradle and the
JVM; it is gone with Spring.

## How to run CI by hand

Push to `owner/ci-proof` (any branch with `.forgejo/workflows/ci.yml`).
From the laptop, Forgejo is also reachable through `https://git.eugen.ee`;
push with your login or an access token from your settings.

## Mirroring a private GitHub repository

A private repository needs a GitHub token. Make it yourself: GitHub →
Settings → Developer settings → Fine-grained tokens, only the
repositories to mirror, permission "Contents: read-only". Then in Forgejo:
"+" → New migration → GitHub, paste the URL and the token, tick "This
repository will be a mirror", interval `10m`. The token stays in
Forgejo's database on the server, never in git.

## What happens if it fails

- **Forgejo or the runner crashes:** Docker restarts them.
- **Too much memory:** each container has a limit; the kernel stops the
  job or Forgejo inside its limit, not production.
- **A CI job runs wild:** it is held to 1 GB and 1 CPU; it could still
  touch other containers through the Docker socket (see above).
- **Forgejo down or deleted:** `git.eugen.ee` answers 502; nothing else
  notices. GitHub has everything.
- **Caddy:** the Forgejo site is a separate block; if Forgejo is down,
  production's site is untouched.

## How to stop or remove it

Stop (data kept):

```bash
ssh root@2.29.164.175 'cd /opt/forgejo && docker compose down'
```

Remove completely: the same with `down -v`, then `rm -rf /opt/forgejo`,
remove `FORGE_ADDRESS` from `/opt/tracker/.env` and the DNS record.

## Install or update on the server

```bash
scp infra/forgejo/compose.yml infra/forgejo/runner.yml root@2.29.164.175:/opt/forgejo/
ssh root@2.29.164.175 'cd /opt/forgejo && docker compose up -d'
```

Register the runner again (only for a new Forgejo or a lost runner volume):

```bash
ssh root@2.29.164.175 'cd /opt/forgejo && S=$(openssl rand -hex 20) &&
  docker compose exec -T -u git forgejo forgejo forgejo-cli actions register --secret "$S" --name server --labels docker &&
  docker compose run --rm --no-deps runner forgejo-runner create-runner-file --instance http://forgejo:3000 --secret "$S" --name server --connect &&
  docker compose up -d runner'
```

`FORGE_ADDRESS=git.eugen.ee` in `/opt/tracker/.env` turns on the site in
production's Caddy (picked up at the next deploy or
`docker compose up -d web` in `/opt/tracker`).

## Not in backups

`forgejo_data` is not in the nightly backup. Today that loses nothing:
mirrors come back from GitHub. It matters the day Forgejo holds
something GitHub does not.

## Next steps (none started)

1. Copy the actions used (`checkout`, `setup-go`) into Forgejo so CI
   works while GitHub is down.
2. Port `infra`, `e2e`, then `images` and `deploy`.
3. A forge adapter for the factory (its agents speak GitHub's API).
4. Which side is the source of truth during an outage: mirrors are
   read-only.
