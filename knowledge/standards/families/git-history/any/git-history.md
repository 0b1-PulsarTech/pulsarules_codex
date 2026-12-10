---
id: git-history
name: Git history
description: Surgical git history rewriting - branch safety and the force-push consent gate, decompose don't re-package, fold every fix-up into its file's creation commit, keep moves pure, verify the final-tree invariant, and the scripted rebase mechanism.
tags:
    - git
    - history
analyzers:
    - commit-move-purity
enforced_by:
    "pure-moves": [commit-move-purity]
target: rules/process/git-history.md
---

# Git history

> Rewriting history is a review, not a repackage: work on a fresh branch behind a backup ref, never
> force-push a shared branch without consent, fold every fix-up into the commit that created the
> file, keep move/rename commits pure, and prove the rewrite is safe with the final-tree invariant.

## When

- Rebuilding a squashed or temp commit into clean incremental history.
- Cleaning, reordering, or splitting commits before review.
- Folding a later change into the commit that introduced a file.
- Splitting a commit that mixes a move/rename with new implementation.

## Clauses

### safe-branch-and-backup

### decompose-dont-repackage

### fold-fixups-into-creation

### new-functionality-own-commit

### pure-moves

### final-tree-invariant

### naturalness-pass

### delete-temp-refs

### consumed-tag-never-moves

### history-governance-range

### no-delegated-rewrite

