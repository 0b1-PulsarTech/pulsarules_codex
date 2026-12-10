---
id: foreign-source
name: Foreign source
description: A repository keeps only the languages its owner allows; a tracked file of a forbidden language is reported.
tags:
    - git
    - languages
analyzers:
    - foreign-source
target: rules/process/foreign-source.md
---

# Foreign source

> A repository that has chosen its languages does not grow a second one by accident: a tracked file of a language
> listed under `forbidden_languages` is an error unless an `allow` glob accepts it.

## When

- Adding a script or a helper in a language the project does not use.
- Setting up a repository whose owner restricts the language set.
- A project needs one exception, such as a vendored tool or a test fixture.

## Clauses

### forbidden-languages-in-private-config

### match-by-extension

### allow-narrowly
