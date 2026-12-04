---
id: dart-errors-named
name: Errors - Dart named result record
go_counterpart: errors
description: The named result record, ({T? value, DomainError? error}), for a Dart project whose .pulsarules.yaml sets errors result_form to named; it replaces the positional default of dart-errors.
tags:
    - dart
    - errors
---

# Errors - Dart named result record

> A Dart project that sets `errors: {result_form: named}` returns the named record
> `({T? value, DomainError? error})` from every function that can fail.

Applies to: Dart code in a project installed with `errors.result_form: named`. Precedence: with this
rule installed, its clause wins over the positional wording of clause 1 and the `$1`/`$2` access of
clause 3 in [[dart-errors]]; every other clause of that rule stands. A project that sets nothing,
or `positional`, keeps the positional default.

{{define "when"}}
- Writing or consuming a Dart result record in a project on `errors.result_form: named`.
{{end}}

{{define "must"}}
1. Return the named record `({T? value, DomainError? error})` for every result, whatever its
   field count, never the positional `(T?, DomainError?)`; an async function returns it inside a
   `Future`. A project alias, `typedef Result<T> = ({T? value, DomainError? error});`, is the usual
   spelling.
2. Check the error by name before reading the value:
   `if (result.error case final error?) { ... }`, then use `result.value`.
{{end}}

{{define "examples"}}
Clauses 1 and 2 - the named record, checked by field name.

Bad:

```dart
Future<(User?, DomainError?)> loadUser(String id) async {
  final row = await store.find(id);
  if (row == null) {
    return (null, NotFound('user', id));
  }
  return (User.fromRow(row), null);
}
```

Good:

```dart
Future<({User? value, DomainError? error})> loadUser(String id) async {
  final row = await store.find(id);
  if (row == null) {
    return (value: null, error: NotFound('user', id));
  }
  return (value: User.fromRow(row), error: null);
}

Future<String> greeting(String id) async {
  final result = await loadUser(id);
  if (result.error case final error?) {
    return 'unknown (${error.code})';
  }
  return 'hello ${result.value!.name}';
}
```
{{end}}

{{define "forbidden"}}
- A positional result record in a project on `errors.result_form: named`.
- Reading `result.value` with no preceding check of `result.error`.
{{end}}
