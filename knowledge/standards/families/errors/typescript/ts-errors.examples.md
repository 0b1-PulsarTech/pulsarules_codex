{{clauses "result-form" "caller-checks" "catch-at-boundary" "closed-error-type"}} - a closed error type, a result with the error last, the check before the value, and the throwing API wrapped once at its boundary.

Bad:

```ts
function parsePrice(raw: string): number {
  const decoded = JSON.parse(raw);
  if (typeof decoded.cents !== "number") {
    throw new Error("invalid price");
  }
  return decoded.cents;
}
```

Good:

```ts
type PriceError = { kind: "invalid_json" } | { kind: "invalid_shape" };
type PriceResult = readonly [number, null] | readonly [null, PriceError];

function parsePrice(raw: string): PriceResult {
  let decoded: unknown;
  try {
    decoded = JSON.parse(raw);
  } catch {
    return [null, { kind: "invalid_json" }];
  }
  if (
    typeof decoded !== "object" ||
    decoded === null ||
    !("cents" in decoded) ||
    typeof decoded.cents !== "number"
  ) {
    return [null, { kind: "invalid_shape" }];
  }
  return [decoded.cents, null];
}

function doubled(raw: string): PriceResult {
  const [cents, error] = parsePrice(raw);
  if (error !== null) {
    return [null, error];
  }
  return [cents * 2, null];
}
```

{{clauses "wrap-with-cause" "match-by-kind" "message-shape"}} - a wrap that keeps the cause, a typed field in place of interpolated data, a lowercase message matched by kind.

Bad:

```ts
function wrapLoad(inner: Error, userID: string): Error {
  return new Error(`Failed to load user ${userID}.`);
}
```

Good:

```ts
type LoadUserFailed = {
  kind: "load_user_failed";
  message: "load user";
  userID: string;
  cause: unknown;
};

function wrapLoad(cause: unknown, userID: string): LoadUserFailed {
  return { kind: "load_user_failed", message: "load user", userID, cause };
}
```

{{clauses "no-silent-swallow"}} - a handler hands on what it caught; a deliberate drop says why.

Bad:

```ts
export async function removeDraft(store: DraftStore, id: string): Promise<void> {
  try {
    await store.remove(id);
  } catch {}
}
```

Good:

```ts
export async function removeDraft(store: DraftStore, id: string): Promise<DraftError | null> {
  try {
    await store.remove(id);
    return null;
  } catch (cause) {
    return { kind: "remove_draft", cause };
  }
}
```
