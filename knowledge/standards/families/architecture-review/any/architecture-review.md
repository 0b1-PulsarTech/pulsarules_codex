---
id: architecture-review
name: Architecture review
description: Scope an architecture review by churn, explore read-only and name friction rather than following a checklist, apply the deletion test, present candidates as a report with strength badges and no final interfaces, flag ADR conflicts only on real friction, and grill the chosen candidate before landing it.
tags:
    - process
    - architecture
target: rules/process/architecture-review.md
---

# Architecture review

> Scope a review to the parts that change often (or to what the user named), explore read-only and
> name friction instead of following a rigid checklist, apply the deletion test, present candidates
> as a report with strength badges and no final interfaces, flag an ADR conflict only when the
> friction is real, then grill the chosen candidate before landing it via refactoring.

## When

- Reviewing a codebase or subsystem for architectural friction.
- Looking for refactors that improve testability and locality.
- An area keeps causing bugs or is hard to test through its interface.

## Clauses

### scope-before-scanning

### explore-read-only

### apply-deletion-test

### present-candidates-as-report

### flag-adr-conflict

### grill-chosen-candidate
