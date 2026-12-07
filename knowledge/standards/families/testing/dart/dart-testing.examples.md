{{clauses "table-driven" "every-failure"}} - one case per failure variant of a sealed error hierarchy, each titled by its row name.

```dart
import 'package:test/test.dart';

void main() {
  group('loadThing', () {
    final testCases = [
      (name: 'no session', stub: _Stub(error: const AuthError('x')), want: isA<AuthError>()),
      (name: 'not permitted', stub: _Stub(error: const ForbiddenError('x')), want: isA<ForbiddenError>()),
      (name: 'bad input', stub: _Stub(error: const ValidationError('x')), want: isA<ValidationError>()),
    ];

    for (final testCase in testCases) {
      test(testCase.name, () {
        expect(loadThing(testCase.stub).$2, testCase.want);
      });
    }
  });
}
```

{{clauses "fake-time" "whole-compare"}} - a fake clock instead of a real wait, and one whole-value assertion.

Bad:

```dart
test('expires', () async {
  final cache = Cache(ttl: const Duration(seconds: 1));
  cache.put('k', 'v');
  await Future<void>.delayed(const Duration(seconds: 2));
  expect(cache.get('k').$1, isNull);
  expect(cache.get('k').$2, isNotNull);
});
```

Good:

```dart
test('expires', () {
  fakeAsync((async) {
    final cache = Cache(ttl: const Duration(seconds: 1));
    cache.put('k', 'v');
    async.elapse(const Duration(seconds: 2));
    expect(cache.get('k'), equals((null, const Expired())));
  });
});
```

{{clauses "injected-clock"}} - `package:clock` under `withClock` instead of a direct `DateTime.now()`.

Bad:

```dart
bool isExpired(DateTime issuedAt) =>
    DateTime.now().difference(issuedAt) > const Duration(hours: 1);
```

Good:

```dart
bool isExpired(DateTime issuedAt) =>
    clock.now().difference(issuedAt) > const Duration(hours: 1);

test('expires after an hour', () {
  withClock(Clock.fixed(DateTime(2026, 1, 1, 12)), () {
    expect(isExpired(DateTime(2026, 1, 1, 10)), isTrue);
  });
});
```
