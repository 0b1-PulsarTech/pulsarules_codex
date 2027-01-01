---
family: style
languages: [go, typescript, python, dart]
---

# Style family

## Applies to

Applies to: {{.scope}}.

## Clauses: effective-go

### format

Format with {{.formatter}}; never hand-format (policy: [[formatter-drift]]).

- Check: Formatter run.

### early-return

Use early returns over deep nesting; keep functions under ~80 lines and cyclomatic complexity under ~15.

### file-size

One concept per file, about 180 lines; split before it grows past that.

### dead-code

Delete dead code: {{.dead}}.

### comment-checks

Go-only comment checks: no doc comment on a func, method, or type, exported or not (`doc-comment`); the exceptions are a `Deprecated:` note (3 lines at most), a directive-only group such as `//nolint:ireturn // reason`, and a simplification-path marker group; tests are owned by `test-comment`.
A comment block of 2+ lines opening a function body is flagged (`body-header-comment`, `min_lines` 2); policy: [[comments]].

### newest-feature

Reach for the newest fitting {{.newest_scope}} over a hand-rolled equivalent: {{.newest}}.

### receivers

Pick value or pointer receivers and apply consistently per type (`mixed-receivers`).
A method an interface dictates (`MarshalJSON`, `UnmarshalJSON`, `Scan`, `Value`, `String`) is always an exception: it never counts for either side.
Design zero values to be safe.

- Forbidden: Mixed value/pointer receivers on one type, outside the methods an interface dictates.
- Check: Receivers consistent, dictated methods aside; zero values safe.

### any-spelling

Use `any`, never `interface{}`.

- Forbidden: `interface{}` instead of `any`.
- Check: `any` used.

### no-untyped

Never write {{.untyped}}.
A value of unknown runtime type is {{.opaque}}, narrowed once at its boundary ({{.narrow}}); every line past it is fully typed.

- Check: No {{.untyped}}; {{.opaque}} narrowed once at its boundary.

### compile-assert

Add a compile-time `var _ Iface = (*impl)(nil)` assertion to any file whose type implements an interface.

- Check: Implementers carry `var _ Iface = (*impl)(nil)`.

### no-shadow-naked

No inner-scope name shadows an outer variable or a built-in name.

- Forbidden: Shadowing an outer variable or a built-in name.
- Check: No inner-scope shadowing.

### infer-generics

Drop explicit generic type arguments the compiler infers; spell them only where it cannot.

### no-simple-regexp

No {{.regexp}} for simple string work: use {{.stringops}}; reserve {{.regexp}} for real pattern matching.

### optional-zero

Model an optional value with its zero value ({{.zeroes}}), never {{.nullable}}, unless "never set" must differ from the zero value.

### json-empty-list

A list field crossing a JSON boundary starts as {{.empty_list}}, never {{.nil_list}}, so it serialises as `[]`.

### promoted-field

Set a promoted field directly in a keyed struct literal - `Outer{ID: 7}`, not `Outer{Base: Base{ID: 7}}` (Go 1.27).
A literal may not name both a promoted field and the embedded field that promotes it, and the form does not reach through a pointer-embedded type, which still needs the embedded value spelled out.

### few-results

A function returns at most 3 results; past that, return {{.result_struct}}.

### grouped-interfaces

Two or more interfaces declared in one file go in a single `type ( ... )` block (`ungrouped-interfaces`), so the file's contracts read as one list.

- Forbidden: Two or more interface declarations in one file outside a single `type ( ... )` block.
- Check: No file declares 2+ interfaces outside one `type ( )` block.

### no-top-level-state

No mutable top-level state: a top-level declaration is {{.top_ok}}.
State that changes lives in {{.state_in}}, created once at startup and passed to whoever uses it; exempt: a module logger bound once, {{.exempt}}.

- Forbidden: {{.top_forbid}}.
- Check: No mutable top-level state.

### no-print

No {{.print}} in non-test code; log through the injected logger (see [[logging]]).

- Forbidden: {{.print}} in non-test code.

### await-owned

Await every {{.awaitable}}, or mark the deliberate fire-and-forget with {{.detach}} and a reason.

- Forbidden: An un-awaited {{.awaitable}}.
- Check: Every {{.awaitable}} is awaited or detached with a reason.

### deterministic-output

No output, hash or persisted file depends on the iteration order of {{.unordered}}: {{.order_fix}}.

- Forbidden: {{.leak}}.
- Check: Values collected from {{.unordered}} are sorted before they leave.

## Clauses: naming

### casing

Identifiers use {{.casing}}.

- Check: Casing rules followed.

### package-names

A {{.unit}} is named {{.unit_rule}}, never generic (`util`, `common`, `helpers`).

- Forbidden: A `util`/`common`/`helpers` {{.unit}}.
- Check: No generic {{.unit}} name.

### acronyms

Spell acronyms in capitals: {{.acronyms}}.

- Forbidden: {{.bad_acronyms}} casing.
- Check: Acronyms cased correctly.

### no-stutter

Do not stutter: write {{.stutter_good}}, not {{.stutter_bad}}.

- Forbidden: Stuttering names ({{.stutter_bad}}).
- Check: No stuttering names.

### file-names

Files are {{.file_name}}.

### colocated-tests

Colocate tests as {{.test_file}} next to {{.source_file}}.

### no-single-letter

No identifier is a single letter: {{.single_scope}}.
A short abbreviation (`srv`, `row`, `idx`) is fine; only {{.exempt_names}} {{.exempt_verb}} exempt.

- Forbidden: A single-letter identifier.

### port-names

Name a consumer-declared port for its role (`Repository`, `Store`, `Resolver`, `Sender`), never a generic `Port`.

### no-get-prefix

A getter carries no {{.get}} prefix ({{.getter}}); reserve {{.predicates}} for boolean-returning predicates.

- Forbidden: A {{.get}}-prefixed getter.

### bool-questions

A boolean variable or field name reads as a true/false question: {{.bool_names}}.

- Forbidden: A boolean not named as a question.

### unique-type-names

Give an exported type a name unique to its package: a qualifier plus a role suffix (`Request`, `Response`, `Query`, `Result`, `Row`, `Item`, `Entry`) declared in 3 or more packages (`type-name-collision`) is renamed after what it carries (`ListUsersResponse`, not `ListResponse`).

- Forbidden: `ListResponse`-style names declared in 3 or more packages.
- Check: No qualified-suffix type name in 3 or more packages.

### unit-in-name

A value crossing a JSON or interop boundary with an implicit unit (money, a scaled quantity) names the unit in its field ({{.unit_field}}).

## Clauses: imports

### three-blocks

Group imports into three blocks separated by one blank line, each sorted: {{.import_blocks}}.

- Forbidden: Mixed or unordered import groups.
- Check: Imports in three sorted groups.

### proto-alias

Alias proto packages `<service>v<n>` (e.g. `foov1`, `foov1grpc`) so generated stubs are visually distinct; enforce with `importas`.

- Forbidden: Unaliased proto imports that collide or read as generic names.
- Check: Proto aliased `<service>v<n>`.

### import-hygiene

Avoid aliases except for a real name collision; never alias {{.stdlib_unit}}.
No unused imports; no wildcard import ({{.wildcard}}) in production code.

- Forbidden: Aliasing {{.stdlib_unit}}.
- Forbidden: An unused import or a wildcard import ({{.wildcard}}).

## Clauses: types

### named-structs

Cross a boundary with {{.typed}}; {{.raw_map}} stays at the raw I/O edge, translated once.

- Forbidden: {{.raw_map}} crossing a boundary.
- Check: Boundaries carry {{.typed}}.

### consumer-ports

Declare an interface in the consumer {{.unit}} with the smallest {{.members}} set it needs; accept {{.interfaces}}, return concrete {{.values}}.

- Check: Interfaces declared consumer-side and small.

### ireturn

Returning an interface from a public function requires a documented justification (the `ireturn` linter allows `error`, `empty`, `stdlib`, `generic`, `anon`).

- Forbidden: Interface returns from public functions without an `ireturn` exception.
- Check: Public functions return concretes or carry an `ireturn` exception.

### closed-variants

Model a closed set of variants as {{.variants}}, never {{.not_variants}}.

- Forbidden: An FSM object for a closed variant set.
- Check: A closed variant set is {{.variants_check}}.

### composition

Prefer composition over inheriting behavior ({{.inherit}}).

### domain-scalars

Wrap a domain scalar (an id, a code) in {{.named}}, not a bare {{.bare}}, across a boundary; money is {{.money}}.

- Forbidden: A bare {{.bare}} for a domain scalar.
- Check: Domain scalars are named types.

### field-groups

Three or more fields with one prefix, parallel `Old*`/`New*` field sets, or a field group repeated in another {{.shape}} are one named composable {{.shape}}; {{.reuse}}, never rename only to drop the prefix.

### generic-params

Put the type parameter on the type, or on a package-level function, in that order; a generic method (Go 1.27) is the last resort and [[types#generic-methods]] sets its bar.
If the parameter is fixed for a value's whole life, it belongs on the type (`Set[Item]`) and the methods stay ordinary.
If the operation relates two independent parameters, it is a package-level generic function (`slices.Collect`-shaped) - the form the standard library uses, and the one a caller can pass around as a value.

- Forbidden: A generic method where a type parameter on the type, or a package-level generic function, expresses the same operation.
- Forbidden: A generic method whose type parameter is fixed for the value's whole life - it belongs on the type.
- Check: Generic operations are a parameterised type or a package-level generic function by default.

### generic-methods

A generic method is never required.
Go scopes visibility to the package, so a function beside the type reaches the same unexported state a method does; anything a generic method computes, a same-package generic function computes too.
All a method buys is call-site form - `set.Map(transform)` over `Map(set, transform)` - and that is the whole of its case.
Spend it only where the type parameter varies per call on an already-constructed value and the type is built to read fluently.
The form is paid for dearly: an interface cannot declare a generic method, so the operation leaves the port model entirely - no consumer-side interface can declare it ([[types#consumer-ports]]), no test can fake it behind one, no decorator can wrap it, and every caller is pinned to the concrete type.
An operation that must be reachable through a port is disqualified outright, however well it reads as a method.

- Forbidden: Designing a port around an operation that needs a generic method - an interface cannot declare one.
- Check: A generic method appears only where the type parameter varies per call, and nothing reachable through a port uses one.

### whole-compare

Compare a value type whole: {{.whole}}, never a field-comparison chain ({{.chain_ops}}).

- Forbidden: A field-comparison chain ({{.chain_ops}}).
- Check: Value types compared whole.

### immutable-values

Give an immutable value type {{.immutable}}.

- Forbidden: A mutable class for a value type with no mutable field.
- Check: Immutable value types: {{.immutable}}.

## Clauses: flag-arguments

### no-flag-param

A {{.bool}} parameter that selects one of two behaviors becomes {{.enum_param}} or two named functions.

- Forbidden: A behavior-selecting flag parameter.
- Check: No behavior-selecting flag parameters.

### no-output-arg

A function returns the new value; it never takes {{.out_param}} just to write a result back.

- Forbidden: An output argument.

### small-arity

Past the `complexity` limit on parameters passed by position (5, or 4 on the strict preset), take {{.param_object}} so call sites read by field name, not position.

### no-variadic-index

Never index {{.variadic}} positionally ({{.variadic_ex}}); take {{.options}}, or range over the values.

- Forbidden: Positional indexing of {{.variadic}}.

### command-error-only

A command function returns only {{.cmd_result}}; do not add a parameter to also smuggle a status out (see [[command-query-separation]]).

## Clauses: named-returns

### defer-results

Name the results when a `defer` reads or writes them: a rollback that folds its error into the result, a `recover` that turns a panic into an error, a span that records the returned error.
Without a name the `defer` cannot reach the value at all.

- Forbidden: A `defer` that must touch the result of a function whose results are unnamed.
- Check: Results are named wherever a `defer` reads or writes them.

### same-type-results

Name results that share a type ({{.named_ex}}) so the names, not the order, tell them apart.

### api-result-names

Name the result when the signature alone would not say what comes back at an API boundary - `(claims *Claims, err error)` over `(*Claims, error)`.
Godoc shows the signature, not the body.

- Check: API-boundary results the type does not explain are named.

### redeclare

Assign a result, never re-declare it: a `:=` that names a parameter, a receiver, or a named result reassigns it silently, because Go puts all of them in the function's own block.
Declare the genuinely new variable with `var` above and assign with `=`, so the reassignment is visible: `var span trace.Span` then `ctx, span = tracer.Start(ctx, "...")`.

- Forbidden: A `:=` that re-binds a parameter, a receiver, or a named result - use `var` plus `=`.
- Check: No `:=` re-binds a parameter, a receiver, or a named result.

### naked-return

Return values explicitly.
A named result documents; it does not license a naked `return` outside a short function (`nakedret`).

- Forbidden: A naked `return` outside a short function (`nakedret`).
- Check: Every `return` is explicit outside short functions.

### accumulator

Do not name a result merely to pre-declare a working variable for the body.
A name assigned in ten places and returned once is an accumulator wearing a result's clothes - declare it in the body instead.

- Forbidden: Results named only to pre-declare body variables, or to shorten a `return`.
- Check: No result named only to pre-declare a body variable.

## Clauses: safety

### typed-nil

Never return a typed nil pointer through an interface-typed return (`error` or otherwise); return the untyped `nil` literal explicitly instead of a nil `*T` variable boxed into the interface.

- Forbidden: A typed nil pointer (`*T`) returned through an `error` or interface return.
- Check: Nil interface returns use the untyped `nil` literal, not a nil `*T` variable.

### loop-defer

Never place a `defer` inside a `for`/`range` loop body; extract the loop body into its own function (or an immediately-invoked closure) so the deferred call fires at the end of each iteration instead of accumulating until the enclosing function returns.

- Forbidden: A `defer` inside a `for`/`range` loop body.
- Check: No `defer` in a loop body; per-iteration cleanup is its own function.

### close-what-you-open

Close a file in the function that opens it, on every path out of it, or hand it to one clear owner
(`unclosed-resource`).

- Forbidden: A file opened and never closed.
- Check: Every opened file has a release that runs on the error path too.

### no-live-view

Hand out an internal {{.collection}} as {{.view}} or a copy, never the live one.

- Forbidden: {{.alias_forbid}}.
- Check: {{.alias_check}}

### retained-substring

Copy a small string or byte slice out of a much larger one with `strings.Clone`/`bytes.Clone` whenever the small value outlives the large one - stored on a struct, put in a cache, appended to a long-lived slice.
A substring shares its source's backing array, so retaining ten bytes of a ten-megabyte response body keeps all ten megabytes reachable; the symptom is unexplained heap growth far from the slicing site, never a failure where the slice was taken.
Slicing for immediate use inside the same call needs no clone.

- Forbidden: Retaining a sub-slice of a much larger buffer past its useful life without `strings.Clone`/`bytes.Clone`.
- Check: Retained substrings and sub-slices are cloned, not aliased.

### narrowing

Bounds-check a narrowing integer conversion against the target range before converting.

- Forbidden: An unchecked narrowing conversion.
- Check: Narrowing conversions are bounds-checked against the target range.
