{{clauses "named-result" "named-check"}} - the named record, checked by field name.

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
