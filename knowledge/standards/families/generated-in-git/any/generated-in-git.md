---
id: generated-in-git
name: Generated code in git
description: When CI produces generated code, a commit never stages it; the repository policy decides.
tags:
    - git
    - generated
analyzers:
    - generated-in-git
target: rules/process/generated-in-git.md
---

# Generated code in git

> A repository whose `policy.generated_code` is `ci` regenerates code in CI, so a commit that stages a
> generated file is an error unless an `allow` glob accepts it.

## When

- Staging output of a code generator, such as `*.pb.go` or `*.sql.go`, or any file with a generated-code header.
- A repository switches its generated code from committed to CI-produced.
- A fixture must stay committed even though CI produces the real file.

## Clauses

### record-ci-policy

### keep-generated-out-of-index

### generated-path-detection

### allow-narrowly
