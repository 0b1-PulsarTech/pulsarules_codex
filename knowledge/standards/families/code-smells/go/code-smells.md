---
id: code-smells
name: Code smells and their remedies
description: A catalog of code smells that must trigger a refactor before new behavior is layered on, each tied to its Go remedy and the linter that catches it - long function, deep nesting, high complexity, duplication, repeated switch, long parameter list, primitive obsession, global state, dead code.
tags:
    - go
    - refactoring
linters:
    - funlen
    - cyclop
    - nestif
    - unparam
    - dupl
    - goconst
analyzers:
    - control-flow
    - complexity
    - magic-number
    - golangci-lint
    - package-level-var
    - cross-package-clone
enforced_by:
    "no-package-level-var": [package-level-var]
    "cross-package-clone": [cross-package-clone]
target: rules/process/code-smells.md
---

# Code smells and their remedies

> A code smell is a surface symptom of a deeper design problem. When one appears, refactor it away
> before adding behavior on top - a smell layered under a feature compounds. Each smell below maps to
> a concrete Go remedy and the linter that flags it, so "this needs a refactor" is an objective call,
> not a taste argument.

## When

- A function/file trips `funlen`/`cyclop`/`nestif`/`dupl`.
- Touching code that is hard to read or change before adding to it.
- Reviewing a diff for structural debt.

## Clauses

### linter-failure-is-trigger

### apply-listed-remedy

### refactor-before-feature

### no-package-level-var

### name-review-only-smells

### cross-package-clone

### sweep-touched-files

### tests-green-between-steps

