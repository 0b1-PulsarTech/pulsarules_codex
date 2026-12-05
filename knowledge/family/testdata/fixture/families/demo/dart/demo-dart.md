---
id: demo-dart
target: rules/domain/demo-dart.md
name: Demo Dart
go_counterpart: demo-go
description: Fixture family rule for Dart.
tags: [dart, errors]
---

# Demo Dart

> A fixture rule that mirrors the Dart shape.

## Words

- subject: Dart
- result: a record `(T?, Err?)`
- raises: `throw`s
- raising: `throw`ing an `Err`
- check: `if (result.$2 case final error?)`
- api_raises: throws
- named: the named record

## Applies to

Fact: Dart has no `throws` clause.

## When

- Writing a Dart function that can fail.

## Clauses

### result-form

### caller-checks

### catch-at-boundary

Fact: `jsonDecode` throws on bad input.

### log-once
