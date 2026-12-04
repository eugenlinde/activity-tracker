# Agent lessons

This file is the factory's memory of agent mistakes: one short entry per lesson, oldest first, new ones added at the end. Each entry gives the date, the issue or pull request, what the agent did wrong, and which prompt, rubric or lint rule now prevents it. The rule: a mistake seen twice becomes a prompt, rubric or lint change, and the entry names that change.

## 2026-11-27 — issue 66: a hand-made workaround instead of "out of reach"

- **Agent:** spec agent.
- **What went wrong:** the request (reading Garmin .FIT files) needed a library the implementation agent may not add. Instead of answering out-of-reach, the agent wrote a spec with a hand-made reader and did not say so.
- **Prevented by:** `factory/spec/prompt.md`, sections "What you assumed" and "Workarounds" (issue 68): every unstated product decision is listed, and a spec with a workaround or with more than 3 assumptions waits for the developer's confirmation.

## 2026-11-27 — pull requests 81 and 83: "no test" on a change that could not have one

- **Agent:** review agent.
- **What went wrong:** it raised "no automated test" as major on frontend changes while the frontend had no test runner and the agent may not add one. The fix agent committed nothing and the pull request got `needs-human`. Seen twice.
- **Prevented by:** Vitest, run by CI (the developer's decision, 2026-11-27); `factory/review/rubric.md`, row `no-test` (frontend: new logic needs a Vitest test, a component's markup needs none); `factory/implement/prompt.md`, `factory/fix/prompt.md` and `factory/spec/prompt.md` say that frontend logic goes into a plain function under `frontend/src/lib/` with a test beside it.

## 2026-11-27 — issue 89 (pull request 90): text dropped by GitHub's runner as a secret

- **Agent:** spec agent; the same text also reaches the implementation, fix and review agents.
- **What went wrong:** the spec showed the `Authorization` header with the scheme word `Bearer` and a value after it. GitHub's runner takes that for a secret and drops the whole job output: the spec agent's reply was lost twice, and a hand-written spec was lost once on its way to the implementation agent (pull request 90 closed empty).
- **Prevented by:** `factory/spec/prompt.md` and `factory/review/prompt.md` forbid the wording ("the token in the `Authorization` header" instead); the spec job prints its reply into the log so a dropped one can be read there.
- **Still open:** an issue whose own text has that wording is still dropped on its way to the implementation agent, and no comment says so (`docs/ARCHITECTURE.md`, spec agent, "Known gaps").

## 2026-12-02 — issue 153, pull request 155: files emptied instead of deleted

- **Agent:** implementation agent.
- **What went wrong:** the change needed files removed. The agent cannot delete files, so it emptied seven of them; the builder deleted them by hand in a commit on the branch.
- **Prevented by:** nothing new yet (seen once). `factory/implement/prompt.md` and `factory/fix/prompt.md` say the agent cannot delete or rename files, and `factory/spec/prompt.md` tells the spec agent the same; none of them says what to do when a spec needs a file gone.

## 2026-12-02 — issue 159, pull request 160: a compile error only CI caught

- **Agent:** implementation agent.
- **What went wrong:** a test it wrote did not compile. CI went red and the fix agent repaired it in round 2, at the cost of one full CI and fix round.
- **Prevented by:** nothing new yet (seen once). `factory/implement/prompt.md`, step 4, already asks the agent to read every changed file once more against what it uses before committing. The agents cannot run the build themselves: open gap F-13 in `docs/factory-audit.md`.

## 2026-12-03 — no agent was told to write a browser test for a visible change

- **Agent:** spec, implementation, fix and review agents.
- **What went wrong:** nothing yet; found by reading the prompts. The writing agents added a browser test only "when the spec asks", the spec agent was never told to ask, and the review did not look for one. Both browser tests so far (pull requests 181, 188) were asked for in the issue by hand.
- **Prevented by:** `factory/spec/prompt.md` ("Tests" names a browser test for a change on the demo pages), `factory/implement/prompt.md` and `factory/fix/prompt.md` (add it whether or not the spec names one), `factory/review/rubric.md`, row `no-test`. Golden task 1 in `docs/golden-tasks.md` now expects the browser test.
- 2026-12-04, project lead: merged #208 without reading the review agent's comment, which had a real major finding (`make check` broken). Change: the factory-lead skill's merge step now says the review comment is read on hand-written pull requests too, and every critical or major finding is settled before merging; its list of required checks is updated.
