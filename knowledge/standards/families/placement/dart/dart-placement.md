---
id: dart-placement
target: rules/architecture/dart-placement.md
name: Code placement - Dart pubspec workspace
go_counterpart: code-placement-go
description: A pubspec workspace (root pubspec.yaml workspace field) of Dart packages under packages/<name>/, each exposing one public barrel lib/<name>.dart that exports selected lib/src/** files, everything else in lib/src/ an implementation detail; an executable entry point lives in that package's own bin/, never lib/; a business-capability directory keeps one name across every package/transport it touches. The Dart concrete instantiation of code-placement.
tags:
    - dart
    - layout
analyzers:
    - cross-package-src
---

# Code placement - Dart pubspec workspace

> A pubspec workspace: each member is `packages/<name>/` with one public barrel `lib/<name>.dart`
> exporting selected `lib/src/**` files; executables live in `bin/`; a capability keeps one name
> across packages and transports.

## Words

- scope: a Dart project organized as a pubspec workspace (Dart 3.6+ `workspace:` field), one or more packages under `packages/`
- lang: Dart
- counterpart: the Go concrete maps, [[code-placement-go]], [[code-placement-monorepo]] and [[code-placement-inner-modules]]
- test: [[dart-testing]] (`test/` mirrors `lib/src/`, dropping the `src/` segment)
- style: dart-style
- base_dirs: `packages/`, `build/`, `tools/` and `docs/`
- exe: at that package's own `bin/<tool>.dart`
- wires: the package's `lib/` API
- build_holds: Dockerfiles and entrypoints
- tools: lint config, codegen
- surface: exactly one public barrel at `lib/<name>.dart`: a `library;` directive plus explicit `export 'src/....dart';` lines for what it publishes
- enforced: kept under `lib/src/`
- private: `package:<name>/src/...` path
- member: `packages/<name>/`, listed in the root `pubspec.yaml`'s `workspace:` field; each member has its own `pubspec.yaml` with `resolution: workspace`, and depends on siblings by relative `path:`, never a pub.dev version range
- member_check: under `packages/<name>/`, listed in the root `workspace:` field
- unit: directory
- files: source files
- cap_unit: directory
- cap_path: each package's `lib/src/<capability>/`
- route: route/module
- dep_check: `dart pub deps --json` per package
- factory: factory function
- concrete: the concrete class

## Applies to

## When

- Creating a new package inside a Dart pubspec workspace.
- Deciding whether a new Dart file belongs in `lib/` or `lib/src/`.
- Adding to or reviewing a package's public export barrel.
- Adding an executable (a relay, a codegen tool) to a Dart package.
- Naming a business-capability directory shared across packages or transports.

## Clauses

### top-level-dirs

### executable-entry

Forbidden: An executable's `main()` under `lib/` instead of `bin/`.

Check: An executable lives under `bin/`, not `lib/`.

### build-tools-dirs

### schema-location

### app-tree

Override: Unless the active layout fixes the tree, a package's layout is `lib/src/{bootstrap,domain,infra,transport}/<capability>/`; `bootstrap/` is the composition root.
Why: Go's `internal/` map, in Dart's `lib/src/` words.

### public-surface

Override: A package exposes exactly one public barrel at `lib/<name>.dart`: explicit `export 'src/....dart';` lines for what it publishes.
Everything else stays under `lib/src/`, never imported by another package (`package:<name>/src/...`).
A second barrel is justified only for a genuinely separate boundary (a `dart:js_interop` surface in `lib/route.dart`), never as a second dumping ground.
Why: Dart's non-API guard is the `lib/src/` convention, so the import ban and the barrel read as one rule.

Forbidden: A package with no exported public symbols, forcing consumers into `lib/src/...`.

Check: Each package exports from one `lib/<name>.dart` barrel; no cross-package `lib/src/...` import.

### workspace-member

Forbidden: A cross-package dependency pinned as a pub.dev version range instead of a relative `path:`.

### file-cap

Override: Split a directory past 10 source files along a real responsibility seam (the deletion test); never rename or merge files to fit the cap, a ceiling, not a target.
Why: [[code-placement]] clause 5 already states the cap, so Dart carries only the ceiling rule.

### capability-name

### dependency-direction

Override: Package dependency direction is one-way and stated once (`web -> transport -> domain`), checked by `dart pub deps --json`; a reverse import, or an unneeded UI-framework import, violates [[dependency-rule]].
Why: Dart's rule also names the unneeded UI-framework import.

### repo-constructor
