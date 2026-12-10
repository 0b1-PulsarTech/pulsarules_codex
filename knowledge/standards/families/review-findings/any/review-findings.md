---
id: review-findings
name: Review findings
description: The shape of a review report - a first line verdict, findings with an id, severity High, Medium or Low, file and line, evidence labelled RUN or READ and a concrete fix, and the merge rule that holds only when High and Medium are both zero.
tags:
    - process
    - review
target: rules/process/review-findings.md
---

# Review findings

> One report shape for every reviewer, so the orchestrator, the fixer and the re-reviewer can read
> it without guessing. A review reports; it never edits.

## When

- Reviewing a diff, a tree or a plan file.
- Re-reviewing after a fix round.
- Reading a review report to decide whether to merge.

## Clauses

### review-the-diff

### run-claimed-scenarios

### first-line-verdict

### finding-shape

### stop-at-no-high-medium

### report-number-with-reason

### re-review-per-id

### read-means-read

### rerun-or-drop

### gather-diff-once
