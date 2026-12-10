---
family: verification
languages: [any]
---

# Verification before done family

## Applies to

Applies to: finishing any change, before reporting it done.

## Clauses

### report-verified-state

Report only verified state. Never say "done", "fixed", "passing", or "should work" without having
run the check and read its output this session; if you did not run it, say so.

- Forbidden: Claiming "done" / "fixed" / "passing" without having run the check this session.

### quick-check-per-slice

Per slice, run only a quick check - the build, vet, and the tests of the packages you touched -
and get one review. Run the full definition-of-done gate (the whole test suite, static analysis,
lint and, where a governance pipeline exists, governance) once, on the release candidate, and
treat any error-severity finding as a blocker. After integrating slices, re-run the snapshot,
golden and api-surface tests on the integrated tree.

- Forbidden: Committing while the build or the touched packages' tests are red, or reporting complete while any
  gate is red on the release candidate.

- Forbidden: Running the full battery on every slice, or a second review round on a slice whose quick check and
  review came back clean.

- Check: Each slice had its quick check (build, vet, touched tests) and one review.

- Check: The full test suite, lint/static analysis and governance ran once on the release candidate and
  were read this session; the final tree has 0 findings including warnings and infos.

### prove-behavior-changes

Prove behavior changes with a test that fails against the old code; a green suite that never
touched the change proves nothing. Run that test against the code without the fix first and keep
the literal failure output verbatim before touching the fix. Anchoring the test to the actual,
observed wrong behaviour - not the behaviour you expect it to have - is what stops a different
failure (a container dying, a stale base, a flaky dependency) from disguising itself as the wrong
expectation and getting "fixed" by loosening the assert.

- Forbidden: Declaring a bug fixed with no test that reproduces it.

- Forbidden: Adjusting a test's expectation to match an unexplained failure instead of capturing that failure
  verbatim first and investigating it.

- Check: Every behavior change is covered by a test that failed against the old code, with that literal
  failure captured before the fix.

### report-faithfully

Report faithfully: state failures with their output, state which steps were skipped and why, and
never round a partial result up to success.

- Check: The report matches reality: failures and skips stated, nothing rounded up.

### re-verify-after-last-edit

Re-verify after the final edit - the full gate must pass on the exact release-candidate tree.

- Forbidden: Verifying an earlier state and then editing again without re-running the gate.

### fold-gate-fixes

Fold every fix the release-candidate gate demands into the commit it belongs to (see
`[[git-history]]`), so each commit is born correct; do not append a fix-up commit.

- Check: Gate fixes were folded into the commits they belong to.

### owner-declared-hotfix

An owner-declared hotfix ships first and is verified after; say so in the report, and record the
skipped verification as debt to be paid on the release candidate.

- Check: An owner-declared hotfix says so in the report, with the skipped verification recorded as debt.

### final-tree-zero-findings

The final tree has 0 findings, warnings and infos included. Never allowlist a finding to reach
zero.

- Forbidden: Allowlisting or downgrading a warning or info to reach 0 findings.

### screenshot-for-ui

Verify a UI change with a screenshot placed next to the reference it must match.

- Forbidden: Calling a UI change verified without a screenshot beside the reference.

- Check: A UI change has a screenshot beside the reference it must match.

### browser-suite-new-headless

A browser suite fails fast when `browser.version()` starts with `HeadlessChrome`, and launches
 the browser with `--headless=new --hide-scrollbars`: the old headless mode renders differently
 from a real browser, so a screenshot taken in it proves nothing.

- Forbidden: A browser suite that runs on a browser whose version starts with `HeadlessChrome`.

### pin-clock-first

A TypeScript or JavaScript test that pins the clock imports the pinning module first: ES
 modules evaluate in import order, so a module that reads the clock at load time and is imported
 before the pin keeps the real time. Dart does not need this; its top-level values initialise on
 first use.

- Forbidden: A TypeScript or JavaScript clock-pinning import placed after a module that reads the clock at
  load time.
