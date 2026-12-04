---
id: ts-style
name: TypeScript style
go_counterpart: effective-go
description: TypeScript and JavaScript naming with Go's acronym casing, three-group imports, no any, closed unions with exhaustive switches, typed boundary values, no flag or output arguments, whole-value comparison, and no mutable top-level state. The TypeScript analogue of go-style.
tags:
    - typescript
    - style
---

# TypeScript style

> TypeScript, JavaScript and Svelte (script) naming, three-group imports, no `any` (`unknown` plus
> one narrowing at the boundary), closed unions with exhaustive `switch`, typed boundary values, no
> flag or output arguments, whole-value comparison, and no mutable top-level state.

Applies to: every `.ts`, `.js` and `<script>` block in a TypeScript, JavaScript or Svelte project.
The TypeScript analogue of [[effective-go]], [[naming]], [[imports]], [[types]],
[[flag-arguments]], [[safety]] and [[named-returns]]. Where a Go clause has no TypeScript reading
the clause says why: Go's receivers, `defer`, typed-nil, goroutine and build-tag clauses are not
restated, because TypeScript has none of those constructs. Go's no-stutter clause is not restated
because a named import is used unqualified (`import { Invoice } from "./invoice"`), so the module
name never prefixes the use site.

{{define "when"}}
- Writing or editing any `.ts`, `.js` or `.svelte` file.
- Naming a package, directory, file, type, function or variable.
- Writing or reviewing an import block.
- Choosing between `any` and `unknown` at a JSON, `fetch` or DOM boundary.
- Modeling a closed set of variants (a domain-error union, a result type, a panel state).
- Adding a module-level `let`, `Map`, `Set` or array.
{{end}}

{{define "must"}}
1. Format with the project formatter before finishing; never hand-format (see [[formatter-drift]]).
2. Never write `any`, and never leave `strict` off. A value whose type is not known until runtime is
   `unknown`; the code that receives it narrows it once, at the boundary where it enters typed code
   (`typeof`, `in`, a schema parse), and every line past that boundary is fully typed. TypeScript's
   `any` switches the checker off for everything it touches, which Go's `any` never does.
3. Group imports into three blocks separated by one blank line: built-ins (`node:`), external
   packages, then this project's own modules. Avoid `as` aliases except to resolve a real name
   collision, never alias a built-in, write no unused import, and no namespace import
   (`import * as`) in production code.
4. `PascalCase` for types, interfaces and components, `camelCase` for values and functions,
   `snake_case` for file names. Spell an acronym in capitals (`ID`, `HTTP`, `URL`, `JWT`, `API`):
   `userID`, `parseURL`, `HTTPClient`, never `userId`, `parseUrl`, `HttpClient`.
5. A file name the framework dictates is exempt from the `snake_case` file rule: SvelteKit's
   `+page.ts`, `+layout.server.ts`, `[id]/`, and a Svelte component file `Card.svelte`, whose
   capitalised name is what makes `<Card />` a component tag rather than an HTML element.
6. No identifier is a single letter: variables, loop variables, parameters, type parameters,
   fields and aliases. A short abbreviation (`srv`, `row`, `idx`) is fine; only `_` is exempt.
7. A getter or property carries no `get` prefix (`name`, not `getName`); reserve `is`, `has`, `can`
   for boolean predicates, and name every boolean variable or field as that question (`isActive`,
   `hasChildren`, `canRetry`), never a bare noun or adjective.
8. No `util`, `common` or `helpers` module or directory; name a collaborator port for its role
   (`Repository`, `Store`, `Resolver`, `Sender`), never a generic `Port`.
9. Cross a boundary with a named `type` or `interface`, never a `Record<string, unknown>` handed to
   another module; an index-signature object stays at the raw JSON edge and is translated once.
   Wrap a domain scalar (an identifier, a code, an email) in a branded type instead of passing a
   bare `string` or `number`; money is a minor-unit integer.
10. Declare an interface in the consumer module with the smallest member set the consumer needs;
    accept interfaces and return concrete values; keep an interface small.
11. Model a closed set of variants as a discriminated union on a `kind` field or a string-literal
    union, never an FSM object or a payload-carrying `enum`. Every `switch` over the union is
    exhaustive and has no `default`, ending in a `never` check so a variant added later is a
    compile error.
12. Model an optional value with its zero value (`0`, `""`, `false`, `[]`) and use `T | undefined`
    only where "never set" must differ from the default and that changes behaviour. A list field of
    a JSON-bound type starts as `[]`, never `undefined` or `null`, so it serialises as `[]`.
13. A `boolean` parameter that selects one of two behaviours becomes a string-literal union
    parameter or two named functions; a function never mutates an array or object passed in just to
    hand a result back, it returns the new value. Past three positional parameters take one named
    options object, and never index a rest parameter positionally (`rest[0]`).
14. When two or more results of a tuple share a type, use labelled tuple elements
    (`readonly [low: number, high: number]`) so the signature, not the order, tells them apart.
    TypeScript has no named results and no `defer`; cleanup that must see the outcome goes in
    `try`/`finally`.
15. Compare a value type through one equality function defined once, and write `equals(got, want)`,
    never a chain of field comparisons joined by `&&` or `||`; `===` on two objects compares
    identity, so a deep comparison is the only whole-value form. Never compare through
    `JSON.stringify`. Hand out an internal array as a `readonly` view or a copy, never the live one.
16. Bounds-check before narrowing a number: a bitwise operator (`| 0`, `>>>`), `Number(bigint)`
    or a typed-array store silently truncates, so test `Number.isSafeInteger` and the target range
    first.
17. Use the newest fitting language feature and built-in over a hand-rolled or library equivalent:
    `??`, `?.`, `structuredClone`, `Object.groupBy`, `Array.prototype.at`, `using`. Drop explicit
    generic arguments the compiler infers; spell them only where no value of the type appears in
    the call. No regular expression for simple string work: use `startsWith`, `endsWith`,
    `includes`, `split`, `trim`.
18. No mutable top-level state. A top-level declaration is `const` bound to an immutable value: a
    primitive, a frozen or `as const` object, a function or a class. A top-level `let`, and a
    top-level `Map`, `Set`, array or object that is later written, is a hidden global that every
    importer shares and no test isolates. State lives in an object built by a constructor or
    factory, a closure or a parameter. The exempt set is a closed list of sentinel error values,
    `as const` enum-like tables and type declarations.
19. Await every promise, or mark the deliberate fire-and-forget with `void` and a reason; see
    [[ts-concurrency]] for owners, cleanup and cancellation.
20. Early returns over deep nesting; keep functions under about 50 lines and complexity under
    about 10; one concept per file, about 180 lines. Delete dead code: no unused export, parameter
    or `// @ts-ignore`; a `@ts-expect-error` carries its reason.
21. No `console.log`, `console.error` or `debugger` in non-test code; log through the injected
    logger (see [[logging]]).
{{end}}

{{define "examples"}}
Clauses 2, 4, 9 and 11 - `unknown` narrowed once, acronym casing, a branded scalar and an exhaustive
union.

Bad:

```ts
import * as fs from "node:fs";
import { Price } from "./price";

export function getUrl(raw: any): string {
  return raw.userId + fs.readFileSync("a").toString();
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
import { readFileSync } from "node:fs";

type UserID = string & { readonly brand: "UserID" };

export function parseUserID(raw: unknown): UserID | null {
  if (typeof raw !== "string" || raw === "") {
    return null;
  }
  return raw as UserID;
}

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

export const readAll = (path: string): string => readFileSync(path).toString();
```

Clauses 13 to 15 - a literal union instead of a flag, a returned value instead of an output
argument, one whole-value equality.

Bad:

```ts
export function send(message: Message, urgent: boolean): void {}

export function load(id: string, out: Thing[]): void {
  out.push({ id, name: "" });
}

export function same(left: Event, right: Event): boolean {
  return left.id === right.id && left.kind === right.kind;
}
```

Good:

```ts
type Priority = "normal" | "urgent";

export function send(message: Message, priority: Priority): void {}

export function load(id: string): Thing {
  return { id, name: "" };
}

export function equals(left: Event, right: Event): boolean {
  return left.id === right.id && left.kind === right.kind && left.at === right.at;
}
```

Clause 18 - no mutable top-level state.

Bad:

```ts
let requestCount = 0;
export const cache = new Map<string, Thing>();

export function track(): number {
  requestCount += 1;
  return requestCount;
}
```

Good:

```ts
export const retryLimit = 3;

export class Tracker {
  private count = 0;

  track(): number {
    this.count += 1;
    return this.count;
  }
}

export function newCache(): Map<string, Thing> {
  return new Map();
}
```
{{end}}

{{define "forbidden"}}
- `any` in application code, a disabled `strict`, a blanket `// @ts-ignore`.
- An import block that mixes built-in, external and local origins in one paragraph; a namespace
  import in production code; an alias of a built-in.
- `userId`, `parseUrl`, `HttpClient` acronym casing; a single-letter identifier; a `get`-prefixed
  getter; a boolean named as a bare noun; a `util`, `common` or `helpers` module.
- A `Record<string, unknown>` crossing a module boundary; a bare `string` or `number` for a domain
  scalar.
- An FSM object or payload-carrying `enum` for a closed variant set; a `default` branch on a
  switch over a closed union.
- A boolean flag parameter; an output argument; a positional index into a rest parameter; a chain
  of field comparisons; `JSON.stringify` as an equality check; a live internal array handed out.
- A bitwise or `Number(bigint)` narrowing with no range check.
- A top-level `let`, or a top-level `Map`, `Set`, array or object that is written after creation.
- A floating promise; a `console.log` in non-test code.
{{end}}

{{define "validation"}}
- [ ] Formatter prints no change for any changed file.
- [ ] No `any`; every runtime-typed value is `unknown` narrowed once at its boundary.
- [ ] Imports are three blank-line-separated groups: built-ins, external, local.
- [ ] Names follow the casing rules, acronyms in capitals, no single-letter identifier, no `get`
  prefix, booleans as questions, no `util`/`common`/`helpers`.
- [ ] A boundary carries a named type; a domain scalar is branded; an interface is declared by its
  consumer.
- [ ] A closed variant set is a discriminated union with an exhaustive `never`-checked switch.
- [ ] No boolean flag parameter, output argument or rest index; value types compared whole.
- [ ] Every narrowing number conversion is range-checked.
- [ ] No top-level `let` and no written top-level collection; state lives in an object.
- [ ] Every promise is awaited or `void` with a reason.
{{end}}
