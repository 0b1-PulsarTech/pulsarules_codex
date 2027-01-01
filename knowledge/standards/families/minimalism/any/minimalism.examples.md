{{clauses "search-before-writing"}} - a local copy of a function a shared module exports.

Bad:

```js
const waitFor = (page, predicate, arg) =>
  page.waitForFunction(predicate, { timeout: 8000 }, arg);
```

Good:

```js
import { waitFor } from './harness/wait.mjs';
```

{{clauses "delete-dead-code"}} - a value compared with itself or assigned to itself decides nothing.

Bad:

```ts
export function isSameUser(left: User, right: User): boolean {
  return left.id === left.id;
}
```

Good:

```ts
export function isSameUser(left: User, right: User): boolean {
  return left.id === right.id;
}
```

{{clauses "delete-dead-code"}} - a statement after an exit in the same block never runs.

Bad:

```ts
export function totalOf(items: number[]): number {
  return items.length;
  console.log(items);
}
```

Good:

```ts
export function totalOf(items: number[]): number {
  console.log(items);
  return items.length;
}
```

{{clauses "no-mirrored-branches"}} - two sides that differ in one value are one statement.

Bad:

```ts
export function labelOf(isOpen: boolean): string {
  let label: string;
  if (isOpen) {
    label = 'open';
  } else {
    label = 'closed';
  }
  return label;
}
```

Good:

```ts
export function labelOf(isOpen: boolean): string {
  const label = isOpen ? 'open' : 'closed';
  return label;
}
```
