{{clauses "owner" "timer-owner"}} - an owned `Future`, `Timer` and `StreamSubscription`, ended by their owner.

Bad:

```dart
import 'dart:async';

class Feed {
  Feed(Stream<int> events) {
    events.listen((_) {});
    Timer.periodic(const Duration(seconds: 5), (_) {});
    save();
  }

  Future<void> save() async {}
}
```

Good:

```dart
import 'dart:async';

class Feed {
  Feed(Stream<int> events)
    : _subscription = events.listen((_) {}),
      _timer = Timer.periodic(const Duration(seconds: 5), (_) {});

  final StreamSubscription<int> _subscription;
  final Timer _timer;

  Future<void> save() async {}

  Future<void> run() => save();

  Future<void> dispose() async {
    _timer.cancel();
    await _subscription.cancel();
  }
}
```

{{clauses "owner"}} - an `Isolate` that ends through its result.

Bad:

```dart
import 'dart:isolate';

Future<void> start() async {
  await Isolate.spawn<int>((limit) {}, 10);
}
```

Good:

```dart
import 'dart:isolate';

Future<int> sum(int limit) => Isolate.run(() => limit * (limit - 1) ~/ 2);
```

{{clauses "cancel-param" "worker-loop"}} - a token first, a loop that exits on it.

Bad:

```dart
Future<void> poll(Future<void> Function() fetch) async {
  while (true) {
    await fetch();
  }
}
```

Good:

```dart
class CancelToken {
  bool isCancelled = false;
  Object? reason;

  void cancel([Object? why]) {
    isCancelled = true;
    reason ??= why;
  }
}

Future<void> poll(CancelToken token, Future<void> Function() fetch) async {
  while (!token.isCancelled) {
    await fetch();
    await Future<void>.delayed(const Duration(seconds: 5));
  }
}
```

{{clauses "fan-out" "bounded-fanout"}} - a bounded pool that cancels the siblings on the first failure.

Bad:

```dart
Future<List<int>> loadAll(List<int> ids, Future<int> Function(int) load) {
  return Future.wait(ids.map(load));
}
```

Good:

```dart
import 'package:pool/pool.dart';

import 'cancel_token.dart';

Future<List<int>> loadAll(
  CancelToken token,
  List<int> ids,
  Future<int> Function(int) load,
) async {
  final pool = Pool(4);
  try {
    return await Future.wait(
      ids.map(
        (id) => pool.withResource(() async {
          try {
            return await load(id);
          } catch (_) {
            token.cancel();
            rethrow;
          }
        }),
      ),
    );
  } finally {
    await pool.close();
  }
}
```

{{clauses "hand-off"}} - per-key order on a chain cancelled by the token.

Bad:

```dart
Future<void> runAll(List<Future<void> Function()> jobs) {
  return Future.wait(jobs.map((job) => job()));
}
```

Good:

```dart
import 'cancel_token.dart';

class KeyedChain {
  final Map<String, Future<void>> _tails = {};

  Future<void> run(String key, CancelToken token, Future<void> Function() job) {
    final tail = (_tails[key] ?? Future<void>.value()).then((_) {
      if (!token.isCancelled) return job();
    });
    _tails[key] = tail.catchError((Object _) {});
    return tail;
  }
}
```
