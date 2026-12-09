{{clauses "table-driven" "every-failure"}} - one case per failure variant.

```dart
final testCases = [
  (name: 'no session', stub: _Stub(error: const AuthError('x')), want: isA<AuthError>()),
  (name: 'forbidden', stub: _Stub(error: const ForbiddenError('x')), want: isA<ForbiddenError>()),
  (name: 'bad input', stub: _Stub(error: const ValidationError('x')), want: isA<ValidationError>()),
];

for (final testCase in testCases) {
  test(testCase.name, () => expect(loadThing(testCase.stub).$2, testCase.want));
}
```

{{clauses "fake-time" "whole-compare"}} - fake clock, whole value.

Bad:

```dart
test('expires', () async {
  await Future<void>.delayed(const Duration(seconds: 2));
  expect(cache.get('k').$2, isNotNull);
});
```

Good:

```dart
test('expires', () {
  fakeAsync((async) {
    cache.put('k', 'v');
    async.elapse(const Duration(seconds: 2));
    expect(cache.get('k'), equals((null, const Expired())));
  });
});
```

{{clauses "injected-clock"}} - `withClock`, not `DateTime.now()`.

Bad:

```dart
final age = DateTime.now().difference(issuedAt);
```

Good:

```dart
final age = clock.now().difference(issuedAt);
```

{{clauses "grpc-bufconn"}} - in-memory streams.

Bad:

```dart
await Server.create(services: [GreeterService()]).serve(port: 50051);
```

Good:

```dart
final toServer = StreamController<List<int>>();
final toClient = StreamController<List<int>>();
ConnectionServer([GreeterService()]).serveConnection(
  connection: ServerTransportConnection.viaStreams(toServer.stream, toClient.sink),
);
```

{{clauses "fixture-builders"}} - immutable builder.

Bad:

```dart
final token = Token(id: 7, scope: 'read', expiresAt: null);
```

Good:

```dart
final class TokenBuilder {
  const TokenBuilder._(this._token);
  factory TokenBuilder() => TokenBuilder._(Token(id: 1, expiresAt: epoch));
  final Token _token;

  TokenBuilder withoutExpiration() => TokenBuilder._(_token.copyWith(expiresAt: never));
  Token build() => _token;
}
```

{{clauses "bubble-http-server"}} - in-memory client.

Bad:

```dart
final server = await HttpServer.bind('localhost', 8080);
```

Good:

```dart
fakeAsync((async) {
  final client = MockClient((request) async => http.Response('pong', 200));
  client.get(Uri.parse('https://api.example.test/ping'));
  async.elapse(const Duration(seconds: 1));
});
```

{{clauses "e2e-post-state"}} - one typed matcher zeroes the volatile fields, then compares the whole value.

Bad:

```dart
expect(stored, isA<Ticket>().having((ticket) => ticket.status, 'status', 'closed'));
```

Good:

```dart
void matchTicket(Ticket got, Ticket want) {
  Ticket zero(Ticket ticket) => ticket.copyWith(id: 0, updatedAt: epoch);
  expect(zero(got), zero(want));
}
```

{{clauses "e2e-case"}} - a case is a value of seed, runner and matchers.

Bad:

```dart
test('close ticket', () async {
  await db.insert(Ticket(id: 1, status: 'open'));
  await client.post('/tickets/1/close');
  matchTicket(await db.ticket(1), closedTicket);
});
```

Good:

```dart
typedef Step = Future<void> Function(Engine engine);

final class E2ECase {
  const E2ECase(this.name, {required this.seed, required this.run, required this.matchers});
  final String name;
  final Step seed;
  final Step run;
  final List<Step> matchers;
}

void defineCases(List<E2ECase> testCases) {
  for (final testCase in testCases) {
    test(testCase.name, () async {
      final engine = await newEngine();
      await testCase.seed(engine);
      await testCase.run(engine);
      for (final match in testCase.matchers) {
        await match(engine);
      }
    });
  }
}
```
