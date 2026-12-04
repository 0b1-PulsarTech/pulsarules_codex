---
id: ts-errors
name: Errors - TypeScript result
go_counterpart: errors
description: A TypeScript or JavaScript function that can fail returns a result, a tuple with the error last, an object with value and error only past 3 results, and never throws or rejects to signal a recoverable failure; throw stays for a broken invariant or a framework-mandated boundary. The TypeScript and JavaScript delivery counterpart to Go's (T, error); the error type is a closed set of domain errors.
tags:
    - typescript
    - errors
analyzers:
    - error-flow
---

# Errors - TypeScript result

> A TypeScript function whose outcome can fail returns a result carrying both the success value and
> the error, a tuple with the error last, like Go's `(T, error)` - never throws or rejects to
> signal that outcome. `throw` stays for a broken invariant (a programmer error with no
> recovery) or a boundary a framework requires to throw.

Applies to: any TypeScript, JavaScript or Svelte (script) function that can fail with a domain
error: validation, a not-found lookup, an operation the caller might retry with different input.
TypeScript and JavaScript have no `throws` clause and no checked exceptions, so a thrown error or a
rejected promise is invisible in the signature: nothing in the type tells a caller the call can
fail, and nothing forces them to handle it. This is the TypeScript delivery counterpart to
[[errors]]'s `(T, error)` return - the principle (failure is part of the return type, not a side
channel) is the same; only the shape differs. Dart states the same idea in [[dart-errors]].

{{define "when"}}
- Writing a TypeScript or JavaScript function whose outcome can fail with a domain error.
- Deciding whether to throw, reject, or return an error.
- Consuming a result at a call site.
- Wrapping an API that throws (`fetch`, `JSON.parse`, a library call).
- Writing a framework boundary that itself requires a throw (a SvelteKit `load` or action).
{{end}}

{{define "must"}}
1. A function that can fail returns a positional tuple with the error last, typed as a
   discriminated union, `readonly [T, null] | readonly [null, E]`, and never throws or rejects to
   signal that failure. An async function returns `Promise<` that tuple `>`; the promise resolves
   with the result and does not reject. The object form `{ value: T; error: E }` is allowed only
   where a tuple would exceed 3 elements, the point `too-many-results` fires for Go: past it,
   return one named object so call sites read by field name. Positional is the default; a project
   whose `.pulsarules.yaml` sets `errors: {result_form: named}` uses the object form for every
   result instead, and its installed skill says so ([[ts-errors-named]]).
2. Exactly one side is non-null on return: `error` null means the value is the result; `error`
   non-null means the value carries no meaning the caller may read. The union type makes a function
   returning both non-null or both null a compile error rather than a convention.
3. A caller checks the error before using the value - narrowing on `error` (`if (error !== null)`
   or `if (result.error !== null)`) is the checkable form. Using the value without a preceding
   `error` check is the TypeScript analogue of ignoring a Go `err` return.
4. Catch at the boundary of an API that throws (`fetch`, `JSON.parse`, a library call) and convert
   to the result there, in one small wrapper; the throw never travels past that wrapper.
5. `throw` stays for a genuinely unrecoverable programmer error (a broken invariant, a state the
   code proves unreachable) - the TypeScript analogue of Go's `panic` - and at a boundary a
   framework requires to throw (SvelteKit's `error()` and `redirect()` in `load` and actions throw
   by design). Name the boundary in a comment when it is not obvious why a result was not used.
6. The error type is a closed set of domain errors - a discriminated union on a `kind` field, or a
   small class hierarchy - the TypeScript analogue of Dart's sealed `DomainError`. This rule
   changes delivery (returned, not thrown), never the type itself.
7. Wrap a failure that crosses a module boundary: the domain error carries the original in a
   `cause` field and its message leads with a verb (`load user`, `save order`), so the chain reads
   like Go's `%w` wrap. A caught exception converted at a boundary is kept as `cause`, never
   dropped.
8. Match an error by its `kind` (a `switch` over the union, or `instanceof` for a class), never by
   comparing or parsing its message text, the TypeScript form of Go's `errors.Is` over a sentinel.
9. An error message is lowercase with no trailing punctuation, including acronyms, and
   low-cardinality: variable data (ids, paths, user input) goes in a typed field of the error,
   never interpolated into the message text, so logs group by message. Log an error once, where it
   is handled, never log and also return it.
{{end}}

{{define "examples"}}
Clauses 1, 3, 4 and 6 - a closed error type, a result with the error last, the check before the
value, and the throwing API wrapped once at its boundary.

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

Clauses 7 to 9 - a wrap that keeps the cause, a typed field in place of interpolated data, a
lowercase message matched by kind.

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
{{end}}

{{define "forbidden"}}
- `throw`ing a domain error, or returning a rejected `Promise`, for a recoverable failure.
- A result with both sides non-null, or both null.
- Using the value from a result with no preceding check of the error.
- A `try`/`catch` at the call site standing in for checking the result's error.
- A new ad-hoc error type, or a bare `string` or `Error`, in the error position instead of the
  closed set of domain errors.
- A throw that escapes an API wrapper instead of being converted to the result there.
- Comparing or parsing an error's message text; a wrap that drops the original as `cause`.
- A message with a capital, trailing punctuation or interpolated ids, paths or input.
{{end}}

{{define "validation"}}
- [ ] A function that can fail returns a tuple with the error last (or a `Promise` of it), the
  object form only past 3 results, and never throws or rejects to signal that failure.
- [ ] Exactly one of the value and the error is non-null on any return, enforced by the type.
- [ ] Every call site checks the error before using the value.
- [ ] Every API that throws is wrapped once, at its boundary, into the result.
- [ ] A remaining `throw` is a broken invariant or a framework-mandated boundary, named as such.
- [ ] The error's type is the closed set of domain errors, not an ad-hoc type.
- [ ] A wrapped failure keeps the original as `cause`; errors are matched by `kind`, never by
  message; messages are lowercase, unpunctuated and carry variable data in typed fields.
{{end}}
