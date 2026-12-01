---
id: verification
name: Verification before done
description: Nothing is done on a claim - a quick check per slice, then build, race tests, formatting, linters, and governance green on the release candidate with 0 findings, all seen this session; every behavior change proven by a failing-then-passing test; failures and skips reported faithfully, never rounded up to done.
tags:
    - process
    - verification
---

# Verification before done

> Nothing is done on a claim; you have seen the output this session, not assumed it. Done per slice
> means a quick check (build, vet, the touched packages' tests) plus one review. Done for a release
> means the full battery - build, race tests, formatting, linters, governance - once on the release
> candidate.

Applies to: finishing any change, before reporting it done.

{{define "when"}}
- About to report a task complete.
- Claiming something is fixed, passing, or working.
- Finishing a bug fix or a behavior change.
- Cutting the release candidate.
{{end}}

{{define "must"}}
1. Report only verified state. Never say "done", "fixed", "passing", or "should work" without having
   run the check and read its output this session; if you did not run it, say so.
2. Per slice, run only a quick check - the build, vet, and the tests of the packages you touched -
   and get one review. Run the full definition-of-done gate (the whole test suite, static analysis,
   lint and, where a governance pipeline exists, governance) once, on the release candidate, and
   treat any error-severity finding as a blocker. After integrating slices, re-run the snapshot,
   golden and api-surface tests on the integrated tree.
3. Prove behavior changes with a test that fails against the old code; a green suite that never
   touched the change proves nothing. Run that test against the code without the fix first and keep
   the literal failure output verbatim before touching the fix. Anchoring the test to the actual,
   observed wrong behaviour - not the behaviour you expect it to have - is what stops a different
   failure (a container dying, a stale base, a flaky dependency) from disguising itself as the wrong
   expectation and getting "fixed" by loosening the assert.
4. Report faithfully: state failures with their output, state which steps were skipped and why, and
   never round a partial result up to success.
5. Re-verify after the final edit - the full gate must pass on the exact release-candidate tree.
6. Fold every fix the release-candidate gate demands into the commit it belongs to (see
   `[[git-history]]`), so each commit is born correct; do not append a fix-up commit.
7. An owner-declared hotfix ships first and is verified after; say so in the report, and record the
   skipped verification as debt to be paid on the release candidate.
8. The final tree has 0 findings, warnings and infos included. Never allowlist a finding to reach
   zero.
9. Verify a UI change with a screenshot placed next to the reference it must match.
10. A browser suite fails fast when `browser.version()` starts with `HeadlessChrome`, and launches
    the browser with `--headless=new --hide-scrollbars`: the old headless mode renders differently
    from a real browser, so a screenshot taken in it proves nothing.
11. A TypeScript or JavaScript test that pins the clock imports the pinning module first: ES
    modules evaluate in import order, so a module that reads the clock at load time and is imported
    before the pin keeps the real time. Dart does not need this; its top-level values initialise on
    first use.
{{end}}

{{define "examples"}}
Clause 10 - the suite checks the browser it launched.

```ts
// bad: the suite never looks at which browser mode it got
const browser = await chromium.launch({ headless: true });
```

```ts
// good: the new headless mode, and a fast failure on the old one
const browser = await chromium.launch({ args: ["--headless=new", "--hide-scrollbars"] });
if (browser.version().startsWith("HeadlessChrome")) {
  throw new Error("old headless mode: screenshots would not match a real browser");
}
```

Clause 11 - the clock pin comes first.

```ts
// bad: stamp.ts reads Date.now() at load, before the pin runs
import { createdAt } from "../src/stamp";
import "./support/pin-clock";
```

```ts
// good: the pin evaluates before any module that reads the clock
import "./support/pin-clock";
import { createdAt } from "../src/stamp";
```
{{end}}

{{define "forbidden"}}
- Claiming "done" / "fixed" / "passing" without having run the check this session.
- Committing while the build or the touched packages' tests are red, or reporting complete while any
  gate is red on the release candidate.
- Allowlisting or downgrading a warning or info to reach 0 findings.
- Calling a UI change verified without a screenshot beside the reference.
- A TypeScript or JavaScript clock-pinning import placed after a module that reads the clock at
  load time.
- Declaring a bug fixed with no test that reproduces it.
- Adjusting a test's expectation to match an unexplained failure instead of capturing that failure
  verbatim first and investigating it.
- Verifying an earlier state and then editing again without re-running the gate.
- Running the full battery on every slice, or a second review round on a slice whose quick check and
  review came back clean.
- A browser suite that runs on a browser whose version starts with `HeadlessChrome`.
{{end}}

{{define "validation"}}
- [ ] Each slice had its quick check (build, vet, touched tests) and one review.
- [ ] The full test suite, lint/static analysis and governance ran once on the release candidate and
  were read this session; the final tree has 0 findings including warnings and infos.
- [ ] Gate fixes were folded into the commits they belong to.
- [ ] An owner-declared hotfix says so in the report, with the skipped verification recorded as debt.
- [ ] A UI change has a screenshot beside the reference it must match.
- [ ] Every behavior change is covered by a test that failed against the old code, with that literal
  failure captured before the fix.
- [ ] The report matches reality: failures and skips stated, nothing rounded up.
{{end}}
