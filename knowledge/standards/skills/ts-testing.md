---
id: ts-testing
name: TypeScript testing
---

Governs how TypeScript, JavaScript and Svelte tests are written: one `foo.test.ts` beside each
`foo.ts`; table-driven cases named `testCases`/`testCase` (never `tt`); every failure kind covered
and asserted whole; fake timers (the page clock in a browser suite) instead of a real wait; real-database
repository tests; and proof that a shutdown releases every timer and listener. Reach for it
whenever a `.test.ts` is touched, including a first test for a source file that has none. It is the
direct TypeScript analogue of this repo's `integration-tests`.

The rules below are the composed ts-testing rule.
