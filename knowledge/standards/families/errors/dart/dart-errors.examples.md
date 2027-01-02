{{clauses "result-form" "caller-checks"}} - a result record with the error last, and the caller checks the error before it reads the value.

Bad:

```dart
Future<User> loadUser(String id) async {
  final row = await store.find(id);
  if (row == null) {
    throw StateError('user $id missing');
  }
  return User.fromRow(row);
}
```

Good:

```dart
Future<(User?, DomainError?)> loadUser(String id) async {
  final row = await store.find(id);
  if (row == null) {
    return (null, NotFound('user', id));
  }
  return (User.fromRow(row), null);
}

Future<String> greeting(String id) async {
  final result = await loadUser(id);
  if (result.$2 case final error?) {
    return 'unknown (${error.code})';
  }
  return 'hello ${result.$1!.name}';
}
```

{{clauses "wrap-with-cause" "match-by-kind" "message-shape"}} - a wrap that keeps the cause, a typed field in place of interpolated data, a match by type.

Bad:

```dart
DomainError wrapLoad(DomainError inner, String id) => Unavailable('Load user $id failed.');

bool isMissing(DomainError error) => error.toString().contains('missing');
```

Good:

```dart
DomainError wrapLoad(DomainError inner, String id) =>
    Unavailable('load user', userID: id, cause: inner);

bool isMissing(DomainError error) => error is NotFound;
```

{{clauses "no-silent-swallow"}} - a handler names the kind it expects and returns what it caught.

Bad:

```dart
int readLimit(String text) {
  try {
    return int.parse(text);
  } catch (_) {
    return 0;
  }
}
```

Good:

```dart
(int?, DomainError?) readLimit(String text) {
  try {
    return (int.parse(text), null);
  } on FormatException catch (cause) {
    return (null, LimitInvalid('read limit', cause: cause));
  }
}
```

{{clauses "raise-only-boot"}} - a failure is returned; a throw only a bug can reach is tagged.

Bad:

```dart
Call takeCall(Call? call) {
  if (call == null) {
    throw UnknownCallException();
  }
  return call;
}
```

Good:

```dart
(Call?, DomainError?) takeCall(Call? call) {
  if (call == null) {
    return (null, NotFound('call', ''));
  }
  return (call, null);
}

Call mustHaveCall(Call? call) {
  if (call == null) {
    // panic: the caller checked the call before
    throw UnknownCallException();
  }
  return call;
}
```
