# Go to Dart matrix

Go is the reference language: every Go rule and analyzer is listed with what Dart gets. Status:

- `NEUTRAL`: one language-neutral analyzer or rule covers Dart too.
- `DART`: a Dart-specific rule clause or analyzer covers it.
- `N/A`: does not apply to Dart, with the reason.
- `GAP`: applies, and no analyzer covers it yet; each is a follow-up in the list at the end.

Evidence: `RUN` means a Dart fixture was run through `pulsarules_cli governance` and the analyzer
reported it; `READ` means the analyzer's descriptor and capability needs were read (a Go-only
analyzer declares `Languages` or parses with `go/ast`). Dart helper capabilities cover functions,
params, blocks, else-after-exit, numbers, names, docs, imports, throws, calls, refs, results, test
functions and fingerprints. Rule clauses are grouped per rule file, not numbered one by one.

## Rules

| Go rule | Dart status |
| --- | --- |
| `effective-go` | DART `dart-style` (`#no-untyped`, `#no-top-level-state`, `#await-owned`); `NEUTRAL` early return and size via `complexity`; receivers, `iter.Seq`, `uuid` are `N/A` (Go stdlib) |
| `naming` | DART `dart-style` (`#acronyms`, `#casing`; Go acronym casing: `ID`, `HTTP`, `URL`) |
| `imports` | DART `dart-style` (`#three-blocks`); proto aliasing `N/A` |
| `types` | DART `dart-style` (`#named-structs`, `#closed-variants`); generic methods `N/A` (Dart interfaces can declare them) |
| `flag-arguments` | DART `dart-style` (`#no-flag-param`); variadics `N/A` (Dart has none) |
| `named-returns` | DART `dart-errors` 1 (positional record, error last; named only past 3 fields) and `dart-style` (`#no-flag-param`); `defer` clauses `N/A` |
| `safety` | DART `dart-style` (`#no-live-view`, unmodifiable view); nil interface, loop `defer`, substring retention, integer narrowing `N/A` (no such Dart semantics) |
| `comments`, `source-files`, `minimalism`, `command-query-separation`, `logging` | NEUTRAL, clauses are language-agnostic |
| `code-smells` | DART `dart-style` 11 (top-level state), 9, 13; analyzers below |
| `minimalism-go` | DART `dart-navigation` skill replaces `gopls`; thresholds via `complexity` |
| `go-strict` | `N/A` ports.go, role files and `regexp` (Go idiom); `NEUTRAL` no-else via `control-flow` `forbid_else` |
| `package-roles`, `code-placement-go*`, `code-placement-monorepo`, `code-placement-inner-modules` | DART `dart-placement` 1 to 5 and `code-placement` 5; Go layout `N/A` |
| `dependency-rule`, `dependency-rule-go` | NEUTRAL clauses; DART `dart-placement` 5; analyzer `arch-boundary` is `NEUTRAL` |
| `module-boundaries`, `dependency-injection`, `frameworks-as-plugins`, `interop`, `fitness-functions` | NEUTRAL principles apply through `dependency-rule`; Go wiring `N/A` |
| `errors` | DART `dart-errors` 1 to 7 |
| `logging-go` | `N/A` (`slog`); `logging` NEUTRAL |
| `concurrency` | DART `dart-style` 15; goroutines, contexts, `-race` `N/A`; `time-discipline` `NEUTRAL`; `context-discipline` `NEUTRAL` |
| `testing` | DART `dart-testing` 1 to 8 (hand fake up to 2 methods, generated mock past it); `synctest`, real-DB, `bufconn`, `goleak` `N/A` |
| `formatter-drift` | DART `dart-style` 16; analyzer `formatter-drift` is `NEUTRAL` (READ, the `dart` formatter name runs `dart format`) |
| `verification-go` | DART `dart-testing` 6 (`dart test`) and `verification` |
| `security` | `NEUTRAL` no secrets in logs; `secret-log` `NEUTRAL`; SQL, JWT and image clauses are conditional (`GAP` when the Dart code has a server, schema or image) |
| `authorization`, `config`, `startup`, `transport`, `eventing`, `database`, `http-clients`, `build` | conditional: `GAP`, no Dart clause or analyzer yet; each applies to any Dart code that has a server, pool, schema, outbound HTTP or a build, and is `N/A` only for code with none of them |
| `grpc`, `cli-commands` | DART analyzers `grpc-unknown-code` and `cli-exit-code` read Dart; the remaining clauses `N/A` |
| `l10n`, `commits`, `git-history`, `history-leak`, `process` rules | NEUTRAL, not language scoped |

## Analyzers

| Analyzer | Dart status |
| --- | --- |
| `file-size`, `text-markers`, `typographic-markers`, `top-of-file`, `big-comment`, `simplification-path`, `history-narration`, `workaround-comment`, `test-comment` | NEUTRAL (READ, extension lists include `.dart`) |
| `import-groups`, `single-letter-name`, `magic-number`, `control-flow`, `complexity`, `too-many-results`, `doc-comment` | NEUTRAL (RUN, each reported on the fixture) |
| `forbidden-token`, `forbidden-import`, `cross-package-clone`, `nolint-reason` | NEUTRAL (READ, capability or `ignore:` markers) |
| `forbidden-call` | NEUTRAL (RUN, a Dart fixture reports `Timer` and `Timer.periodic`) |
| `cli-exit-code`, `grpc-unknown-code` | NEUTRAL (READ, a Dart `exit` and `StatusCode.unknown` table entry) |
| `error-flow`, `missing-test-mirror`, `cross-package-src`, `directory-name`, `dart-syntax`, `dart-analyze` | DART |
| `top-level-dirs` | NEUTRAL (path based) |
| `commit-lint`, `commit-move-purity`, `commit-size`, `commit-order`, `branch-name`, `commit-author`, `root-commit`, `history-leak`, `generated-in-git`, `agent-tooling-files`, `foreign-source`, `tool-reference` | NEUTRAL (not per language; move purity has a Dart directive path and a relative-specifier path for TypeScript, JavaScript and Python) |
| `body-header-comment` | NEUTRAL (RUN, a Dart fixture with a two-line header in a function and a closure) |
| `naming` | NEUTRAL (RUN, Dart `names` carry the sibling, judged and type-derived roles) |
| `named-returns` | NEUTRAL (RUN, Dart record `signatures` results; a positional field with a name counts as named) |
| `shadowing` | NEUTRAL (RUN, Dart, TS, JS, Svelte and Python `scopes` fact; judged over names in order, closure parameters included, `ok` exempt; Go still reads `:=` from its AST) |
| `single-use-declaration` | NEUTRAL (RUN, Dart `declarations` fact with the owners of each private top-level variable) |
| `package-level-var` | NEUTRAL (RUN, Dart `declarations` fact; a `var` top-level is reported, `const` and `final` are not) |
| `field-chain-compare` | NEUTRAL (RUN, Dart `comparisons` fact; chains inside `operator ==` are not reported) |
| `package-file-count` | NEUTRAL (RUN, non-test, non-generated files per directory; the default extensions cover every language, `extensions` narrows) |
| `time-discipline` | NEUTRAL (RUN, Dart `calls` and `fields`; `Future.delayed`, `sleep` and a `DateTime Function()` field in `_test.dart`, `fakeAsync` bodies and `Duration.zero` yields exempt) |
| `context-discipline` | NEUTRAL (RUN, Dart `calls` bound to a handle: `Timer.periodic` and `listen`; released by `cancel`, a tear-off or a collection; a field is judged file-wide, a local in its function) |
| `secret-log` | NEUTRAL (RUN, Dart `calls` and `refs`; `print`, `debugPrint`, `log`, `stdout`/`stderr` writes and logger receivers, `_test.dart` skipped) |
| `type-name-collision` | NEUTRAL (RUN, Dart `names` of kind type, one package per directory, tests skipped) |
| `arch-boundary`, `import-cycle` | NEUTRAL (RUN, Dart imports resolved through pubspec roots into one directory graph) |
| `formatter-drift` | NEUTRAL (READ, `settings.go` maps the `dart` name to `dart format --output=none --show=changed`; `.dart` files are judged) |
| `git-init-without-branch` | NEUTRAL (RUN, Dart `calls` with the string items of a list literal argument; `_test.dart` only) |
| `variadic-index`, `ungrouped-interfaces` | N/A (Dart has no variadics and no interface grouping) |
| `pprof-labels`, `go-mod-*`, `build-tag-coverage`, `golangci-lint`, `lint-config-change`, `assertion-position` | N/A (Go toolchain, Go module files and `var _ I` assertions; `dart-analyze` is the lint delegate) |
| `file-role` | NEUTRAL (RUN, the `models` role: types named `*Request`, `*Response` or `*DTO` outside `models.dart`; `ports`: an `abstract interface class` outside `ports.dart`; `errors`: an `Err...` top-level built by an `...Error` or `...Exception` outside `errors.dart`) |
| `migration-dml`, `raw-ui-element`, `each-without-key`, `effect-only-assign` | N/A (SQL and Svelte files) |

## Analyzer gaps

Each needs a Dart fact in the helper (`internal/analyzer/syntax/dartsyntax`) and a neutral analyzer
change, never a Dart twin.

- The conditional service rules above (`authorization`, `config`, `startup`, `transport`,
  `eventing`, `database`, `http-clients`, `build`, SQL and JWT in `security`) need Dart clauses
  or analyzers before they stop being `GAP`.
