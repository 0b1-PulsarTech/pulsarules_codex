{{clauses "table-driven" "every-failure" "whole-compare"}} - one row per error kind.

```ts
describe("parsePrice", () => {
  const testCases = [
    { name: "valid", input: '{"cents":5}', want: [5, null] },
    { name: "bad json", input: "{", want: [null, { kind: "invalid_json" }] },
    { name: "bad shape", input: "{}", want: [null, { kind: "invalid_shape" }] },
  ] as const;

  for (const testCase of testCases) {
    test(testCase.name, () => {
      expect(parsePrice(testCase.input)).toStrictEqual(testCase.want);
    });
  }
});
```

{{clauses "fake-time"}} - fake timers.

Bad:

```ts
test("expires", async () => {
  await new Promise((resolve) => setTimeout(resolve, 2000));
  expect(cache.get("k")[1]).not.toBeNull();
});
```

Good:

```ts
beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

test("expires", () => {
  cache.put("k", "v");
  vi.advanceTimersByTime(2000);
  expect(cache.get("k")).toStrictEqual([null, { kind: "expired" }]);
});
```

{{clauses "race-barrier"}} - a release barrier.

```ts
test("exactly one claim wins", async () => {
  let release!: () => void;
  const start = new Promise<void>((resolve) => (release = resolve));
  const attempts = Array.from({ length: 8 }, () => start.then(() => claims.take("slot")));
  release();
  expect((await Promise.all(attempts)).filter(Boolean)).toHaveLength(1);
});
```

{{clauses "grpc-bufconn"}} - in-memory transport.

Bad:

```ts
httpServer.listen(50051);
```

Good:

```ts
const client = createClient(Greeter, createRouterTransport(routes));
```

{{clauses "fixture-builders"}} - immutable builder.

Bad:

```ts
const token = { id: 7, scope: "read", expiresAt: undefined };
```

Good:

```ts
class TokenBuilder {
  private constructor(private readonly token: Token) {}
  static token = () => new TokenBuilder({ id: 1, expiresAt: EPOCH });
  withoutExpiration = () => new TokenBuilder({ ...this.token, expiresAt: NEVER });
  build = () => this.token;
}
```

{{clauses "bubble-http-server"}} - in-memory network.

Bad:

```ts
const server = http.createServer(handler).listen(8080);
```

Good:

```ts
const agent = new MockAgent();
agent.disableNetConnect();
setGlobalDispatcher(agent);
vi.useFakeTimers();
```

{{clauses "e2e-post-state"}} - one typed matcher zeroes the volatile fields, then compares the whole value.

Bad:

```ts
expect(stored).toMatchObject({ status: "closed", owner: "acme" });
```

Good:

```ts
export function matchTicket(got: Ticket, want: Ticket): void {
  const zero = (ticket: Ticket): Ticket => ({ ...ticket, id: 0, updatedAt: EPOCH });
  expect(zero(got)).toStrictEqual(zero(want));
}
```

{{clauses "e2e-case"}} - a case is a value of seed, runner and matchers.

Bad:

```ts
test("close ticket", async () => {
  await db.insert({ id: 1, status: "open" });
  await client.post("/tickets/1/close");
  matchTicket(await db.ticket(1), closedTicket);
});
```

Good:

```ts
type Step = (engine: Engine) => Promise<void>;
type E2ECase = { name: string; seed: Step; run: Step; matchers: Step[] };

const testCases: E2ECase[] = [
  { name: "open ticket", seed: seedOpenTicket, run: postClose, matchers: [ticketClosed] },
];

for (const testCase of testCases) {
  test(testCase.name, async () => {
    const engine = await newEngine();
    await testCase.seed(engine);
    await testCase.run(engine);
    for (const match of testCase.matchers) await match(engine);
  });
}
```
