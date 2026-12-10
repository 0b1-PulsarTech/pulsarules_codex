---
id: root-commit
name: Root commit
description: The root commit carries the one subject the owner configured, so a history reads the same everywhere.
tags:
    - git
    - commits
analyzers:
    - root-commit
target: rules/process/root-commit.md
---

# Root commit

> The subject of every root commit equals `root_subject` of the `root-commit` analyzer, which the
> owner sets in the user or private config. It is idle while unset.

## When

- Creating a repository or its first commit.
- Rewriting history, where the root commit is recreated.

## Clauses

### subject-equals-root-subject

### root-subject-private-only

### check-every-root

### finding-prints-no-subject
