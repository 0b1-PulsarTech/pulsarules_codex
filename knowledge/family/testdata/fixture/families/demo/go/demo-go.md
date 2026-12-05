---
id: demo-go
target: rules/domain/demo-go.md
name: Demo Go
description: Fixture family rule for Go.
tags: [go, errors]
---

# Demo Go

> A fixture rule that mirrors the Go shape.

## Words

- subject: Go
- result: `(T, error)`
- raises: panics
- raising: A `panic`
- check: `if err != nil` right after the call
- named: a result struct

## Applies to

## When

- A function returns an error.

## Clauses

### result-form

### caller-checks

Fact: `errcheck` reports a dropped result. Write {{"{{"}}name}} to embed.

### catch-at-boundary

N/A: Go APIs return `error` values and nothing throws.

### log-once

See: [[demo-dart#log-once]] clause 3

Forbidden: A log line next to a returned error.

## Variant: named

N/A: Go has one result form.
