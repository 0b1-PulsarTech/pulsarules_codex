---
id: commits
name: Commits
description: Emoji-prefixed Conventional Commits; one logical change per commit; no tool-attribution trailers; each commit builds and passes the quick check standalone.
tags:
    - git
    - commits
analyzers:
    - commit-lint
    - commit-move-purity
    - commit-size
    - commit-order
    - branch-name
enforced_by:
    "move-is-own-commit": [commit-move-purity]
    "commit-size": [commit-size]
    "generated-own-commit": [commit-size]
    "automation-last": [commit-order]
    "no-tool-names": [commit-lint]
target: rules/process/commits.md
---

# Commits

> Emoji-prefixed Conventional Commits: `:<emoji>: <type>[(<scope>)]: <subject>`, imperative subject
> under 72 chars, one logical change per commit, no AI/tool-attribution trailers, each commit
> builds and passes the quick check standalone.

## When

- Writing a new commit message.
- Squashing/rebasing or cleaning history before review.
- Documenting a breaking change.
- Committing AI-assisted changes.

## Clauses

### subject-format

### emoji-from-catalog

### prohibited-emoji

### emoji-by-area

### no-emoji-repeat

### conventional-type

### one-logical-change

### move-is-own-commit

### subject-only

### breaking-change

### compile-standalone

### no-attribution-trailer

### branch-name

### release-cleanup

### commit-size

### generated-own-commit

### automation-last

### no-tool-names
