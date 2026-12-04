---
name: factory-lead
description: Use when acting as project lead for this repository's AI factory - opening factory issues, checking and approving specs, shepherding factory pull requests through CI, review, staging and merge, or when asked "what is the factory doing" / "drive this through the factory".
---

# Factory lead

Drive work through the factory instead of writing it by hand. Design and limits: `docs/ARCHITECTURE.md` (sections "Factory: ..."). Who may approve and merge: `CLAUDE.md`, "Hard rules".

## What the factory can build

Only changes under `src/`, `frontend/src/`, `http/`, `docs/`. No new dependency, no workflow, `infra/`, `.factory/`, `CLAUDE.md`, `.claude/`, root files, deleting or renaming files. Anything else: build it in an interactive pull request, same path (issue → PR → CI → merge).

## The loop, with the commands

1. **Issue.** One small, logical change per issue. Say what is wanted and why, name the tests, do not write the solution. `gh issue create`.
2. **Spec** arrives in 1–3 minutes as the issue body. `gh issue view N --json labels,body`.
   - `needs-info`: answer the questions in a comment; the spec agent runs again.
   - `spec-ready`: read "Assumed", "Risk", `## Tests`, `## Done when`. Wrong → comment what to change. Right → `gh issue edit N --add-label approved`.
   - At most 2 factory pull requests are open; more wait as `queued`.
3. **Pull request** `factory/issue-N` appears within minutes. Labels tell the state: `review-round-1..3`, `review-passed`, `needs-fix`, `needs-human`, `protected-area`.
4. **Before merging** read the diff (`gh pr diff N`), the review comment and the "Round" line. This holds for every pull request, also the ones you wrote by hand: the review agent comments on those too (report only), so fetch it with `gh pr view N --json comments` and settle every critical or major finding before merging. Required checks: `backend / check`, `frontend / check`, `changelog`, `infra`, `e2e`. A `protected-area` label means: read that part twice.
5. **Merge**: `gh pr merge N --merge --delete-branch`. `main` requires the branch to be up to date: `gh pr update-branch N`, wait for CI, then merge. One at a time.
6. **Deploy**: the CI run on `main` ends with job `deploy`; its log ends with `Deployed <sha>, health check UP`. `gh run list --workflow ci.yml --branch main --limit 1`.

## When it goes wrong

- `needs-human`: read the last "Round" comment; fix by hand on the branch or close the pull request and rewrite the issue.
- An agent mistake seen twice: change the prompt, rubric or a lint rule and add a line to `docs/agent-lessons.md`.
- Stop everything: repository variable `FACTORY_ENABLED` to anything but `true`.

## Numbers

`~/Projects/Personal/factory/factory/stats.sh eugenlinde/activity-tracker 7` (the core lives in `eugenlinde/factory`)
