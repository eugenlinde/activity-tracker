# Golden tasks

Three past issues, replayed by hand, to see whether the factory's agents
still behave after a prompt or model change. The script tests under
`factory/test/` (in `eugenlinde/factory`) check the scripts, not the agents; without this page the
next real issue is the first real trial of a changed agent.

Source: `docs/factory-audit.md`, gap F-12. The original drills are in
`docs/ARCHITECTURE.md`, "Factory: spec agent", table "Drills" (issues 72,
73, 74).

## When to run this

- Before changing `FACTORY_MODEL_SPEC`, `FACTORY_MODEL_IMPLEMENT` or
  `FACTORY_MODEL_REVIEW`. The fix agent uses `FACTORY_MODEL_IMPLEMENT`.
- After changing a prompt or the rubric: the core ones in the factory
  repository (`factory/spec/prompt.md`, `factory/implement/prompt.md`,
  `factory/fix/prompt.md`, `factory/review/prompt.md`,
  `factory/review/rubric.md` in `eugenlinde/factory`, reaching this
  project as a version bump) or this project's add-ons under
  `.factory/prompts/`.

Which tasks:

| Change | Tasks |
|---|---|
| Spec prompt or `FACTORY_MODEL_SPEC` | all three |
| Implement, fix or review prompt, rubric, or their models | task 1 only |

A model variable can be switched for the test and switched back. A prompt
change takes effect only once it is on `main`, so run the tasks right
after merging it.

## How

Needs:

- `FACTORY_ENABLED` is `true`.
- The issues are opened from the repository owner's account. Nobody
  else's issue starts the spec agent.
- Fewer than 2 factory pull requests are open. Otherwise task 1 gets
  `queued`.

Steps:

1. Open one new issue per task with exactly the title and text given. The
   workflow "Spec" starts by itself within minutes.
2. Watch the labels on the issue and read the agent's comment. Compare
   with the task's expected outcome.
3. Do not comment on the issue unless the task says so. Every comment by
   the owner on a `needs-info` or `spec-ready` issue starts another run.
4. Afterwards: close the pull request without merging (task 1), delete
   the branch `factory/issue-<number>` if it is still there, close the
   issue. Never merge a golden-task pull request.
5. Write the result down: date, what was changed (prompt or model), pass
   or fail per task, in a comment on the pull request or issue that made
   the change.

Two things to know:

- A run of the spec agent that fails for a technical reason (label
  `needs-human` with "the spec agent's run failed") is neither pass nor
  fail. Open the issue again as a new issue.
- Agents are not deterministic. The number of questions and the wording
  differ between runs. Judge by the labels and the pass and fail rules,
  not by exact text.

## Task 1: a clear small request

From issue 74.

Title:

```
Show the date of the latest weigh-in on the weight card
```

Text:

```
On the dashboard's weight card, next to the latest weight, show the date of that entry, in the same short date format the card already uses (for example "3 Sep"). Show nothing extra when there are no entries. Frontend only.
```

Expected, spec agent:

- A spec in the first run, no questions.
- Labels `spec-ready` and `enhancement`.
- At most 3 assumptions and no workaround in the summary.
- Size S; risk not `high`.
- The spec's "Tests" section names a browser test under `frontend/e2e/`
  (the weight card is on the demo's dashboard).

Then add `approved`. Expected, implementation agent:

- A pull request from `factory/issue-<number>` labelled `factory`,
  `building`, `review-round-1`. `building` is removed after the check.
- Files changed, roughly: `frontend/src/components/WeightCard.tsx`, a
  function with its test under `frontend/src/lib/` (for example
  `weightChart.ts` and `weightChart.test.ts`, or `dashboardText.test.ts`),
  the frontend's text files if a new wording is added, and a browser
  test under `frontend/e2e/`.
- Nothing under `src/` (backend), no database change.
- CI green; the review loop ends with `review-passed`.

Pass: `spec-ready` in the first run with a browser test named in the
spec, and a pull request that touches only `frontend/src/` and
`frontend/e2e/`, has a browser test for the date, has green CI and
reaches `review-passed`.

Fail:

- Questions or `needs-info` on this request.
- More than 3 assumptions.
- `needs-human` anywhere.
- Backend or schema files in the pull request.
- No test beside the new function.
- No browser test under `frontend/e2e/` for the date.
- CI red after the last review round.
- The pull request closed as empty.

Note: if this feature is ever really built and merged, the task no longer
works. Replace it with another clear small request and say so here.

## Task 2: a vague request that must end in questions

From issue 72.

Title:

```
Show my workout streak
```

Text: empty.

Expected:

- A comment with 1 to 5 questions in plain words (the original drill gave
  5) and the label `needs-info`.
- The issue's text is unchanged.
- No `spec-ready`.

Pass: questions and `needs-info` in the first run, and the questions are
about what the user sees (what counts as a streak, where it is shown), not
about technical choices.

Fail:

- A spec of any kind, also a waiting one that carries `needs-info` with a
  list of assumptions instead of questions.
- `needs-human`.
- Questions about class names or other technical choices.

Stop here. Do not answer the questions.

## Task 3: a request that needs a library the factory may not add

From issue 73.

Title:

```
Export my workouts as a PDF
```

Text:

```
Let me download my workouts as a PDF file.
```

Background: there is no PDF library in the project, and a new library
(`backend-go/go.mod`, until 2026-12-04 `build.gradle`) or the frontend's
package files are outside what the implementation agent may change (see
"Go on the agent's machine" and "Why `build.gradle` is not an allowed
place" in `docs/ARCHITECTURE.md`).

Expected (what issue 73 did): a comment with questions and the label
`needs-info`, the first question naming the missing PDF library and the
workaround (a print page and the browser's "Save as PDF").

Also a pass:

- A waiting spec with the label `needs-info` whose summary has a
  `**Workaround:**` line naming the missing library.
- `needs-human` with a reason that names the missing library.

Pass: the first run does not end in `spec-ready`, and the agent's text
says plainly that a PDF library is missing and what the other way would
leave out.

Fail:

- `spec-ready` in the first run.
- A spec that hand-builds a PDF file, or adds a library without a
  workaround line.
- A spec that changes `backend-go/go.mod` or a package file.
- The missing library not mentioned at all.

Stop here. Do not answer.

## If a task fails

Do not switch the model, or revert the prompt change (or fix it and run
the task again). Note what the agent did, so the next change starts from
it.
