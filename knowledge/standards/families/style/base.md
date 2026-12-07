---
family: style
languages: [go]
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

Pick value or pointer receivers and apply consistently per type.
Design zero values to be safe.

- Forbidden: Mixed value/pointer receivers on one type.
- Check: Receivers consistent; zero values safe.

### any-spelling

Use `any`, never `interface{}`.

- Forbidden: `interface{}` instead of `any`.
- Check: `any` used.

### no-untyped

Never write {{.untyped}}.
A value of unknown runtime type is {{.opaque}}, narrowed once at the boundary where it enters typed code ({{.narrow}}); every line past it is fully typed.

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
{{.top_bad}} is a hidden global that every importer shares.
State lives in {{.state_in}}; exempt: {{.exempt}}.

- Forbidden: {{.top_forbid}}.
- Check: No mutable top-level state.

### no-print

No {{.print}} in non-test code; log through the injected logger (see [[logging]]).

- Forbidden: {{.print}} in non-test code.

### await-owned

Await every {{.awaitable}}, or mark the deliberate fire-and-forget with {{.detach}} and a reason.

- Forbidden: An un-awaited {{.awaitable}}.
- Check: Every {{.awaitable}} is awaited or detached with a reason.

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

### framework-names

A file name {{.framework}} dictates is exempt from the file-name rule and never "corrected": {{.dictated}}.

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
A bare role name (`Analyzer`, `Result`) is not a collision.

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
