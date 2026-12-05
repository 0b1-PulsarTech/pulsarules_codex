---
id: dart-style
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
---

# Dart style

> Dart naming (packages, files, identifiers), three-group imports (`dart:`, `package:`, relative),
> `const` constructors on immutable value types, `sealed` hierarchies for a closed set of variants,
> and no `dynamic` anywhere - `Object?` plus one cast at the boundary instead.

Applies to: every `.dart` file in a project where Dart is the authorial language and a non-Dart shell
(for example SvelteKit) only hosts it. The Dart analogue of [[effective-go]] and [[naming]].

{{define "when"}}
- Writing or editing any `.dart` file.
- Naming a package, directory, file, class, or member.
- Writing or reviewing an import block.
- Choosing between `Object?` and `dynamic` at a JSON, JS-interop, or FFI boundary.
- Modeling a closed set of variants (a domain-error hierarchy, a result type, a panel state).
{{end}}

{{define "must"}}
1. Never write `dynamic`. A value whose type is not known until runtime is `Object?`; the code that
   receives it performs exactly one cast (or a `switch`/`is` check) at the boundary where the value
   enters typed Dart, and every line past that boundary is fully typed.
2. Group imports into three blocks, separated by one blank line, each block alphabetized: `dart:`
   (standard library) first, every `package:` import (pub.dev dependencies and this workspace's own
   packages alike) second, relative imports last. This is the order the `directives_ordering` lint
   checks. Multiple imports from the same package stay together with no blank line between them; a
   different package starts a new line in the same block, not a new block.
3. Give an immutable value type a `const` constructor and mark the class `@immutable`. A type with no
   mutable field and no reason to allocate more than one identical instance is a `final class` with a
   `const` constructor, not a mutable one constructed fresh every time.
4. Model a closed set of variants as a `sealed class` with each variant a `final class` extending it,
   never a payload-carrying enum or an open (non-`sealed`) base class standing in for one. Every
   `switch` over a `sealed` hierarchy is exhaustive: no `default` case, so the compiler forces every
   call site to handle a variant added later.
5. Package and directory names are lowercase, a single evocative word, no underscore, and carry no
   brand prefix (a retired prefix such as `tkt_` does not return). A value that crosses a JSON or
   JS-interop boundary with an implicit unit (money, a scaled quantity) carries that unit in its field
   name (`averageTicketMinor`), because a bare `number` on the other side of the boundary carries no
   scale of its own.
6. File names are `snake_case.dart`, matching the primary symbol the file defines; a
   `<name>_test.dart` colocates with `<name>.dart` (see [[dart-testing]]).
7. A file name the framework dictates is exempt from rule 6 and is never "corrected". SvelteKit
   discovers routes by file name, so `+page.server.dart`, `+layout.server.dart`, `+server.dart` and
   a `[id]/` dynamic-parameter directory are required spellings - renaming `+page.server.dart` to
   `page_server.dart` does not rename a route, it stops the route from loading at all. The same
   class covers `_app.tsx`, `[slug].tsx`, `__init__.py` and `Package.swift`.
8. Follow Effective Dart naming with Go's acronym casing ([[naming]]): `UpperCamelCase` types,
   `lowerCamelCase` members and variables, and an acronym kept in capitals (`ID`, `HTTP`, `URL`,
   `JWT`, `API`) as in `HTTPClient`, `userID`, `parseURL`, never `HttpClient`, `userId`, `parseUrl`.
   A getter carries no `get` prefix (`name`, not `getName`); a boolean variable, field
   or getter reads as a question (`isActive`, `hasChildren`, `canRetry`). No package or directory is
   named `util`, `common` or `helpers`, and a collaborator port is named for its role (`Repository`,
   `Sender`), not a generic `Port`.
9. Cross a boundary with a typed value: a record or a class, never a `Map<String, Object?>` handed
   to another package; a map stays at the raw JSON edge and is translated once. Wrap a domain scalar
   (identifier, code, email) in an `extension type` instead of passing a bare `String` or `int`.
10. Model an optional value with its non-null default (`0`, `''`, an empty list), and use `T?` only
    when "never set" must differ from the default. A list field of a JSON-bound class starts as
    `const []`, never `null`, so it serialises as `[]`.
11. No mutable top-level variable: a top-level declaration is `const`, or a `final` whose value is a
    literal. A `final` built by a call or a collection literal (a `RegExp`, a `Map`) is a Go
    `var re = regexp.MustCompile(...)` and is flagged the same way. State lives in a
    constructor-built object, a field or a parameter; process or page lifetime state carries a
    `pulsarules:process-lifetime <reason>` marker.
12. A boolean parameter that selects one of two behaviours becomes a named enum parameter or two
    named functions; a function never fills a collection or object passed in just to return a
    result, it returns the new value. Past three parameters, take a named parameter class or
    make them `required` named parameters.
13. Compare a value type whole: define `==` and `hashCode` once (or use a record) and write
    `got == want`, never a chain of field comparisons joined by `&&` or `||`. Hand out an internal
    collection as `List.unmodifiable(items)` or a copy, never the live list.
14. Use the newest fitting language feature: records, patterns, `switch` expressions, `sealed`
    classes, enhanced enums and `extension type`, over a hand-rolled equivalent.
15. Await every `Future`, or mark the deliberate fire-and-forget with `unawaited(...)` and a reason;
    cancel every `Timer` and `StreamSubscription` the object that started it owns when that object
    is disposed.
16. Run `dart format` on every changed `.dart` file before committing, and never hand-format; a
    file `dart format` would still rewrite is formatter drift (see [[formatter-drift]]).
{{end}}

{{define "examples"}}
Clauses 1 and 3 - `Object?` with one cast at the boundary, an immutable value type with a `const`
constructor (the Bad also shows clause 2's misordered imports).

Bad:

```dart
import 'package:acme/money.dart';
import 'dart:convert';

dynamic parse(String raw) => jsonDecode(raw);

class Price {
  Price(this.cents);
  int cents;
}
```

Good:

```dart
import 'package:meta/meta.dart';

sealed class DomainError {
  const DomainError();
}

final class InvalidPrice extends DomainError {
  const InvalidPrice();
}

@immutable
final class Price {
  const Price(this.cents);

  final int cents;
}

(Price?, DomainError?) parsePrice(Object? json) {
  if (json case {'cents': final int cents}) {
    return (Price(cents), null);
  }
  return (null, const InvalidPrice());
}
```

Clauses 8 to 15 - acronyms in capitals, a typed boundary value, a named enum instead of a flag, a
const top-level value, and a timer the owner cancels.

Bad:

```dart
import 'dart:async';

var retryLimit = 3;

Map<String, Object?> getHttpClient(bool secure) => {'secure': secure};

class Poller {
  Poller() {
    Timer.periodic(const Duration(seconds: 5), (_) {});
  }
}
```

Good:

```dart
import 'dart:async';

const retryLimit = 3;

enum Transport { plain, secure }

final class HTTPClientConfig {
  const HTTPClientConfig(this.transport);

  final Transport transport;
}

HTTPClientConfig httpClient(Transport transport) => HTTPClientConfig(transport);

class Poller {
  Poller() : _timer = Timer.periodic(const Duration(seconds: 5), (_) {});

  final Timer _timer;

  void dispose() => _timer.cancel();
}
```
{{end}}

{{define "forbidden"}}
- `dynamic` anywhere in application code, including a generic type argument. Where an external
  package's own public API leaves no other spelling for a type argument, the call site is isolated in
  its own file with a comment naming the package constraint - it is never a default choice, and never
  spreads past that one call site.
- An import block that mixes `dart:`, `package:` and relative origins in one paragraph, skips the
  blank-line separation between them, or leaves a block unsorted.
- A mutable class standing in for a value type that has no mutable field.
- A payload-carrying enum, or an open (non-`sealed`) class hierarchy, used where a closed set of
  variants is meant; a `default` case on a `switch` over a `sealed` hierarchy.
- A `tkt_`-prefixed or underscored package name; a scaled numeric value crossing a JSON/JS boundary
  with no unit named in its field.
- A `get`-prefixed getter, an acronym spelled in capitals, a `util`/`common`/`helpers` package.
- A `Map<String, Object?>` crossing a package boundary; a bare `String`/`int` for a domain scalar.
- A mutable top-level variable; a boolean flag parameter; a comparison chain over the fields of one
  value; a live internal list handed out.
- An un-awaited `Future` with no `unawaited` reason; a `Timer` or `StreamSubscription` its owner never
  cancels.
{{end}}

{{define "validation"}}
- [ ] No `dynamic` in the diff; every runtime-typed value is `Object?` cast once at its boundary.
- [ ] Imports are three blank-line-separated, alphabetized groups: `dart:`, then all `package:`,
  then relative.
- [ ] Immutable value types are `@immutable` with a `const` constructor.
- [ ] A closed variant set is `sealed`, every variant `final`, every `switch` over it exhaustive with
  no `default`.
- [ ] Names follow Effective Dart (acronyms as words, no `get` prefix, booleans as questions); no
  `util`/`common`/`helpers` package; no mutable top-level variable.
- [ ] A boundary carries a record or class, not a raw map; an optional value has a non-null default;
  no boolean parameter selects a behaviour; a value type is compared whole.
- [ ] Every `Future` is awaited or `unawaited` with a reason; every `Timer` and `StreamSubscription`
  is cancelled by its owner.
- [ ] `dart format` prints no change for any changed `.dart` file.
- [ ] Package/directory names are lowercase, single-word, unprefixed; a boundary-crossing scaled value
  names its unit in the field.
- [ ] Files are `snake_case.dart`; a `_test.dart` colocates with the source file it tests.
- [ ] No framework-dictated file name (`+page.server.dart`, `[id]/`) was renamed to satisfy the
  `snake_case.dart` rule.
{{end}}
