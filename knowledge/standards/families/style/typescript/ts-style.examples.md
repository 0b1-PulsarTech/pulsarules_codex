{{clauses "no-untyped" "acronyms" "domain-scalars" "closed-variants" "no-flag-param" "no-top-level-state"}} - `unknown` narrowed once, acronym casing, a branded scalar, an exhaustive union, a literal union instead of a flag, no top-level state.

Bad:

```ts
let requestCount = 0;

export function getUrl(raw: any, urgent: boolean): string {
  return raw.userId;
}

type Shape = { kind: "circle"; radius: number } | { kind: "square"; side: number };

export function area(shape: Shape): number {
  switch (shape.kind) {
    case "circle":
      return shape.radius ** 2;
    default:
      return 0;
  }
}
```

Good:

```ts
type UserID = string & { readonly brand: "UserID" };
type Priority = "normal" | "urgent";

export function parseUserID(raw: unknown): UserID | null {
  return typeof raw === "string" && raw !== "" ? (raw as UserID) : null;
}

export function send(userID: UserID, priority: Priority): void {}

type Shape = { kind: "circle"; radius: number } | { kind: "square"; side: number };

export function area(shape: Shape): number {
  switch (shape.kind) {
    case "circle":
      return shape.radius ** 2;
    case "square":
      return shape.side ** 2;
    default: {
      const unreachable: never = shape;
      return unreachable;
    }
  }
}
```

{{clauses "composition" "immutable-values" "no-shadow-naked"}} - composition over `extends`, a `readonly` value type, no shadowed name.

Bad:

```ts
class Logger extends Writer {}

class Price {
  cents = 0;
}

export function total(count: number, items: number[]): number {
  for (const count of items) {
    return count;
  }
  return count;
}
```

Good:

```ts
class Logger {
  constructor(private readonly writer: Writer) {}
}

class Price {
  constructor(readonly cents: number) {}
}

export function total(count: number, items: number[]): number {
  for (const item of items) {
    return item;
  }
  return count;
}
```

{{clauses "field-groups"}}

Bad:

```ts
interface Invoice { billName: string; billCity: string; billPostal: string }
```

Good:

```ts
interface Address { name: string; city: string; postal: string }
interface Invoice { bill: Address }
```

{{clauses "small-arity"}} - past the limit, one object parameter.

Bad:

```typescript
export function ship(
  name: string, street: string, city: string, postal: string, country: string, carrier: string,
): void {}
```

Good:

```typescript
interface Shipment {
  name: string;
  street: string;
  city: string;
  postal: string;
  country: string;
  carrier: string;
}

export function ship(shipment: Shipment): void {}
```

{{clauses "await-owned"}} - a call nobody awaits loses its failure; await it or detach it on purpose.

Bad:

```ts
async function save(order: string): Promise<void> {}

export function close(order: string): void {
  save(order);
}
```

Good:

```ts
async function save(order: string): Promise<void> {}

export function close(order: string, report: (cause: unknown) => void): void {
  // Detached on purpose: the caller does not wait for the write.
  void save(order).catch(report);
}
```

{{clauses "port-names"}} - name an interface for its role, not `Port`.

Bad:

```ts
interface Port { send(order: string): void }
```

Good:

```ts
interface InvoiceStore { save(order: string): void }
```

{{clauses "close-what-you-open"}} - `finally` releases on every path.

Bad:

```ts
import { openSync, readSync } from "node:fs";

export function head(path: string, buffer: Uint8Array): number {
  const descriptor = openSync(path, "r");
  return readSync(descriptor, buffer);
}
```

Good:

```ts
import { closeSync, openSync, readSync } from "node:fs";

export function head(path: string, buffer: Uint8Array): number {
  const descriptor = openSync(path, "r");
  try {
    return readSync(descriptor, buffer);
  } finally {
    closeSync(descriptor);
  }
}
```
