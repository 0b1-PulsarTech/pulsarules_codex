---
id: verification
name: Verification before done
description: Nothing is done on a claim - a quick check per slice, then build, race tests, formatting, linters, and governance green on the release candidate with 0 findings, all seen this session; every behavior change proven by a failing-then-passing test; failures and skips reported faithfully, never rounded up to done.
tags:
    - process
    - verification
target: rules/process/verification.md
---

# Verification before done

> Nothing is done on a claim; you have seen the output this session, not assumed it. Done per slice
> means a quick check (build, vet, the touched packages' tests) plus one review. Done for a release
> means the full battery - build, race tests, formatting, linters, governance - once on the release
> candidate.

## When

- About to report a task complete.
- Claiming something is fixed, passing, or working.
- Finishing a bug fix or a behavior change.
- Cutting the release candidate.

## Clauses

### report-verified-state

### quick-check-per-slice

### prove-behavior-changes

### report-faithfully

### re-verify-after-last-edit

### fold-gate-fixes

### owner-declared-hotfix

### final-tree-zero-findings

### screenshot-for-ui

### browser-suite-new-headless

### pin-clock-first
