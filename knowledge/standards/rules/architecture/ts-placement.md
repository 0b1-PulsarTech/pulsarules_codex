---
id: ts-placement
name: Code placement - TypeScript workspace
go_counterpart: code-placement-go
description: A TypeScript workspace of packages under packages/<name>/, each exposing one public entry src/index.ts through the package.json exports map with everything else an implementation detail, an executable in its own bin/, and a business capability keeping one name across every package and transport it touches. The TypeScript concrete instantiation of code-placement.
tags:
    - typescript
    - layout
---

# Code placement - TypeScript workspace

> A package workspace: the root `package.json` lists every member under `workspaces`; each member is
> `packages/<name>/`, exposing exactly one public entry `src/index.ts` named in its `exports` map,
> everything else under `src/` staying an implementation detail; an executable entry point lives in
> that package's own `bin/`, never in `src/`; a business-capability directory carries the same name
> in every package and transport layer that touches it.

Applies to: a TypeScript, JavaScript or SvelteKit project organised as a workspace of one or more
packages under `packages/`; a single SvelteKit app reads `src/lib/` as its one package. The
TypeScript concrete instantiation of [[code-placement]]'s language-neutral invariants and the
counterpart of [[code-placement-go]]'s `cmd/`, `internal/`, `pkg/` map; see [[dart-placement]] for
the Dart one. Test placement follows [[ts-testing]]; naming and imports follow [[ts-style]].

{{define "when"}}
- Creating a new package inside a TypeScript workspace.
- Deciding whether a new file belongs in a package's public entry or its internals.
- Adding to or reviewing a package's `exports` map or its entry file.
- Adding an executable (a relay, a codegen tool) to a package.
- Naming a business-capability directory shared across packages or transports.
{{end}}

{{define "must"}}
1. New code goes only in the base top-level set: `packages/`, `src/` (a single-app project),
   `build/`, `tools/` and `docs/`, plus what the active layout adds. No other new top-level
   directory.
2. Every workspace member is `packages/<name>/`, listed in the root `workspaces` field, with its
   own `package.json`; a sibling dependency is declared with the workspace protocol
   (`"@acme/billing": "workspace:*"`), never a registry version range.
3. A package exposes exactly one public entry, `src/index.ts`, named in `package.json` `exports`
   - an explicit `export { Invoice } from "./invoice/invoice"` line for what it publishes.
   Everything else under `src/` is an implementation detail: [[code-placement]]'s non-API-code
   invariant, which Go's compiler enforces for `internal/` and which here the `exports` map
   enforces, because the resolver refuses any subpath it does not list. Never import another
   package's `src/...` path or reach past its entry. A second entry is justified only for a
   genuinely separate boundary the first would force on every consumer (a server-only surface
   split into its own subpath), never as a second dumping ground.
4. In a SvelteKit app, `src/lib/` is the package and `$lib` its entry alias; code that must stay
   server-side lives under `src/lib/server/`, which the framework refuses to bundle into the
   client, and `src/routes/` is the composition root that wires `$lib` together, the role Go's
   `cmd/<binary>` plays. A route reads `load()` data and navigates; domain code never does.
5. An executable entry point (a relay process, a codegen tool) lives at that package's own
   `bin/<tool>.ts`, declared in `package.json` `bin`, wiring the package's public API together;
   [[code-placement]]'s entry point, kept separate from the library code it wires. A library
   never starts a server or runs a migration.
6. `build/` holds Dockerfiles and entrypoints, never schema, migrations or codegen; `tools/`
   (lint config, codegen) is never a runtime dependency. Schema and migration files live in the
   one location the active layout names, never in two.
7. A business capability gets one directory name, reused identically under every package's
   `src/<capability>/` it touches and in the transport-layer route name for that capability, so
   one search finds every layer of a feature; never a framework or technical-layer name.
8. Dependency direction across packages is one-way and stated once (for example
   `web -> transport -> domain`), and checked by the project's import-boundary lint
   (`no-restricted-paths`); a domain package importing a transport or UI-framework package is the
   violation [[dependency-rule]] forbids in the abstract.
9. No directory holds more than 10 source files of one concern: split along a real responsibility
   seam (the deletion test), never by renaming or merging unrelated files to fit the cap, the
   `package-file-count` rule of [[code-placement-go]].
{{end}}

{{define "examples"}}
Clause 3 - one public entry; everything else under `src/`, never reached through another package's
path.

Bad:

```ts
import { Invoice } from "@acme/billing/src/invoice/invoice";
```

Good:

```json
{
  "name": "@acme/billing",
  "exports": { ".": "./src/index.ts" }
}
```

```ts
// packages/billing/src/index.ts
export { Invoice } from "./invoice/invoice";
export type { InvoiceRepository } from "./invoice/invoice_repository";
```

```ts
// packages/web/src/checkout/checkout_page.ts
import { Invoice } from "@acme/billing";
```

Clause 5 - an executable wires the library; the library starts nothing.

```ts
// packages/relay/bin/relay.ts
import { Relay, loadConfig } from "../src/index";

const [config, error] = loadConfig(process.env);
if (error !== null) {
  process.exit(1);
}
await new Relay(config).run(AbortSignal.timeout(60_000));
```
{{end}}

{{define "forbidden"}}
- A new top-level directory outside the base set and the active layout's set.
- An import of another package's `src/...` path, or a package with no `exports` map forcing every
  consumer to deep-import.
- A cross-package dependency pinned as a registry version range instead of `workspace:*`.
- An executable's top-level code under `src/` instead of `bin/`; a library that starts a server or
  runs a migration.
- Server-only code outside `src/lib/server/` in a SvelteKit app; `load()` data read below the
  route.
- Schema, migrations or codegen under `build/`; a tool under `tools/` imported at runtime.
- The same business capability spelled differently across the packages and transports it spans.
- A domain package depending on a transport or UI-framework package.
{{end}}

{{define "validation"}}
- [ ] New files live under the base top-level set or the active layout's set.
- [ ] Every workspace member is under `packages/<name>/`, listed in `workspaces`, linked with
  `workspace:*`.
- [ ] Each package publishes from one `src/index.ts` through its `exports` map; no cross-package
  `src/...` import.
- [ ] Server-only SvelteKit code lives under `src/lib/server/`.
- [ ] An executable lives under `bin/`; a library starts nothing.
- [ ] A shared capability uses one name across every package and transport.
- [ ] The import-boundary lint shows no reverse-direction package import.
{{end}}
