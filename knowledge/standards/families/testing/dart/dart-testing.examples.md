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
