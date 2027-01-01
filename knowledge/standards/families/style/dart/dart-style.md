---
id: dart-style
target: rules/style/dart-style.md
name: Dart style
go_counterpart: effective-go
description: Dart naming, three-group imports (dart:/package:/relative), const constructors on immutable value types, sealed hierarchies for closed variant sets, and no dynamic - Object? with one cast at the boundary instead.
tags:
    - dart
    - style
references:
    - effective-dart
analyzers:
    - directory-name
    - map-order-leak
    - unclosed-resource
judgment: [command-error-only, infer-generics]
enforced_by:
    "acronyms": [naming]
    "await-owned": [context-discipline]
    "close-what-you-open": [unclosed-resource]
    "colocated-tests": [missing-test-mirror]
    "deterministic-output": [map-order-leak]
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
    "port-names": [naming]
    "same-type-results": [named-returns]
    "small-arity": [complexity]
    "three-blocks": [import-groups]
    "whole-compare": [field-chain-compare]
---

# Dart style

> Dart naming (packages, files, identifiers), three-group imports (`dart:`, `package:`, relative),
> `const` constructors on immutable value types, `sealed` hierarchies for a closed set of variants,
> and no `dynamic` anywhere - `Object?` plus one cast at the boundary instead.

## Words

- scope: every `.dart` file in a project where Dart is the authorial language and a non-Dart shell (for example SvelteKit) only hosts it
- formatter: `dart format` on every changed `.dart` file
- dead: no unused import, element or parameter
- newest_scope: language feature
- newest: records, patterns, `switch` expressions, `sealed` classes, `extension type`
- untyped: `dynamic`
- opaque: `Object?`
- narrow: one cast, or a `switch`/`is` check
- regexp: `RegExp`
- stringops: `startsWith`, `endsWith`, `contains`, `split`, `trim`
- zeroes: `0`, `''`, an empty list
- nullable: `T?`
- empty_list: `const []`
- nil_list: `null`
- result_struct: a record with named fields or a class
- top_ok: `const`, or a `final` whose value is a literal
- top_bad: A `final` built by a call or a collection literal
- state_in: an object, a field or a parameter
- exempt: `const` values and a `pulsarules:process-lifetime <reason>` marker
- top_forbid: A mutable top-level variable
- print: `print`
- awaitable: `Future`
- detach: `unawaited(...)`
- casing: `UpperCamelCase` for types and `lowerCamelCase` for members and variables
- unit: package or directory
- unit_rule: lowercase, one word, no underscore or brand prefix
- acronyms: `ID`, `HTTP`, `URL`, `JWT`, `RPC`, `API` (`HTTPClient`, `userID`, `parseURL`)
- bad_acronyms: `HttpClient`, `userId`, `parseUrl`
- file_name: `snake_case.dart`, named for its primary symbol
- test_file: `<name>_test.dart`
- source_file: `<name>.dart`
- single_scope: variables, parameters, fields, type parameters and aliases
- exempt_names: `_`
- exempt_verb: is
- get: `get`
- getter: `name`, not `getName`
- predicates: `is`, `has` and `can`
- bool_names: `isActive`, `hasChildren`, `canRetry`
- bad_bool: `admin` instead of `isAdmin`
- unit_field: `priceMinor`
- import_blocks: `dart:`, then `package:`, then relative imports
- stdlib_unit: the SDK libraries
- stdlib_unit_cap: The SDK libraries are
- wildcard: a reach into another package's `lib/src/`
- naming_rule: dart-style
- typed: a record or a class
- raw_map: a `Map<String, Object?>`
- shape: class
- reuse: compose or reuse it
- members: member
- interfaces: interfaces
- values: values
- variants: a `sealed class` with `final class` variants
- not_variants: a payload-carrying enum or an open base class
- variants_check: `sealed`, every variant `final`, every `switch` exhaustive with no `default`
- inherit: `extends`
- cmd_result: the error alone ([[dart-errors#result-form]])
- named: an `extension type`
- bare: `String` or `int`
- money: a minor-unit `int`
- whole: `==` and `hashCode` defined once (or a record), written `got == want`
- chain_ops: `&&` or `||`
- immutable: a `const` constructor and mark the class `@immutable`
- bool: `bool`
- enum_param: a named enum parameter
- out_param: a collection or object passed in
- param_object: a named parameter class, or `required` named parameters
- named_ex: a record with named fields such as `({int low, int high})`
- collection: list
- view: `List.unmodifiable(items)`
- alias_forbid: A live internal list handed out
- alias_check: Internal lists are handed out as `List.unmodifiable(items)` or a copy.
- unordered: a `HashSet` or `HashMap` (a literal `{}` Set or Map keeps insertion order)
- order_fix: sort the collected keys or values before they leave (`items.toList()..sort()`)
- leak: A `HashSet` or `HashMap` iteration turned into a list, a hash input or a written file unsorted

## Applies to

Fact: The Dart analogue of [[effective-go]] and [[naming]].
Go's receivers, `defer`, typed-nil and build-tag clauses are not restated: Dart has none of those constructs.

## When

- Writing or editing any `.dart` file.
- Naming a package, file, class or member; writing an import block.
- Choosing `Object?` over `dynamic`, or modeling a closed set of variants.

## Clauses

### format

### early-return

### file-size

### dead-code

### comment-checks

N/A: `doc-comment` and `body-header-comment` are Go analyzers; [[comments]] states the comment policy for every language.

### newest-feature

### receivers

N/A: A Dart method binds `this`, so there is no value-or-pointer receiver choice.

### any-spelling

N/A: Dart has no `interface{}` spelling; the `dynamic` ban is [[dart-style#no-untyped]].

### no-untyped

Forbidden: `dynamic` in application code, a generic type argument included.

### compile-assert

N/A: A Dart class declares `implements` and the analyzer checks it at the declaration, so no assertion line exists.

### no-shadow-naked

### infer-generics

### no-simple-regexp

### optional-zero

### json-empty-list

### promoted-field

N/A: Dart has no embedded struct; a `class` constructor names every field.

### few-results

N/A: A Dart result is the `(T?, DomainError?)` record of [[dart-errors#result-form]], so no result-count cap is stated here.

### grouped-interfaces

N/A: Dart has no `type ( ... )` block; each `abstract interface class` is its own declaration.

### no-top-level-state

### no-print

### await-owned

Override: Own every `Future`, `Timer` and `StreamSubscription`; see [[dart-concurrency#owner]] and [[dart-concurrency#timer-owner]].
Why: The Dart ownership rules live in dart-concurrency, so dart-style keeps only the pointer.

### deterministic-output

### casing

### package-names

Check: Package and directory names are lowercase, single-word and unprefixed.

### acronyms

### no-stutter

N/A: Dart reaches a name through its import without the library name (`import 'package:acme/invoice.dart'`), so the library name never prefixes the use site.

### file-names

Fact: A file name a framework dictates is exempt and never "corrected": SvelteKit's `+page.server.dart`, `+layout.server.dart` and a `[id]/` directory.
Renaming `+page.server.dart` to `page_server.dart` stops the route from loading.
Forbidden: Renaming a framework-dictated file name.
Check: Files are `snake_case.dart`.
Check: No framework-dictated file name renamed to fit `snake_case.dart`.

### colocated-tests

Fact: See [[dart-testing]].
Check: A `_test.dart` colocates with the source file it tests.


### no-single-letter

### port-names

### no-get-prefix

### bool-questions

### unique-type-names

N/A: `type-name-collision` is a Go analyzer and does not read `.dart` files.

### unit-in-name

Forbidden: A scaled numeric value crossing a JSON/JS boundary with no unit named in its field.
Check: A boundary-crossing scaled value names its unit in the field.

### three-blocks

Fact: `directives_ordering` checks this order.

### proto-alias

N/A: Dart imports a generated stub by its own library path, so no `<service>v<n>` alias scheme applies.

### import-hygiene

### named-structs

### consumer-ports

### ireturn

N/A: `ireturn` is a Go linter; a Dart `abstract interface class` has no interface-versus-concrete return to flag.

### closed-variants

Forbidden: A `default` case on a `switch` over a `sealed` hierarchy.

### composition

### domain-scalars

### field-groups

### generic-params

N/A: A Dart `abstract interface class` can declare a generic method, so the Go placement order for type parameters does not carry over.

### generic-methods

N/A: A Dart `abstract interface class` can declare a generic method, so no port-model bar applies.

### whole-compare

### immutable-values


### no-flag-param

### no-output-arg

### small-arity

Fact: A named parameter does not count.

### no-variadic-index

N/A: Dart has no variadic parameter; `...` in a call spreads a collection and declares no rest parameter.

### command-error-only

### defer-results

N/A: Dart has no named results and no `defer`; cleanup that must see the outcome goes in `try`/`finally`.

### same-type-results

### api-result-names

N/A: Dart has no named results; a boundary result is named by its record field, as in `({Claims? claims, DomainError? error})`.

### redeclare

N/A: Dart has no `:=` and no named result to re-bind.

### naked-return

N/A: Dart has no named results, so every `return` carries its value.

### accumulator

N/A: Dart has no named results to misuse as a working `var`.

### typed-nil

N/A: Dart has no typed nil: `null` is the one value of `Null`, not a typed pointer.

### loop-defer

N/A: Dart has no `defer`; a `try`/`finally` in a loop body runs once per iteration.

### close-what-you-open

Fact: Release in a `finally` block: `try { ... } finally { await file.close(); }`.

### no-live-view

### retained-substring

N/A: Dart exposes no backing-array control over a `String`, so `substring` has no `strings.Clone` counterpart.

### narrowing

Fact: `ByteData.setInt8` and `toInt()` truncate silently.
