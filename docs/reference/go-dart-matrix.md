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

## Family concepts

The rules generated from `knowledge/standards/families` carry one status per concept and language,
read from the family sources: `slot` (the base text, no language line), `Fact`, `Override`, `N/A`,
`See`, and `Go-only` (a Go concept every other language marks `N/A`). `-` means the language is not
in the family. Regenerate with `UPDATE_GOLDEN=1 go test ./knowledge -run TestMatrixDoc`.

<!-- BEGIN GENERATED: family matrix (UPDATE_GOLDEN=1 go test ./knowledge -run TestMatrixDoc) -->
| Family | Concept | go | typescript | python | dart |
| --- | --- | --- | --- | --- | --- |
| concurrency | owner | slot | Fact | Fact | Fact |
| concurrency | cancel-param | slot | Fact | Override | slot |
| concurrency | propagate | Fact | slot | Fact | Fact |
| concurrency | fan-out | slot | Override | Fact | Override |
| concurrency | worker-loop | slot | slot | Fact | slot |
| concurrency | process-lifetime | Fact | slot | slot | slot |
| concurrency | queue-ownership | Fact | Override | Fact | Override |
| concurrency | shared-state | Fact | Override | Fact | Override |
| concurrency | supervisor-recover | slot | slot | Fact | slot |
| concurrency | race-proof | slot | N/A | Override | N/A |
| concurrency | outlive-cancel | slot | Override | slot | Override |
| concurrency | hand-off | slot | Override | slot | Override |
| concurrency | outlive-ctx | slot | See | Override | See |
| concurrency | context-key | slot | slot | Fact | slot |
| concurrency | bounded-fanout | Fact | slot | slot | slot |
| concurrency | cancel-cleanup | Fact | slot | slot | slot |
| concurrency | cancel-cause | Fact | slot | Fact | slot |
| concurrency | timer-owner | Fact | Fact | Fact | Fact |
| concurrency | effect-cleanup | N/A | Fact | N/A | N/A |
| errors | result-form | slot | Fact | Fact | Fact |
| errors | named-option | N/A | slot | slot | slot |
| errors | one-side-set | slot | Fact | Fact | Fact |
| errors | caller-checks | Fact | Fact | Fact | Fact |
| errors | catch-at-boundary | N/A | slot | Fact | slot |
| errors | no-silent-swallow | slot | slot | slot | slot |
| errors | raise-only-boot | Fact | Fact | Fact | Fact |
| errors | wrap-with-cause | Fact | Fact | Fact | slot |
| errors | wrap-adds-context | Fact | Fact | Fact | Fact |
| errors | match-by-kind | slot | slot | slot | slot |
| errors | closed-error-type | Override | slot | slot | slot |
| errors | status-at-transport | Fact | slot | slot | slot |
| errors | join-multiple | slot | slot | slot | slot |
| errors | standard-error-only | slot | Go-only | Go-only | Go-only |
| errors | message-shape | slot | slot | slot | slot |
| errors | log-once | slot | slot | slot | slot |
| errors | named-result | N/A | slot | slot | Fact |
| errors | named-check | N/A | slot | slot | slot |
| placement | top-level-dirs | slot | slot | slot | slot |
| placement | executable-entry | slot | slot | Fact | slot |
| placement | build-tools-dirs | slot | slot | slot | slot |
| placement | schema-location | Fact | slot | slot | slot |
| placement | app-tree | Override | Override | Override | Override |
| placement | public-surface | Override | Fact | Fact | Override |
| placement | workspace-member | Override | slot | slot | slot |
| placement | file-cap | Override | Fact | Fact | Override |
| placement | capability-name | See | slot | slot | slot |
| placement | dependency-direction | See | slot | Fact | Override |
| placement | repo-constructor | slot | slot | slot | slot |
| style | format | slot | slot | slot | slot |
| style | early-return | Fact | slot | slot | slot |
| style | file-size | See | slot | slot | slot |
| style | dead-code | See | slot | slot | slot |
| style | comment-checks | slot | Go-only | Go-only | Go-only |
| style | newest-feature | Fact | slot | slot | slot |
| style | receivers | slot | Go-only | Go-only | Go-only |
| style | any-spelling | slot | Go-only | Go-only | Go-only |
| style | no-untyped | N/A | Fact | Fact | slot |
| style | compile-assert | slot | Go-only | Go-only | Go-only |
| style | no-shadow-naked | Fact | slot | slot | slot |
| style | infer-generics | Fact | slot | N/A | slot |
| style | no-simple-regexp | Fact | slot | slot | slot |
| style | optional-zero | Fact | slot | slot | slot |
| style | json-empty-list | Fact | slot | slot | slot |
| style | promoted-field | slot | Go-only | Go-only | Go-only |
| style | few-results | Fact | N/A | slot | N/A |
| style | grouped-interfaces | slot | Go-only | Go-only | Go-only |
| style | no-top-level-state | Override | slot | slot | slot |
| style | no-print | slot | slot | Fact | slot |
| style | await-owned | N/A | Fact | Override | Override |
| style | deterministic-output | Fact | N/A | slot | slot |
| style | casing | slot | slot | slot | slot |
| style | package-names | slot | slot | slot | slot |
| style | acronyms | slot | slot | slot | slot |
| style | no-stutter | Fact | N/A | Fact | N/A |
| style | file-names | slot | Fact | Fact | Fact |
| style | colocated-tests | slot | N/A | N/A | Fact |
| style | no-single-letter | Fact | slot | slot | slot |
| style | port-names | Fact | slot | slot | slot |
| style | no-get-prefix | slot | slot | slot | slot |
| style | bool-questions | Fact | slot | slot | slot |
| style | unique-type-names | slot | Go-only | Go-only | Go-only |
| style | unit-in-name | slot | slot | slot | slot |
| style | three-blocks | Fact | slot | slot | Fact |
| style | proto-alias | slot | Go-only | Go-only | Go-only |
| style | import-hygiene | slot | slot | slot | slot |
| style | named-structs | slot | slot | slot | slot |
| style | consumer-ports | Fact | slot | Fact | slot |
| style | ireturn | slot | Go-only | Go-only | Go-only |
| style | closed-variants | Fact | Fact | Fact | slot |
| style | composition | slot | slot | slot | slot |
| style | domain-scalars | Fact | slot | slot | slot |
| style | field-groups | slot | slot | slot | slot |
| style | generic-params | slot | Go-only | Go-only | Go-only |
| style | generic-methods | slot | Go-only | Go-only | Go-only |
| style | whole-compare | Fact | Fact | slot | slot |
| style | immutable-values | N/A | slot | slot | slot |
| style | no-flag-param | Fact | slot | slot | slot |
| style | no-output-arg | Fact | slot | slot | slot |
| style | small-arity | Fact | slot | Fact | Fact |
| style | no-variadic-index | Fact | slot | slot | N/A |
| style | command-error-only | slot | slot | slot | slot |
| style | defer-results | slot | Go-only | Go-only | Go-only |
| style | same-type-results | Fact | slot | slot | slot |
| style | api-result-names | slot | Go-only | Go-only | Go-only |
| style | redeclare | slot | Go-only | Go-only | Go-only |
| style | naked-return | slot | Go-only | Go-only | Go-only |
| style | accumulator | slot | Go-only | Go-only | Go-only |
| style | typed-nil | slot | Go-only | Go-only | Go-only |
| style | loop-defer | slot | Go-only | Go-only | Go-only |
| style | close-what-you-open | Fact | Fact | Fact | Fact |
| style | no-live-view | Override | slot | Fact | slot |
| style | retained-substring | slot | Go-only | Go-only | Go-only |
| style | narrowing | Fact | Fact | Fact | Fact |
| style | format | slot | slot | slot | slot |
| style | early-return | Fact | slot | slot | slot |
| style | file-size | See | slot | slot | slot |
| style | dead-code | See | slot | slot | slot |
| style | comment-checks | slot | Go-only | Go-only | Go-only |
| style | newest-feature | Fact | slot | slot | slot |
| style | receivers | slot | Go-only | Go-only | Go-only |
| style | any-spelling | slot | Go-only | Go-only | Go-only |
| style | no-untyped | N/A | Fact | Fact | slot |
| style | compile-assert | slot | Go-only | Go-only | Go-only |
| style | no-shadow-naked | Fact | slot | slot | slot |
| style | infer-generics | Fact | slot | N/A | slot |
| style | no-simple-regexp | Fact | slot | slot | slot |
| style | optional-zero | Fact | slot | slot | slot |
| style | json-empty-list | Fact | slot | slot | slot |
| style | promoted-field | slot | Go-only | Go-only | Go-only |
| style | few-results | Fact | N/A | slot | N/A |
| style | grouped-interfaces | slot | Go-only | Go-only | Go-only |
| style | no-top-level-state | Override | slot | slot | slot |
| style | no-print | slot | slot | Fact | slot |
| style | await-owned | N/A | Fact | Override | Override |
| style | deterministic-output | Fact | N/A | slot | slot |
| style | casing | slot | slot | slot | slot |
| style | package-names | slot | slot | slot | slot |
| style | acronyms | slot | slot | slot | slot |
| style | no-stutter | Fact | N/A | Fact | N/A |
| style | file-names | slot | Fact | Fact | Fact |
| style | colocated-tests | slot | N/A | N/A | Fact |
| style | no-single-letter | Fact | slot | slot | slot |
| style | port-names | Fact | slot | slot | slot |
| style | no-get-prefix | slot | slot | slot | slot |
| style | bool-questions | Fact | slot | slot | slot |
| style | unique-type-names | slot | Go-only | Go-only | Go-only |
| style | unit-in-name | slot | slot | slot | slot |
| style | three-blocks | Fact | slot | slot | Fact |
| style | proto-alias | slot | Go-only | Go-only | Go-only |
| style | import-hygiene | slot | slot | slot | slot |
| style | named-structs | slot | slot | slot | slot |
| style | consumer-ports | Fact | slot | Fact | slot |
| style | ireturn | slot | Go-only | Go-only | Go-only |
| style | closed-variants | Fact | Fact | Fact | slot |
| style | composition | slot | slot | slot | slot |
| style | domain-scalars | Fact | slot | slot | slot |
| style | field-groups | slot | slot | slot | slot |
| style | generic-params | slot | Go-only | Go-only | Go-only |
| style | generic-methods | slot | Go-only | Go-only | Go-only |
| style | whole-compare | Fact | Fact | slot | slot |
| style | immutable-values | N/A | slot | slot | slot |
| style | no-flag-param | Fact | slot | slot | slot |
| style | no-output-arg | Fact | slot | slot | slot |
| style | small-arity | Fact | slot | Fact | Fact |
| style | no-variadic-index | Fact | slot | slot | N/A |
| style | command-error-only | slot | slot | slot | slot |
| style | defer-results | slot | Go-only | Go-only | Go-only |
| style | same-type-results | Fact | slot | slot | slot |
| style | api-result-names | slot | Go-only | Go-only | Go-only |
| style | redeclare | slot | Go-only | Go-only | Go-only |
| style | naked-return | slot | Go-only | Go-only | Go-only |
| style | accumulator | slot | Go-only | Go-only | Go-only |
| style | typed-nil | slot | Go-only | Go-only | Go-only |
| style | loop-defer | slot | Go-only | Go-only | Go-only |
| style | close-what-you-open | Fact | Fact | Fact | Fact |
| style | no-live-view | Override | slot | Fact | slot |
| style | retained-substring | slot | Go-only | Go-only | Go-only |
| style | narrowing | Fact | Fact | Fact | Fact |
| testing | colocated | Fact | Fact | Fact | slot |
| testing | fakes | Fact | slot | slot | slot |
| testing | shared-fixture | slot | slot | slot | slot |
| testing | table-driven | Fact | slot | Fact | slot |
| testing | group-names | slot | slot | slot | slot |
| testing | every-failure | slot | slot | slot | slot |
| testing | raise-assert | N/A | slot | slot | slot |
| testing | parallel | slot | slot | slot | slot |
| testing | fake-time | slot | Fact | slot | slot |
| testing | injected-clock | slot | N/A | N/A | slot |
| testing | no-sleep-wait | slot | slot | slot | slot |
| testing | real-db | slot | slot | slot | slot |
| testing | e2e-engine | slot | slot | slot | slot |
| testing | e2e-post-state | Fact | slot | slot | slot |
| testing | e2e-case | slot | slot | slot | slot |
| testing | grpc-bufconn | slot | Override | Override | Override |
| testing | fixture-builders | Fact | Override | Override | Override |
| testing | race-barrier | Fact | slot | slot | slot |
| testing | shutdown-proof | Fact | slot | slot | slot |
| testing | bubble-http-server | slot | Override | Override | Override |
| testing | bubble-sleep | slot | Go-only | Go-only | Go-only |
| testing | whole-compare | Fact | slot | slot | slot |
| testing | no-test-comments | slot | slot | slot | slot |
| testing | no-ui-framework | N/A | N/A | N/A | slot |
| testing | run-suite | slot | slot | slot | Fact |

| Family | Language | Filled | N/A | See | Go-only |
| --- | --- | --- | --- | --- | --- |
| concurrency | go | 18 | 1 | 0 | 0 |
| concurrency | typescript | 17 | 1 | 1 | 0 |
| concurrency | python | 18 | 1 | 0 | 0 |
| concurrency | dart | 16 | 2 | 1 | 0 |
| errors | go | 14 | 4 | 0 | 0 |
| errors | typescript | 17 | 0 | 0 | 1 |
| errors | python | 17 | 0 | 0 | 1 |
| errors | dart | 17 | 0 | 0 | 1 |
| placement | go | 9 | 0 | 2 | 0 |
| placement | typescript | 11 | 0 | 0 | 0 |
| placement | python | 11 | 0 | 0 | 0 |
| placement | dart | 11 | 0 | 0 | 0 |
| style | go | 120 | 6 | 4 | 0 |
| style | typescript | 84 | 8 | 0 | 38 |
| style | python | 88 | 4 | 0 | 38 |
| style | dart | 86 | 6 | 0 | 38 |
| testing | go | 23 | 2 | 0 | 0 |
| testing | typescript | 22 | 2 | 0 | 1 |
| testing | python | 22 | 2 | 0 | 1 |
| testing | dart | 24 | 0 | 0 | 1 |
<!-- END GENERATED: family matrix -->

## Rules

| Go rule | Dart status |
| --- | --- |
| `effective-go`, `naming`, `imports`, `types`, `flag-arguments`, `named-returns`, `safety`, `errors`, `concurrency`, `testing`, `code-placement-go` | generated from the rule families: see [Family concepts](#family-concepts) |
| `comments`, `source-files`, `minimalism`, `command-query-separation`, `logging` | NEUTRAL, clauses are language-agnostic |
| `code-smells` | DART `dart-style` 11 (top-level state), 9, 13; analyzers below |
| `minimalism-go` | DART `dart-navigation` skill replaces `gopls`; thresholds via `complexity` |
| `go-strict` | `N/A` ports.go, role files and `regexp` (Go idiom); `NEUTRAL` no-else via `control-flow` `forbid_else` |
| `package-roles`, `code-placement-go*`, `code-placement-monorepo`, `code-placement-inner-modules` | DART `dart-placement` 1 to 5 and `code-placement` 5; Go layout `N/A` |
| `dependency-rule`, `dependency-rule-go` | NEUTRAL clauses; DART `dart-placement` 5; analyzer `arch-boundary` is `NEUTRAL` |
| `module-boundaries`, `dependency-injection`, `frameworks-as-plugins`, `interop`, `fitness-functions` | NEUTRAL principles apply through `dependency-rule`; Go wiring `N/A` |
| `logging-go` | `N/A` (`slog`); `logging` NEUTRAL |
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
| `flag-parameter` | NEUTRAL (RUN, Dart `param-flags` with the branch fact and `@override`; Dart abstract members are not indexed as signatures, so only `@override` exempts an implementation) |
| `forbidden-token`, `forbidden-import`, `cross-package-clone`, `nolint-reason` | NEUTRAL (READ, capability or `ignore:` markers) |
| `suppression-expiry` | NEUTRAL (RUN, a per-language marker table over the comment facts: Go, TS/JS/Svelte, Python, Dart) |
| `suppression-expiry` | NEUTRAL (RUN, a per-language marker table over the comment facts: Go, TS/JS/Svelte, Python, Dart) |
| `forbidden-call` | NEUTRAL (RUN, a Dart fixture reports `Timer` and `Timer.periodic`) |
| `cli-exit-code`, `grpc-unknown-code` | NEUTRAL (READ, a Dart `exit` and `StatusCode.unknown` table entry) |
| `url-path-escape` | NEUTRAL (RUN for Go, TS, Python and Dart, `calls` arguments through one dialect table: Dart `Uri.parse('$base/x/$id')` and `Uri(path:)`; Python f-strings; the Python front end has no parameter types) |
| `http-client-timeout` | NEUTRAL (RUN, Dart `calls` with the `chain` fact: a prefixed `package:http` call or one on a `http.Client()` variable with no chained `.timeout`; unprefixed imports and parameter clients are not resolved) |
| `error-flow`, `missing-test-mirror`, `cross-package-src`, `directory-name`, `dart-syntax`, `dart-analyze` | DART |
| `top-level-dirs` | NEUTRAL (path based) |
| `commit-lint`, `commit-move-purity`, `commit-size`, `commit-order`, `branch-name`, `commit-author`, `root-commit`, `history-leak`, `generated-in-git`, `agent-tooling-files`, `foreign-source`, `tool-reference` | NEUTRAL (not per language; move purity has a Dart directive path and a relative-specifier path for TypeScript, JavaScript and Python) |
| `body-header-comment` | NEUTRAL (RUN, a Dart fixture with a two-line header in a function and a closure) |
| `shadowing` | NEUTRAL (RUN, Dart, TS, JS, Svelte and Python `scopes` fact; judged over names in order, closure parameters included, `ok` exempt; Go still reads `:=` from its AST) |
| `single-use-declaration` | NEUTRAL (RUN, Dart `declarations` fact with the owners of each private top-level variable) |
| `package-level-var` | NEUTRAL (RUN, Dart `declarations` fact; a `var` top-level is reported, `const` and `final` are not) |
| `stray-output` | NEUTRAL (RUN, Dart `calls` fact; `print` and `debugPrint` in `lib/` are reported, `bin/` and `_test.dart` are not) |
| `map-order-leak` | NEUTRAL (RUN for Go, Python `set` and Dart `HashMap`/`HashSet` on the `unordered-loops` fact; JS/TS, Python `dict` and Dart default maps are N/A, insertion-ordered) |
| `type-escape` | NEUTRAL (RUN, Dart `typeEscapes` fact; `as` outside boundary paths and decode sites is reported by default, `dynamic` is opt-in; the exhaustive-switch check is N/A without type facts) |
| `field-chain-compare` | NEUTRAL (RUN, Dart `comparisons` fact; chains inside `operator ==` are not reported) |
| `package-file-count` | NEUTRAL (RUN, non-test, non-generated files per directory; the default extensions cover every language, `extensions` narrows) |
| `time-discipline` | NEUTRAL (RUN, Dart `calls` and `fields`; `Future.delayed`, `sleep` and a `DateTime Function()` field in `_test.dart`, `fakeAsync` bodies and `Duration.zero` yields exempt) |
| `context-discipline` | NEUTRAL (RUN, Dart `calls` bound to a handle: `Timer.periodic` and `listen`; released by `cancel`, a tear-off or a collection; a field is judged file-wide, a local in its function) |
| `secret-log` | NEUTRAL (RUN, Dart `calls` and `refs`; `print`, `debugPrint`, `log`, `stdout`/`stderr` writes and logger receivers, `_test.dart` skipped) |
| `type-name-collision` | NEUTRAL (RUN, Dart `names` of kind type, one package per directory, tests skipped) |
| `arch-boundary`, `import-cycle` | NEUTRAL (RUN, Dart imports resolved through pubspec roots into one directory graph) |
| `formatter-drift` | NEUTRAL (READ, `settings.go` maps the `dart` name to `dart format --output=none --show=changed`; `.dart` files are judged) |
| `git-init-without-branch` | NEUTRAL (RUN, Dart `calls` with the string items of a list literal argument; `_test.dart` only) |
| `empty-wrap` | NEUTRAL (RUN, Dart `calls`; a capitalised constructor with a blank message and the cause as its only content; Go reads a `fmt.Errorf` format that is just the wrap verb) |
| `deferred-commit` | N/A (Go `defer` runs during a panic while the named error is still nil; the transactions rule is Go only) |
| `variadic-index`, `ungrouped-interfaces` | N/A (Dart has no variadics and no interface grouping) |
| `override-reason` | NEUTRAL (RUN, reads `.pulsarules.yaml` overrides, not source) |
| `pprof-labels`, `go-mod-*`, `build-tag-coverage`, `golangci-lint`, `lint-config-change`, `assertion-position` | N/A (Go toolchain, Go module files and `var _ I` assertions; `dart-analyze` is the lint delegate) |
| `file-role` | NEUTRAL (RUN, the `models` role: types named `*Request`, `*Response` or `*DTO` outside `models.dart`; `ports`: an `abstract interface class` outside `ports.dart`; `errors`: an `Err...` top-level built by an `...Error` or `...Exception` outside `errors.dart`) |
| `migration-dml`, `sql-order-tiebreak`, `sql-lock-order`, `table-per-file`, `raw-ui-element`, `each-without-key`, `effect-only-assign` | N/A (SQL and Svelte files) |

## Analyzer gaps

Each needs a Dart fact in the helper (`internal/analyzer/syntax/dartsyntax`) and a neutral analyzer
change, never a Dart twin.

- The conditional service rules above (`authorization`, `config`, `startup`, `transport`,
  `eventing`, `database`, `http-clients`, `build`, SQL and JWT in `security`) need Dart clauses
  or analyzers before they stop being `GAP`.
