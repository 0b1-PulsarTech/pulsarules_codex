---
id: ts-style
target: rules/style/ts-style.md
name: TypeScript style
go_counterpart: effective-go
description: TypeScript and JavaScript naming with Go's acronym casing, three-group imports, no any, closed unions with exhaustive switches, typed boundary values, no flag or output arguments, whole-value comparison, and no mutable top-level state. The TypeScript analogue of go-style.
tags:
    - typescript
    - style
judgment: [command-error-only, infer-generics]
enforced_by:
    "acronyms": [naming]
    "await-owned": [context-discipline]
    "close-what-you-open": [unclosed-resource]
    "early-return": [control-flow, complexity]
    "field-groups": [field-shape]
    "file-size": [file-size]
    "format": [formatter-drift]
    "named-structs": [loose-dict]
    "no-flag-param": [flag-parameter]
    "no-print": [stray-output]
    "no-shadow-naked": [shadowing]
    "no-single-letter": [single-letter-name]
    "no-top-level-state": [package-level-var]
    "no-variadic-index": [variadic-index]
    "port-names": [naming]
    "same-type-results": [named-returns]
    "small-arity": [complexity]
    "three-blocks": [import-groups]
    "whole-compare": [field-chain-compare]
---

# TypeScript style

> TypeScript, JavaScript and Svelte (script) naming, three-group imports, no `any` (`unknown` plus
> one narrowing at the boundary), closed unions with exhaustive `switch`, typed boundary values, no
> flag or output arguments, whole-value comparison, and no mutable top-level state.

## Words

- scope: every `.ts`, `.js` and `<script>` block in a TypeScript, JavaScript or Svelte project
- formatter: the project formatter
- dead: no unused export or parameter, and no `// @ts-ignore`; a `@ts-expect-error` carries its reason
- newest_scope: language feature or built-in
- newest: `??`, `?.`, `structuredClone`, `Object.groupBy`, `Array.prototype.at`, `using`
- untyped: `any`
- opaque: `unknown`
- narrow: `typeof`, `in`, a schema parse
- regexp: regular expressions
- stringops: `startsWith`, `endsWith`, `includes`, `split`, `trim`
- zeroes: `0`, `""`, `false`, `[]`
- nullable: `T | undefined`
- empty_list: `[]`
- nil_list: `undefined` or `null`
- result_struct: an object with named fields
- top_ok: `const` bound to an immutable value: a primitive, a frozen or `as const` object, a function or a class
- top_bad: A top-level `let`, and a top-level `Map`, `Set`, array or object that is later written,
- state_in: an object built by a constructor or factory, a closure or a parameter
- exempt: sentinel error values, `as const` enum-like tables and type declarations
- top_forbid: A top-level `let`, or a top-level `Map`, `Set`, array or object that is written after creation
- print: `console.log`, `console.error` or `debugger`
- awaitable: promise
- detach: `void`
- casing: `PascalCase` for types, interfaces and components and `camelCase` for values and functions
- unit: module or directory
- unit_rule: for its role
- acronyms: `ID`, `HTTP`, `URL`, `JWT`, `RPC`, `API` (`userID`, `parseURL`, `HTTPClient`)
- bad_acronyms: `userId`, `parseUrl`, `HttpClient`
- file_name: `snake_case`, as in `invoice_total.ts`
- test_file: `foo.test.ts`
- source_file: `foo.ts`
- single_scope: variables, loop variables, parameters, type parameters, fields and aliases
- exempt_names: `_`
- exempt_verb: is
- get: `get`
- getter: `name`, not `getName`
- predicates: `is`, `has` and `can`
- bool_names: `isActive`, `hasChildren`, `canRetry`
- bad_bool: `admin: boolean` instead of `isAdmin`
- unit_field: `averageTicketMinor`
- import_blocks: built-ins (`node:`), external packages, then this project's own modules
- stdlib_unit: a built-in
- stdlib_unit_cap: A built-in is
- wildcard: `import * as`
- naming_rule: ts-style
- typed: a named `type` or `interface`
- raw_map: a `Record<string, unknown>`
- shape: `interface`
- reuse: extend or reuse it
- members: member
- interfaces: interfaces
- values: values
- variants: a discriminated union on a `kind` field or a string-literal union
- not_variants: an FSM object or a payload-carrying `enum`
- variants_check: a discriminated union with an exhaustive `never`-checked switch
- inherit: `class ... extends`
- immutable: `readonly` fields, and `as const` for a literal table
- cmd_result: the error alone ([[ts-errors#result-form]])
- named: a branded type
- bare: `string` or `number`
- money: a minor-unit integer
- whole: one equality function defined once, written `equals(got, want)`
- chain_ops: `&&` or `||`
- bool: `boolean`
- enum_param: a string-literal union parameter
- out_param: an array or object passed in
- param_object: one named options object
- variadic: a rest parameter
- variadic_ex: `rest[0]`
- options: a named options object
- named_ex: `readonly [low: number, high: number]` labelled elements
- collection: array
- view: a `readonly` view
- alias_forbid: A live internal array handed out
- alias_check: Internal arrays are handed out as a `readonly` view or a copy.

## Applies to

Fact: The TypeScript analogue of [[effective-go]], [[naming]], [[imports]], [[types]], [[flag-arguments]], [[safety]] and [[named-returns]].
Go's receivers, `defer`, typed-nil, goroutine and build-tag clauses are not restated: TypeScript has none of those constructs.

## When

- Writing or editing any `.ts`, `.js` or `.svelte` file.
- Naming a package, directory, file, type, function or variable.
- Writing or reviewing an import block.
- Choosing between `any` and `unknown` at a JSON, `fetch` or DOM boundary.
- Modeling a closed set of variants (a domain-error union, a result type, a panel state).
- Adding a module-level `let`, `Map`, `Set` or array.

## Clauses

### format

### early-return

### file-size

### dead-code

### comment-checks

N/A: `doc-comment` and `body-header-comment` are Go analyzers; [[comments]] states the comment policy for every language.

### newest-feature

### receivers

N/A: A class method binds `this`, so TypeScript has no value-or-pointer receiver choice.

### any-spelling

N/A: TypeScript has no `interface{}` spelling; the `any` ban is [[ts-style#no-untyped]].

### no-untyped

Fact: Never leave `strict` off; TypeScript's `any` switches the checker off.
Forbidden: `any` in application code, a disabled `strict`, a blanket `// @ts-ignore`.

### compile-assert

N/A: TypeScript checks `implements` and `satisfies` at the declaration, so no separate assertion line exists.

### no-shadow-naked

### infer-generics

### no-simple-regexp

### optional-zero

### json-empty-list

### promoted-field

N/A: TypeScript has no embedded struct; an object spread (`{ ...base, id: 7 }`) names every field directly.

### few-results

N/A: A TypeScript result is the `[value, error]` pair of [[ts-errors#result-form]], so no result-count cap is stated here.

### grouped-interfaces

N/A: TypeScript has no `type ( ... )` block; each `interface` is a module-level declaration.

### no-top-level-state

### no-print

### await-owned

Fact: See [[ts-concurrency]] for owners, cleanup and cancellation.

### deterministic-output

N/A: A `Map`, a `Set` and an object's string keys iterate in insertion order, so no TypeScript collection leaks an unspecified order.

### casing

### package-names

### acronyms

### no-stutter

N/A: A named import is used unqualified (`import { Invoice } from "./invoice"`), so the module name never prefixes the use site.

### file-names

Fact: A file name the framework dictates is exempt and never "corrected": SvelteKit's `+page.ts`, `+layout.server.ts`, `[id]/` and a component file `Card.svelte` (its capital makes `<Card />` a tag).

### colocated-tests

N/A: Test placement (`foo.test.ts` beside `foo.ts`) is stated by [[ts-testing]], not here.

### no-single-letter

### port-names

### no-get-prefix

### bool-questions

### unique-type-names

N/A: `type-name-collision` is a Go analyzer and does not read `.ts` files.

### unit-in-name

### three-blocks

### proto-alias

N/A: Proto aliasing (`foov1`) is a Go convention for generated stubs; a TypeScript module names a generated import by its own exports.

### import-hygiene

### named-structs

### consumer-ports

### ireturn

N/A: `ireturn` is a Go linter; TypeScript's structural typing has no interface-versus-concrete return to flag.

### closed-variants

Fact: Every `switch` is exhaustive with no `default`, ending in a `never` check, so a new variant is a compile error.
Forbidden: A `default` branch on a switch over a closed union.

### composition

### domain-scalars

### field-groups

### generic-params

N/A: A TypeScript `interface` can declare a generic method, so the Go placement order for type parameters does not carry over.

### generic-methods

N/A: A TypeScript `interface` can declare a generic method, so no port-model bar applies.

### whole-compare

Fact: `===` on two objects compares identity, so only a deep comparison is whole-value.
Forbidden: `JSON.stringify` as an equality check.

### immutable-values

### no-flag-param

### no-output-arg

### small-arity

### no-variadic-index

### command-error-only

### defer-results

N/A: TypeScript has no named results and no `defer`; cleanup that must see the outcome goes in `try`/`finally`.

### same-type-results

### api-result-names

N/A: TypeScript has no named results; a boundary result is named by its labelled tuple element or object field, as in `[claims: Claims, error: E]`.

### redeclare

N/A: TypeScript has no `:=` and no named result to re-bind.

### naked-return

N/A: TypeScript has no named results, so every `return` carries its value.

### accumulator

N/A: TypeScript has no named results to misuse as a working `let`.

### typed-nil

N/A: TypeScript has no typed nil: `null` and `undefined` carry no static pointer type.

### loop-defer

N/A: TypeScript has no `defer`; a `try`/`finally` in a loop body already runs once per iteration.

### close-what-you-open

Fact: Bind with `using` or `await using`, or release in a `finally` block.

### no-live-view

### retained-substring

N/A: TypeScript exposes no backing-array control over a string, so `slice` has no `strings.Clone` counterpart.

### narrowing

Fact: `| 0`, `>>>`, `Number(bigint)` and typed-array stores truncate silently: test `Number.isSafeInteger` and the range first.
Forbidden: A bitwise or `Number(bigint)` narrowing with no range check.
