{{clauses "no-untyped" "acronyms" "no-flag-param" "no-top-level-state" "await-owned" "immutable-values"}} - `Object?`, acronyms, a named enum, const state, an owned timer, a `const` value type.

Bad:

```dart
import 'dart:async';

var retryLimit = 3;

dynamic parse(String raw) => raw;

Map<String, Object?> getHttpClient(bool secure) => {'secure': secure};

class Price {
  Price(this.cents);
  int cents;
}

class Poller {
  Poller() {
    Timer.periodic(const Duration(seconds: 5), (_) {});
  }
}
```

Good:

```dart
import 'dart:async';

const retryLimit = 3;

enum Transport { plain, secure }

final class HTTPClientConfig {
  const HTTPClientConfig(this.transport);
  final Transport transport;
}

Object? parse(String raw) => raw;

@immutable
final class Price {
  const Price(this.cents);
  final int cents;
}

class Poller {
  Poller() : _timer = Timer.periodic(const Duration(seconds: 5), (_) {});
  final Timer _timer;
  void dispose() => _timer.cancel();
}
```

{{clauses "composition" "no-shadow-naked"}} - composition over `extends`, no shadowed name.

Bad:

```dart
class Logger extends Writer {}

int total(int count, List<int> items) {
  for (final count in items) {
    return count;
  }
  return count;
}
```

Good:

```dart
class Logger {
  Logger(this._writer);
  final Writer _writer;
}

int total(int count, List<int> items) {
  for (final item in items) {
    return item;
  }
  return count;
}
```

{{clauses "field-groups"}}

Bad:

```dart
typedef Invoice = ({String billName, String billCity, String billPostal});
```

Good:

```dart
typedef Address = ({String name, String city, String postal});
typedef Invoice = ({Address bill});
```

{{clauses "deterministic-output"}} - a result built from a set is sorted before it leaves.

Bad:

```dart
List<String> tags(HashSet<String> items) => items.toList();
```

Good:

```dart
List<String> tags(HashSet<String> items) => items.toList()..sort();
```

{{clauses "small-arity"}} - past the limit, `required` named parameters.

Bad:

```dart
void ship(String name, String street, String city, String postal, String country, String carrier) {}
```

Good:

```dart
void ship(
  String name, {
  required String street,
  required String city,
  required String postal,
  required String country,
  required String carrier,
}) {}
```

{{clauses "await-owned"}} - a call nobody awaits loses its failure; await it or detach it on purpose.

Bad:

```dart
Future<void> save(String order) async {}

void close(String order) {
  save(order);
}
```

Good:

```dart
Future<void> save(String order) async {}

Future<void> close(String order) async {
  await save(order);
}
```

{{clauses "port-names"}} - name an interface for its role, not `Port`.

Bad:

```dart
abstract interface class Port {
  void send(String order);
}
```

Good:

```dart
abstract interface class InvoiceStore {
  void save(String order);
}
```

{{clauses "close-what-you-open"}} - `finally` releases on every path.

Bad:

```dart
import 'dart:io';

Future<List<int>> head(String path) async {
  final file = await File(path).open();
  return file.read(16);
}
```

Good:

```dart
import 'dart:io';

Future<List<int>> head(String path) async {
  final file = await File(path).open();
  try {
    return await file.read(16);
  } finally {
    await file.close();
  }
}
```
