---
id: verification-before-done
name: Verification before done
---

Nothing is "done" on a claim, and you have seen the output this session, not assumed it. Done per slice
is a quick check plus one review; done for a release is the full battery on the release candidate.
The router loads this last, alongside `commits`, before you report a task complete. In this repo the governance pipeline
(`pulsarules_cli governance --project .`) is a machine gate for the same contract.

The gate - a quick check (build, vet, touched tests) and one review per slice, the full battery
(`-race`, `gofmt`, lint, governance) once on the release candidate with 0 findings and gate fixes
folded into the commits they belong to, a failing-then-passing test for behavior (red before the code,
see `tdd`), a screenshot for UI, faithful reporting of failures and skips - is the composed
verification rule.
