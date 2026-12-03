# Forgejo: our own git server with CI (trial, 2026-12-03)

## What it is

Forgejo is a git server you host yourself — a small GitHub: repositories,
issues, pull requests, and **Forgejo Actions**, a CI system that reads
almost the same workflow files as GitHub Actions. The CI jobs themselves
run on a separate program, the **runner** (`forgejo-runner`), which takes
jobs from Forgejo and runs each one in a fresh Docker container.

## Why

GitHub Actions has been down for hours at a time. While it is down, no
pull request can be checked and nothing can ship. A forge and CI of our
own means a GitHub outage can no longer block shipping.

**Tonight GitHub stays the source of truth.** Forgejo holds a mirror that
copies GitHub every 10 minutes, plus one test repository that proves the
CI works. Nothing deploys from Forgejo; nothing in production depends on it.

## What runs where now

| Piece | Where | State |
|---|---|---|
| Forgejo 15.0.12 (LTS), SQLite database | server, `/opt/forgejo`, Docker project `forgejo`, volume `forgejo_data` | running, limited to 512 MB, port 3000 on `127.0.0.1` only — not reachable from the internet |
| Mirror `owner/activity-tracker` | server Forgejo | pulls `github.com/eugenlinde/activity-tracker` every 10 minutes |
| `owner/ci-proof` | server Forgejo | a copy of `main` plus `.forgejo/workflows/ci.yml`; its run 1 is the proof |
| Runner 13.2.2 + `link` | laptop, Docker project `forgejo-runner` (`infra/forgejo/compose.runner.yml`) | stopped after the proof; start it when needed (below) |
| Forgejo on the laptop | laptop, Docker project `forgejo` | the phase-1 trial; stopped, data kept |

The files: `infra/forgejo/compose.yml` (Forgejo; the same file on the
laptop and the server), `infra/forgejo/compose.runner.yml` (runner +
`link`), `infra/forgejo/runner.yml` (runner settings),
`infra/forgejo/ci.yml` (the CI workflow adapted for Forgejo).

**How the laptop runner reaches the server's Forgejo:** an SSH tunnel
makes the server's port 3000 appear as `localhost:3000` on the laptop.
The `link` container passes `forgejo:3000` inside Docker on to that
`localhost:3000`. The runner and every CI job container are on the same
Docker network, so for all of them Forgejo is `http://forgejo:3000` —
which is also the address Forgejo gives itself (`ROOT_URL`).

## Memory (measured with `docker stats` and `free -m`)

| What | Memory |
|---|---|
| Forgejo, idle | laptop 165–180 MB; server 109 MB at start, 114 MB with the mirror, 144 MB after serving a CI run |
| Runner, idle | 21–29 MB |
| CI `backend` job, peak | 2.4 GB job container (Gradle + tests) + 7 Testcontainers Postgres × ~45 MB + Ryuk 12 MB ≈ **2.75 GB** |
| CI `frontend` job, peak | 550–730 MB |
| Server "available" memory | before 1741 MB → Forgejo started 1647 → mirror 1601 → lowest during the CI run 1585 → after 1612 |

The CI peak (2.75 GB) is more than the server has available (about 1.6 GB
with prod and staging running). **That is why the runner is not on the
server**: a CI run there would push the kernel to kill processes, possibly
production's backend.

Durations on the laptop runner: `backend` 1 min 50 s (Gradle reported
"BUILD SUCCESSFUL in 1m 26s"), `frontend` 28 s.

## Prod health during the install

Every step was followed by: `https://tracker.eugen.ee/actuator/health`,
`docker ps`, `free -m`, `docker stats` on the server. Every check:
`{"status":"UP"}`, HTTP 200, all six tracker containers up with unchanged
uptimes (none restarted), prod `api` 998 MB throughout. The stop rule
(below 700 MB available, or health not UP → `docker compose down`) never
triggered.

## How to reach it

```bash
ssh -N -L 127.0.0.1:3000:127.0.0.1:3000 root@2.29.164.175
```

Then open <http://localhost:3000>. Forgejo's own links say
`http://forgejo:3000`; to make those work in the browser too, add the line
`127.0.0.1 forgejo` to `/etc/hosts`.

Sign in as `owner`. The password is on the server, readable only by root:

```bash
ssh root@2.29.164.175 cat /opt/forgejo/owner-password
```

New accounts cannot sign up; an account is made with
`docker compose exec -u git forgejo forgejo admin user create …` in
`/opt/forgejo`.

## How to run CI on it

1. Open the tunnel (above) and keep it open.
2. Start the runner on the laptop:

   ```bash
   docker compose -f infra/forgejo/compose.runner.yml up -d
   ```

3. Push to a repository on the server's Forgejo that has
   `.forgejo/workflows/ci.yml`. Runs show under the repository's
   "Actions" tab.

The runner is already registered with the server's Forgejo (the
registration lives in the laptop's Docker volume `forgejo-runner_runner`).
To register it again, e.g. against a new Forgejo:

```bash
SECRET=$(openssl rand -hex 20)
ssh root@2.29.164.175 "cd /opt/forgejo && docker compose exec -T -u git forgejo forgejo forgejo-cli actions register --secret $SECRET --name laptop"
docker compose -f infra/forgejo/compose.runner.yml up -d link
docker compose -f infra/forgejo/compose.runner.yml run --rm runner forgejo-runner create-runner-file --instance http://forgejo:3000 --secret "$SECRET" --name laptop --connect
```

## What changed in the CI workflow

`infra/forgejo/ci.yml` is `.github/workflows/ci.yml` cut down to what was
proven tonight:

- Only `backend` and `frontend`. Not ported yet: `infra` (needs
  `shellcheck` in the job image), `e2e` (Playwright and its browser
  dependencies), `images` and `deploy` (they belong to GitHub until
  Forgejo is the source of truth).
- `gradle/actions/setup-gradle` dropped (caching only), `--no-daemon`
  added. `actions/setup-node` dropped: the job image is already Node 22
  with Yarn. The test-report upload dropped.
- Two runner settings in `infra/forgejo/runner.yml` make Testcontainers
  work inside a job container: the job gets the host's Docker socket
  (`docker_host: automount`) and finds the Postgres containers it starts
  through `host.docker.internal`. Without them every database test
  failed (the first run, recorded).

The actions themselves (`actions/checkout`, `actions/setup-java`) are
downloaded from github.com (`DEFAULT_ACTIONS_URL`). During a GitHub
outage that download may fail — see next steps.

## What happens if it fails

- **Forgejo crashes:** Docker restarts it (`restart: unless-stopped`).
- **Forgejo uses too much memory:** it is held to 512 MB; the kernel
  kills Forgejo inside that limit, not production.
- **Forgejo is down or deleted:** nothing else notices. Production, staging,
  deploys and backups do not use it. GitHub has everything.
- **The tunnel or the laptop is off:** the runner cannot reach Forgejo
  and jobs wait in the queue.

## How to stop or remove it

```bash
ssh root@2.29.164.175 'cd /opt/forgejo && docker compose down'
```

stops it (data kept). To remove it completely, mirror and all:

```bash
ssh root@2.29.164.175 'cd /opt/forgejo && docker compose down -v && docker image rm codeberg.org/forgejo/forgejo:15.0.12 && rm -rf /opt/forgejo'
```

On the laptop:

```bash
docker compose -f infra/forgejo/compose.runner.yml down -v
```

```bash
docker compose -f infra/forgejo/compose.yml down -v
```

## Not in backups

The nightly backup (`infra/backup.sh`) covers the tracker's database and
media only. Forgejo's volume `forgejo_data` (11 MB tonight) is **not
backed up**. Today that loses nothing: GitHub has the code. It matters
the day Forgejo holds something GitHub does not.

## Next steps (none started)

1. **HTTPS and a name:** a subdomain (e.g. `git.eugen.ee`) and a block in
   the Caddyfile forwarding to Forgejo, so it works without a tunnel and
   from the phone. Touches DNS and prod's Caddy, so it is the developer's
   call.
2. **Backup:** add `forgejo_data` to the nightly backup, with one restore
   test.
3. **Where the runner lives.** CI needs about 2.75 GB at peak:
   - a bigger server (CPX32, 8 GB) — one box, more money each month;
   - a second small machine only for CI — keeps prod safe from CI, more
     money and one more thing to look after;
   - the laptop (as tonight) — free, but CI runs only while the laptop is
     on and the tunnel open.
4. **Fewer GitHub dependencies in CI:** copy the few actions used
   (`checkout`, `setup-java`) into Forgejo, so CI works while GitHub is
   down.
5. **Port the remaining jobs** (`infra`, `e2e`, then `images` and
   `deploy`).
6. **The factory:** its agents talk to GitHub (`gh`, labels, pull
   requests). A forge adapter would let them work against Forgejo's API,
   which is close to GitHub's.
7. **Tunnel user:** the tunnel uses `root` tonight; a separate user that
   may only forward port 3000 is safer.
8. **Which side is the source of truth** during an outage: a mirror is
   read-only. Shipping during an outage means pushing to Forgejo and later
   pushing back to GitHub — a decision for when steps 1–3 exist.
