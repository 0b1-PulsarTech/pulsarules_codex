---
id: history-leak
name: History leak
description: No private term or tool reference enters a blob or a commit message of a range about to be published; the private terms live only in the user or private config.
tags:
    - git
    - security
analyzers:
    - history-leak
enforced_by:
    "private-terms-private-config": [history-leak]
target: rules/process/history-leak.md
---

# History leak

> Before a range is published, every blob it adds and every commit message in it is scanned for the
> tool references of `tool-reference` and for the `private_terms` of the owner, as whole words.

## When

- Publishing a branch, or tagging a release.
- Rewriting or scrubbing history before it leaves the machine.
- Adding a name, a path or a host that belongs to a private project.

## Clauses

### keep-private-names-out

### private-terms-private-config

### tool-terms-reused

### whole-word-match

### bounded-blob-read

### never-echo-private-term

### author-and-committer-scanned

### upstream-range
