# Frontend

React 19 + Vite + TypeScript (`strict`) + Ant Design, Yarn 1.x.

- Checks: `yarn lint` (oxlint, any warning fails), `yarn test` (Vitest, `src/` only), `yarn build` (includes `tsc`), `yarn e2e` (Playwright; needs the app running: `make dev` in the repository root).
- Logic (a calculation, a rule, a formatting) is a plain function under `src/lib/` with a `<name>.test.ts` beside it; components only show it. Components are not unit-tested (no DOM test library).
- Texts a user sees go through `t()` with keys in both languages (`docs/i18n.md`); Estonian is the default.
- Routes are constants in `src/lib/routes.ts`; API calls go through `src/api/client.ts`.
- A browser-level check of a user path belongs in `e2e/`; read-only against the demo, or signed in as the test account (`e2e/signIn.ts`) when it must write.
