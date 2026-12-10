# `rules/`

Mandatory, enforceable rules for any project this repo governs - Go, Dart, Svelte, and
language-neutral alike. Each file describes one decision area; together they form the engineering
contract for any new or modified code. Rules are phrased as tool-agnostic principles; where a rule
is automateable, the `## Linters` section names the linter. A rule whose mechanics are specific to
one language ships as a sibling file (for example `dependency-rule` + `dependency-rule-go`) composed
alongside the neutral rule, never inlined into it.

Rules are grouped into themed subdirectories to reduce directory noise. The ID in each file's
frontmatter is the canonical reference - file location does not affect how skills compose rules.

## Generic section defines

Each rule/pattern body declares its sections as bare, generic `{{define}}` blocks on their own lines
(the preamble - H1, summary, `Applies to:` - stays as loose text above them):

```
{{define "when"}}
- A function returns an error.
{{end}}

{{define "must"}}
1. Return `(T, error)` as the last value ...
{{end}}
```

The canonical section keys are `when`, `catalog`, `must`, `recipe`, `approved`, `rejected`,
`examples`, `forbidden`, `validation`. The validator rejects any other define name (it would never
render). Bodies are logic-free named text rendered with `missingkey=error`.

## Merged composition

The skill's sidecar is the untitled orientation head - what the skill governs and when to reach for
it. The actionable synthesis is what follows: when a skill composes several rules/patterns, the
renderer's controller parses each body (one namespace per file, so the repeated `must`/`forbidden`
names do not collide) and **merges same-keyed sections** as the source detail, under a single
`## Applicable rules and patterns` parent (`### <Section>` then `#### <Name>`):

```
## Applicable rules and patterns

### Must

#### Effective Go subset
1. Format with the project formatter ...

#### Naming
1. MixedCaps for exported ...
```

A skill opts out with `no_merge: true` in `skills.yaml`, which instead groups by source first
(`### <Rule>` then `#### <Section>`). The same per-file generic names are the seam for future
multi-language variants.

## `style/` - how code looks and reads

| Rule                                         | Topic                                                          |
|----------------------------------------------|----------------------------------------------------------------|
| [effective-go.md](style/effective-go.md)     | Effective Go subset we enforce                                 |
| [comments.md](style/comments.md)             | Why-only own-line comments; no docstrings, banners, or history |
| [naming.md](style/naming.md)                 | Go naming for packages, types, files                           |
| [package-roles.md](../families/package-roles/go/package-roles.md)   | Role-suffixed package names (repo, ctrl, errs; test, fake, fix) |
| [imports.md](style/imports.md)               | Three-group import layout + aliasing                           |
| [types.md](style/types.md)                   | Named structs and small consumer interfaces                    |
| [minimalism.md](style/minimalism.md)         | Function-scope decision ladder                                 |
| [flag-arguments.md](style/flag-arguments.md) | No flag/output args; small arity                               |
| [go-strict.md](style/go-strict.md)           | Strict-profile Go clauses; wins over effective-go on strict    |

## `architecture/` - where code lives and how layers connect

| Rule                                                                             | Topic                                            |
|-----------------------------------------------------------------------------------|----------------------------------------------------|
| [code-placement.md](architecture/code-placement.md)                             | Language-neutral placement invariants (dependency direction, non-API code, capability naming, entry-point separation) |
| [code-placement-go.md](architecture/code-placement-go.md)                       | Go concrete map: single-module cmd/internal/pkg  |
| [code-placement-go-service.md](../families/code-placement-go-service/go/code-placement-go-service.md)       | Go concrete map: single-service layout add-on     |
| [code-placement-monorepo.md](architecture/code-placement-monorepo.md)           | Go concrete map: monorepo variant                |
| [code-placement-inner-modules.md](architecture/code-placement-inner-modules.md) | Go concrete map: inner-modules variant           |
| [dart-placement.md](architecture/dart-placement.md)                             | Dart concrete map: pubspec workspace variant      |
| [raw-ui-element.md](architecture/raw-ui-element.md)                             | Raw UI elements live only in atoms               |
| [svelte5-reactivity.md](architecture/svelte5-reactivity.md)                       | Svelte 5 runes: derive, key, split, hoist        |
| [sveltekit-ssr-hydration.md](architecture/sveltekit-ssr-hydration.md)           | SvelteKit loads, actions and payload size        |
| [dependency-injection.md](architecture/dependency-injection.md)                 | Constructor-based DI; bootstrap is the switchboard |
| [dependency-rule.md](architecture/dependency-rule.md)                           | Inward-only layer dependencies                   |
| [fitness-functions.md](architecture/fitness-functions.md)                       | Architecture invariants as automated CI checks   |
| [frameworks-as-plugins.md](architecture/frameworks-as-plugins.md)               | Frameworks/DB/web as details behind ports        |
| [interop.md](architecture/interop.md)                                           | Cross-module calls via facades                   |
| [module-boundaries.md](architecture/module-boundaries.md)                       | Cohesion, coupling, and the main sequence        |
| [transport.md](architecture/transport.md)                                       | Transport-agnostic use cases                     |

## `domain/` - Go runtime behavior and cross-cutting concerns

| Rule                                                                   | Topic                                           |
|------------------------------------------------------------------------|--------------------------------------------------|
| [authorization.md](domain/authorization.md)                           | Bitwise reflection-free permissions            |
| [command-query-separation.md](domain/command-query-separation.md)     | Commands return error; queries side-effect-free |
| [concurrency.md](domain/concurrency.md)                               | Goroutine ownership, `context` discipline      |
| [config.md](domain/config.md)                                         | Typed `Config` via a config loader             |
| [errors.md](domain/errors.md)                                         | Sentinel errors, `%w` wrapping                 |
| [dart-errors.md](domain/dart-errors.md)                               | Dart: return a result, no recoverable throw    |
| [ts-errors.md](domain/ts-errors.md)                                   | TS: return a result, no recoverable throw      |
| [logging.md](domain/logging.md)                                       | `log/slog` structured logging                  |
| [security.md](domain/security.md)                                     | Secrets, validation, JWT, SQL, containers      |
| [startup.md](domain/startup.md)                                       | Zero side effects in `init()`                  |

## `infra/` - specific infrastructure and tooling

| Rule                                         | Topic                                            |
|----------------------------------------------|--------------------------------------------------|
| [build.md](../families/build/go/build.md)                   | CGO-free build; Taskfile; reproducible codegen   |
| [cli-commands.md](infra/cli-commands.md)     | Dry-by-default CLI commands; --apply; exit 0/1/2 |
| [database.md](infra/database.md)             | ent schema + sqlc queries + Atlas migrations     |
| [eventing.md](infra/eventing.md)             | Transactional outbox for cross-boundary effects  |
| [grpc.md](../families/grpc/go/grpc.md)                     | Consuming/serving gRPC against a proto module    |
| [http-clients.md](infra/http-clients.md)     | One outbound HTTP gateway; per-request timeouts  |

## `process/` - engineering habits and code health

| Rule                                         | Topic                                                       |
|----------------------------------------------|-------------------------------------------------------------|
| [agent-tooling-files.md](../families/agent-tooling-files/any/agent-tooling-files.md) | AI tooling files are never committed                  |
| [foreign-source.md](../families/foreign-source/any/foreign-source.md) | Forbidden languages are not tracked                   |
| [generated-in-git.md](../families/generated-in-git/any/generated-in-git.md) | CI-generated code is never staged                  |
| [code-smells.md](../families/code-smells/go/code-smells.md)     | Smell catalog + Go-linter remedies                          |
| [commits.md](../families/commits/any/commits.md)             | Emoji-prefixed Conventional Commits                         |
| [formatter-drift.md](../families/formatter-drift/go/formatter-drift.md) | A changed Go file is already gofumpt and golines clean |
| [lint-config-change.md](../families/lint-config-change/any/lint-config-change.md) | A weakened lint config states why in the commit body |
| [commit-author.md](../families/commit-author/any/commit-author.md) | Commits carry the configured author email                   |
| [history-leak.md](../families/history-leak/any/history-leak.md)   | No private term in a published blob or message              |
| [root-commit.md](../families/root-commit/any/root-commit.md)     | The root commit subject is the configured one               |
| [testing.md](process/testing.md)             | Colocated table-driven tests; real-DB integration tests     |

## Families

A rule that states one concept for several languages is not written here. It lives under
[`../families/`](../families/README.md) as a shared `base.md` plus one folder per language, and the
loader synthesizes the language rules into the index. A family rule has no file in this tree, keeps
its `rules/...` path as `Rule.Path`, and composes into skills like any other rule. A hand rule and a
family rule MUST NOT share an ID.

## How rules relate to skills

Rules are the knowledge; skills are generated. A skill composes one or more rules (and patterns) -
see `skills.yaml` and `pulsarules_cli list skills`. Multiple rules can collapse into one
capability skill (e.g. `effective-go` + `naming` + `imports` + `types` -> `go-style`).
