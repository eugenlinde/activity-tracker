# Factory scripts

Bash scripts the GitHub workflows call. They decide; the agents only read and write text.

- Every script: `set -euo pipefail` (or `-uo` when it handles failures itself), input validated with a regex before use, no secret printed.
- Every rule has a test in `factory/test/*.sh` (stubs for `gh` in `factory/test/stubs/`). Run all five before pushing; CI job `infra` runs them and `shellcheck`.
- Workflows always run the scripts from `main`, never from the pull request.
- Agent text is data: it is parsed against a schema (`*-schema.json`) and never executed.
- A change here changes how the factory behaves: update the matching "Factory: ..." section of `docs/ARCHITECTURE.md` in the same pull request.
