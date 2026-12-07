{{clauses "table-driven" "every-failure" "whole-compare"}} - a table with one row per error kind, asserted whole.

```ts
import { describe, expect, test } from "vitest";
import { parsePrice } from "./price";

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

{{clauses "fake-time"}} - fake timers instead of a real wait.

Bad:

```ts
test("expires", async () => {
  const cache = new Cache({ ttlMs: 1000 });
  cache.put("k", "v");
  await new Promise((resolve) => setTimeout(resolve, 2000));
  expect(cache.get("k")[0]).toBeNull();
  expect(cache.get("k")[1]).not.toBeNull();
});
```

Good:

```ts
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { Cache } from "./cache";

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

test("expires", () => {
  const cache = new Cache({ ttlMs: 1000 });
  cache.put("k", "v");
  vi.advanceTimersByTime(2000);
  expect(cache.get("k")).toStrictEqual([null, { kind: "expired" }]);
});
```

{{clauses "race-barrier"}} - a release barrier so the tasks genuinely contend.

```ts
import { expect, test } from "vitest";
import { Claims } from "./claims";

test("exactly one claim wins", async () => {
  const claims = new Claims();
  let release!: () => void;
  const start = new Promise<void>((resolve) => (release = resolve));
  const attempts = Array.from({ length: 8 }, async () => {
    await start;
    return claims.take("slot");
  });
  release();
  const winners = (await Promise.all(attempts)).filter((won) => won);
  expect(winners).toHaveLength(1);
});
```
