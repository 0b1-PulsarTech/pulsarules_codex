---
id: commit-author
name: Commit author
description: Every commit is authored with the one email the owner configured, so no work identity leaks into a personal history or the reverse.
tags:
    - git
    - commits
analyzers:
    - commit-author
target: rules/process/commit-author.md
---

# Commit author

> The author email of a commit equals `expected_email` of the `commit-author` analyzer, which the owner
> sets in the user or private config. It is idle while unset.

## When

- Cloning a repository onto a machine with another global git identity.
- Before publishing a range, to confirm every commit carries the right author.

## Clauses

### commit-with-configured-email

### expected-email-private-only

### check-reads-author-and-committer

### finding-names-no-email
