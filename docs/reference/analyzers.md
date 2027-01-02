# Analyzer reference

Every analyzer `pulsarules_cli governance` runs, in run order. A finding names its analyzer id;
that id is the key under `analyzers:` and `overrides:` in `.pulsarules.yaml`.

- Which analyzers and rule clauses reach Dart is in [go-dart-matrix.md](go-dart-matrix.md).
- Scope is the narrowest `--scope` that runs the analyzer: `commit` analyzers run in every scope,
  `changed` ones in `changed` and `full`, `full` ones only in a full run (the default), `history`
  ones only in `--scope history` (which the `pre-push` hook runs), which runs everything else too.
- `golangci-lint` (vxc or golangci-lint) judges the Go packages with a changed file in
  `--scope changed`, plus whether the Go code compiles, and every module in `full` and `history`.
  The pre-commit and agent hooks and `--scope changed --all-files` skip it.
- Rule is the knowledge rule the finding cites, from `knowledge/standards/rules/`.
- Severity is the default. `analyzers.<id>.severity` or an override changes it.
- Params are set under `analyzers.<id>.params`. A param of the wrong type, or a number of zero or
  less, falls back to its default. A list param takes a YAML list or a comma separated string; a
  YAML list item that is not a string, such as an unquoted number, is a config error.
- Params are project-wide unless an analyzer declares per-path params, set inside `overrides`:
  `file-size` (`max_lines`, `error_lines`), `complexity` (all three) and `field-chain-compare`.
  Any other analyzer rejects them. `lint-config-change` reports an override that names one literal
  file and only raises a number as an info naming the file and param; a glob, several files or a
  project-wide raise is a weakening.
- A sub-id such as `import-groups/path` is a finding id, not an analyzer. It works only under
  `overrides`, and an override naming a sub-id falls back to the entry for its base id.
- `extensions` limits an analyzer to some file extensions; its default is given per analyzer.

The tables between `BEGIN GENERATED` and `END GENERATED` markers are rendered from the analyzer
registry; do not edit them. `TestAnalyzerDocs_Generated` in `internal/governance/registry` fails
when they are stale, and `task gen:docs` rewrites them. Each block lists the analyzers of its
group, then their params with defaults.

<!-- BEGIN GENERATED: core -->
| ID | Scope | Rule | Severity |
| --- | --- | --- | --- |
| `file-size` | commit | `source-files` | warning, error past the hard cap |
| `text-markers` | commit | `source-files` | error, warning when context matters |
| `typographic-markers` | commit | `source-files` | error |
| `import-groups` | commit | `imports` | error, warning for /path |
| `naming` | commit | `naming` | warning |
| `top-of-file` | commit | `comments` | error for Go, warning elsewhere |
| `big-comment` | commit | `comments` | warning |
| `simplification-path` | commit | `minimalism` | warning |
| `commit-lint` | commit | `commits` | error, info for the soft emoji repeat |
| `commit-move-purity` | commit | `commits` | warning |
| `history-narration` | commit | `comments` | warning |
| `workaround-comment` | commit | `comments` | warning |
| `tracker-reference` | commit | `comments` | warning |
| `branch-name` | full | `commits` | error |
| `golangci-lint` | changed | `code-smells` | error |
| `go-syntax` | commit | - | warning, info |
| `dart-syntax` | commit | - | warning, info |
| `typescript-syntax` | commit | - | warning, info |
| `javascript-syntax` | commit | - | warning, info |
| `svelte-syntax` | commit | - | warning, info |
| `python-syntax` | commit | - | warning, info |
| `rust-syntax` | commit | - | warning, info |
| `sql-syntax` | commit | - | warning, info |
| `control-flow` | commit | `code-smells` | warning |
| `shadowing` | commit | `effective-go` | warning |
| `complexity` | commit | `code-smells` | warning |
| `magic-number` | commit | `code-smells` | info |
| `named-returns` | commit | `named-returns` | warning |
| `test-comment` | commit | `comments` | warning |
| `field-chain-compare` | commit | `types` | warning |
| `field-shape` | commit | `types` | warning |
| `single-use-declaration` | commit | `minimalism` | warning |
| `doc-comment` | commit | `effective-go` | warning |
| `body-header-comment` | commit | `effective-go` | warning |
| `single-letter-name` | commit | `naming` | warning |
| `forbidden-token` | commit | `naming` | warning |
| `variadic-index` | commit | `flag-arguments` | warning |
| `too-many-results` | commit | `effective-go` | warning |
| `flag-parameter` | commit | `flag-arguments` | warning |
| `ungrouped-interfaces` | commit | `effective-go` | warning |
| `package-level-var` | commit | `code-smells` | warning |
| `stray-output` | commit | `effective-go` | warning |
| `map-order-leak` | commit | `effective-go` | warning |
| `type-escape` | commit | `effective-go` | warning |
| `package-file-count` | commit | `code-placement-go` | warning |
| `time-discipline` | commit | `concurrency` | warning |
| `context-discipline` | commit | `concurrency` | warning |
| `observer-subscription` | commit | `eventing` | warning |
| `observer-fanout-send` | commit | `eventing` | warning |
| `loop-defer` | commit | `safety` | warning |
| `pprof-labels` | commit | `security` | error |
| `secret-log` | commit | `security` | warning |
| `git-init-without-branch` | commit | `build` | warning |
| `error-flow` | commit | `dart-errors` | warning |
| `empty-wrap` | commit | `errors` | warning |
| `deferred-commit` | commit | `transactions` | warning |
| `error-message-shape` | commit | `errors` | warning |
| `error-text-match` | commit | `errors` | warning |
| `tool-reference` | commit | `source-files` | warning |
| `directory-name` | commit | `dart-style` | warning |
| `cross-package-src` | commit | `dart-placement` | warning |
| `missing-test-mirror` | commit | `dart-testing` | warning |
| `swallowed-error` | commit | `errors` | warning |
| `interpolated-log` | commit | `logging` | warning |
| `tls-verify-off` | commit | `security` | error |
| `loose-dict` | commit | `types` | reminder |
| `sdk-outside-adapter` | commit | `instrumentation-port` | reminder |
| `port-call-under-lock` | commit | `instrumentation-port` | warning |
| `port-nil-guard` | commit | `instrumentation-port` | warning |
| `unclosed-resource` | commit | `safety` | warning |
| `unchecked-value` | commit | `errors` | warning |
| `same-sides` | commit | `minimalism` | warning |
| `unreachable-code` | commit | `minimalism` | warning |
| `mixed-receivers` | changed | `effective-go` | warning |
| `mirrored-if` | commit | `minimalism` | reminder |
| `arch-boundary` | changed | `dependency-rule` | error |
| `import-cycle` | changed | `module-boundaries` | error |

| ID | Param | Default | Notes |
| --- | --- | --- | --- |
| `file-size` | `max_lines` | 180 | lines a source file may hold; a test gets 2.6 times (per path) |
| `file-size` | `error_lines` | 0 | hard cap reported as an error; 0 is off (per path) |
| `file-size` | `extensions` | every source extension | file extensions the analyzer reads |
| `text-markers` | `extensions` | every source extension and .md | file extensions the analyzer reads |
| `typographic-markers` | `extensions` | every source extension and .md | file extensions the analyzer reads |
| `naming` | `acronyms` | ID,HTTP,URL,JWT,API,RPC | acronyms a name spells in capitals |
| `top-of-file` | `extensions` | Go, Proto, SQL, Nix, Svelte, TypeScript, Dart, JavaScript, Terraform, Dockerfile, Python and Kotlin files | file extensions the analyzer reads |
| `big-comment` | `max_lines` | 3 | lines a comment block may hold |
| `big-comment` | `extensions` | every source extension | file extensions the analyzer reads |
| `simplification-path` | `extensions` | every source extension | file extensions the analyzer reads |
| `commit-lint` | `emoji_hard_window` | 5 | recent commits in which an emoji may not repeat |
| `commit-lint` | `emoji_soft_window` | 20 | recent commits in which a repeated emoji is only advised against |
| `commit-lint` | `emoji_suggestions` | 7 | unused emojis offered when one repeats |
| `commit-move-purity` | `min_similarity` | 90 | git similarity percent below which a rename is not a pure move |
| `history-narration` | `extensions` | every source extension | file extensions the analyzer reads |
| `workaround-comment` | `extensions` | every source extension | file extensions the analyzer reads |
| `workaround-comment` | `phrases` | for now,temporary,workaround,hack,quick fix,do not remove,don't touch,IMPORTANT:,too risky,fine for now | words and phrases that mark a workaround comment; an all-caps entry matches that case only |
| `workaround-comment` | `reasons` | because,since,due to,otherwise,so that,reason: | words that open a written reason; three words of prose after one accept the comment, and a card id does not count |
| `tracker-reference` | `extensions` | every source extension | file extensions the analyzer reads |
| `tracker-reference` | `standards` | ADR,AES,AGPL,ANSI,ARM,AVX,BASE,BCP,BLAKE,BSD,COVID,CP,CRC,CVE,CWE,DES,ECMA,EN,EPL,ES,FIPS,GB,GMT,GPL,GPT,HMAC,HTTP,IEC,IEEE,IP,IPV,ISO,KOI,LATIN,LGPL,MD,MIT,MP,MPEG,MPL,NIST,OAUTH,PBKDF,PCI,PEP,PKCS,RFC,RS,RSA,SEV,SHA,SOC,SQL,SSE,SSL,TLS,TOP,USB,UTC,UTF,UUID,WCAG,WIN,WINDOWS | prefixes of public standards, so UTF-8 or RFC-7231 is not read as a card id |
| `branch-name` | `extra_types` | - | branch types allowed besides the commit and gitflow types |
| `golangci-lint` | `config_path` | - | golangci-lint config file; empty lets the tool find its own |
| `golangci-lint` | `linter` | auto | linter runner: auto, vxc, or golangci |
| `control-flow` | `forbid_else` | false | flag every else, not only the one after a returning branch |
| `control-flow` | `min_if_complexity` | 5 | weight of a nest of ifs that is reported: an inner if costs its if depth, an else one (per path) |
| `complexity` | `max_complexity` | 15 | cyclomatic complexity a function may reach (per path) |
| `complexity` | `max_func_lines` | 80 | lines a function may hold; a test gets 1.5 times (per path) |
| `complexity` | `max_params` | 5 | parameters a function may take (per path) |
| `magic-number` | `allowed_numbers` | 0,1,-1,0.0,1.0,2,10,60,100,1000,3600,86400,255,256,1024,1025 | number literals that are never magic |
| `magic-number` | `extra_languages` | - | read by nothing; kept so an older config still loads |
| `magic-number` | `exempt_attributes` | cx,cy,d,fill-opacity,offset,opacity,points,r,rx,ry,stop-opacity,stroke-opacity,stroke-width,transform,viewBox,x,x1,x2,y,y1,y2 | markup attributes whose numbers are never magic |
| `magic-number` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `field-chain-compare` | `min_fields` | 3 | fields compared one by one before the chain is flagged (per path) |
| `field-shape` | `min_group` | 3 | fields sharing a prefix before they are reported as one group (per path) |
| `field-shape` | `min_parallel` | 2 | typed suffixes two prefixes of one shape must share |
| `field-shape` | `min_repeated` | 3 | field names and types two shapes must share to repeat each other |
| `field-shape` | `ignore_prefixes` | want,got,expected | leading words that never form a group |
| `field-shape` | `wire_types` | false | also check shapes that mirror an external wire format |
| `field-shape` | `whole_structs` | true | also compare whole shapes with each other |
| `field-shape` | `skip_dependency_pairs` | true | skip pairs whose shared fields are all dependencies |
| `field-shape` | `skip_same_name_pairs` | true | skip pairs of same-named shapes in different packages |
| `field-shape` | `skip_generic_pairs` | true | skip pairs whose shared fields all have generic names |
| `field-shape` | `skip_tagged_shapes` | true | skip shapes whose fields are mostly struct-tagged, since a format fixes their names |
| `field-shape` | `skip_projection_pairs` | true | skip pairs where a shape is named as a projection, such as Deps or Options |
| `field-shape` | `skip_func_groups` | true | skip prefix groups whose fields are all functions |
| `field-shape` | `skip_bound_groups` | true | skip prefix groups led by max or min, which only name limits |
| `field-shape` | `cluster_findings` | true | report shapes that repeat each other as one finding per cluster |
| `field-shape` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `field-shape` | `skip_converted_pairs` | true | skip pairs that some function converts one into the other |
| `field-shape` | `skip_port_pairs` | true | skip pairs where one shape is a port type declared in its own package |
| `field-shape` | `skip_layer_pairs` | true | skip pairs whose packages sit in different layers |
| `field-shape` | `skip_boundary_pairs` | true | skip pairs of a domain shape and an infra or transport shape |
| `field-shape` | `skip_bookkeeping_pairs` | true | skip pairs that share fewer than min_repeated non-bookkeeping fields |
| `field-shape` | `skip_role_suffix_pairs` | true | skip pairs where one name is the other plus a role suffix |
| `field-shape` | `skip_component_props_pairs` | true | skip pairs of Svelte component Props types |
| `field-shape` | `bookkeeping_groups` | true | report one finding for a bookkeeping field set per module |
| `field-shape` | `mirror_suffixes` | Row,Draft,Input,Output,Request,Response,Fact,Event,Credential,Config,Deps,Dependencies,Write,Record,DTO,Payload,Patch,Dispatch,Params,Options | name endings that mark a mirror of another shape |
| `field-shape` | `bookkeeping_fields` | createdat,updatedat,deletedat,createdby,updatedby,deletedby | lowercase field names that record bookkeeping, not domain data |
| `field-shape` | `layer_roles` | - | role=seg1,seg2 entries that override the path layer table |
| `field-shape` | `min_bookkeeping_members` | 3 | shapes of one module that must repeat a bookkeeping field set |
| `body-header-comment` | `min_lines` | 2 | prose lines that make a comment block a body header |
| `single-letter-name` | `exported_only` | false | judge exported names only |
| `single-letter-name` | `allowed_names` | none | single letters that stay allowed; non-text entries are skipped |
| `forbidden-token` | `tokens` | - | words no name or path segment may contain; empty is off |
| `forbidden-token` | `allowed_names` | - | whole names that stay allowed |
| `too-many-results` | `max_results` | 3 | results a function may return |
| `flag-parameter` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `stray-output` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `stray-output` | `output_paths` | **/e2e/**,**/scripts/**,**/cli/**,**/cmd/** | globs of command, script and end-to-end code whose job is output |
| `map-order-leak` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `type-escape` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `type-escape` | `boundary_paths` | **/transport/**,**/infra/**,**/interop/**,**/adapter/**,**/adapters/**,**/http/**,**/rest/**,**/server/**,**/wire/**,**/client/**,**/*_wire.*,**/*.server.*,**/+server.*,**/grpcport/**,**/httpport/**,**/restport/** | globs of transport and adapter code where a raw value is narrowed once |
| `type-escape` | `fixture_paths` | **/seed/**,**/dbseed/**,**/devseed/** | globs of seed and fixture builders that hand rows to a bulk insert |
| `type-escape` | `checks` | cast | checks to run: cast (as, cast) and opt-in untyped (any, Any, dynamic) |
| `package-file-count` | `max_files` | 10 | non-test source files a package directory may hold |
| `package-file-count` | `exempt` | - | package directory patterns left out of the count |
| `package-file-count` | `extensions` | every Go, Dart, Python, TS, JS and Svelte extension | file extensions the analyzer reads |
| `context-discipline` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `secret-log` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `error-flow` | `edges` | - | files allowed to throw, each written as path plus an edge note |
| `error-flow` | `domain_root` | DomainError | root class every domain error extends |
| `error-flow` | `allow_tags` | // panic:,// framework:,# panic:,# framework: | comment prefixes that excuse a throw |
| `error-flow` | `never_throw` | - | function names that may never throw |
| `error-flow` | `extensions` | .dart,.ts,.js,.svelte,.py,.go | file extensions the analyzer reads |
| `error-flow` | `warn_languages` | typescript,javascript,svelte | languages where a thrown specific error is a warning; the others get a reminder |
| `error-flow` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `empty-wrap` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `deferred-commit` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `error-message-shape` | `proper_names` | - | proper names that may start an error message (per path) |
| `error-message-shape` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `error-text-match` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `tool-reference` | `terms` | - | tool names no file may reference; empty is off |
| `tool-reference` | `exempt` | - | globs of files that may name the tool |
| `directory-name` | `include` | - | globs of files whose directories are judged; empty is off |
| `directory-name` | `exempt` | - | globs of directories that may break the pattern |
| `directory-name` | `pattern` | ^[a-z][a-z0-9]*$ | regular expression a directory name must match |
| `cross-package-src` | `packages` | - | workspace package roots whose internals stay private |
| `cross-package-src` | `extensions` | .dart,.ts,.tsx,.mts,.js,.jsx,.mjs,.svelte,.py | file extensions the analyzer reads |
| `missing-test-mirror` | `exempt` | - | source path globs that need no mirrored test |
| `missing-test-mirror` | `extensions` | .dart | file extensions the analyzer reads |
| `swallowed-error` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/**,**/e2e/** | globs of test-support code judged like test files |
| `interpolated-log` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `tls-verify-off` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `loose-dict` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `loose-dict` | `boundary_paths` | **/transport/**,**/infra/**,**/interop/**,**/adapter/**,**/adapters/**,**/http/**,**/rest/**,**/server/**,**/wire/**,**/client/**,**/*_wire.*,**/*.server.*,**/+server.*,**/grpcport/**,**/httpport/**,**/restport/**,**/routes/** | globs of transport and adapter code that reads the raw shape |
| `loose-dict` | `shapes` | field,type,method,key | places judged besides signatures: field, type, method, key, or none |
| `sdk-outside-adapter` | `modules` | go.opentelemetry.io/otel,github.com/prometheus/client_golang,github.com/VictoriaMetrics/metrics,github.com/getsentry/sentry-go,github.com/DataDog/dd-trace-go,github.com/DataDog/datadog-go,gopkg.in/DataDog/dd-trace-go.v1,github.com/newrelic/go-agent,github.com/opentracing/opentracing-go,go.opencensus.io,github.com/hashicorp/go-metrics,github.com/armon/go-metrics,github.com/posthog/posthog-go,opentelemetry,prometheus_client,sentry_sdk,ddtrace,datadog,statsd,newrelic,elasticapm,logfire,posthog,@opentelemetry,@effect/opentelemetry,prom-client,@sentry,dd-trace,@datadog,hot-shots,posthog-js,posthog-node,firebase/analytics,@firebase/analytics,applicationinsights,package:opentelemetry,package:opentelemetry_api,package:sentry,package:sentry_flutter,package:firebase_crashlytics,package:firebase_performance,package:firebase_analytics,package:posthog_flutter,package:datadog_flutter_plugin | metrics, tracing and error-reporting SDK roots, with their subpaths (per path) |
| `sdk-outside-adapter` | `wiring` | go.opentelemetry.io/otel/attribute,go.opentelemetry.io/otel/baggage,go.opentelemetry.io/otel/codes,go.opentelemetry.io/otel/propagation,go.opentelemetry.io/otel/semconv,github.com/prometheus/client_golang/prometheus/promhttp,@sentry/vite-plugin,@sentry/webpack-plugin,@sentry/rollup-plugin,@sentry/esbuild-plugin,@opentelemetry/semantic-conventions | SDK paths that expose or wire instrumentation and emit nothing by hand (per path) |
| `sdk-outside-adapter` | `adapters` | **/*metric*/**,**/*metric*,**/*telemetry*/**,**/*telemetry*,**/*trac*/**,**/*trac*,**/*otel*/**,**/*otel*,**/*observability*/**,**/*observability*,**/*monitoring*/**,**/*monitoring*,**/*instrument*/**,**/*instrument*,**/*prom*/**,**/*prom*,**/*sentry*/**,**/*sentry*,**/*datadog*/**,**/*datadog*,**/*analytics*/**,**/*analytics*,**/*posthog*/**,**/*posthog*,**/*crashlytics*/**,**/*crashlytics*,**/bootstrap/**,**/cmd/**,**/main.*,**/entry.*,**/*.config.* | globs, lowercase, of the adapter and of the code that builds it at startup |
| `sdk-outside-adapter` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `port-call-under-lock` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `port-call-under-lock` | `ports` | monitor,observer,tracer,metric,metrics,telemetry,instrumentation | last word of a name in the receiver that holds an instrumentation port, lowercase |
| `port-nil-guard` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `port-nil-guard` | `ports` | monitor,observer,reporter,tracer,metrics,telemetry,instrumentation | last word of the names that hold an instrumentation port, lowercase |
| `unclosed-resource` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `unchecked-value` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `unchecked-value` | `partial_names` | Read,ReadAt,ReadFull,ReadAtLeast,ReadAll,ReadFrom,WriteTo,Write,WriteAt,WriteString,Copy,CopyN,CopyBuffer,ReadString,ReadBytes,ReadSlice,ReadLine,Fprint,Fprintf,Fprintln,ReadDir,Readdir,Readdirnames,Peek,Discard,Seek,Output,CombinedOutput,ParseInt,ParseUint,ParseFile,ParseDir,ParseExpr | methods documented to return a usable value beside their error |
| `same-sides` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `mixed-receivers` | `except` | Marshal*,Unmarshal*,Scan*,*Value,AppendText,AppendBinary,GobEncode,GobDecode,String,GoString,Format,Error,Unwrap,Is,As,IsZero,Len,Less,Swap,Set(string) error,Type() string,Get() any,IsBoolFlag() bool,ServeHTTP,EncodeMsgpack,DecodeMsgpack,EncodeMsg,DecodeMsg,Msgsize,CodecEncodeSelf,CodecDecodeSelf,EncodeRLP,DecodeRLP,EncodeValues,ProtoMessage(),ProtoReflect() protoreflect.Message,Push(any),Pop() any,Read([]byte) (int, error),Write([]byte) (int, error),Close() error,Seek(int64, int) (int64, error),ReadFrom(io.Reader) (int64, error),WriteTo(io.Writer) (int64, error),RoundTrip(*http.Request) (*http.Response, error),Enabled(context.Context, slog.Level) bool,Handle(context.Context, slog.Record) error,WithAttrs([]slog.Attr) slog.Handler,WithGroup(string) slog.Handler,SetDimensions([]ArrayDimension) error,SetDimensions([]pgtype.ArrayDimension) error,Dimensions() []ArrayDimension,Dimensions() []pgtype.ArrayDimension,Index(int) any,IndexType() any,SetLen(int) error,IsNull() bool,Bounds() (any, any),BoundTypes() (BoundType, BoundType),BoundTypes() (pgtype.BoundType, pgtype.BoundType),SetBoundTypes(BoundType, BoundType) error,SetBoundTypes(pgtype.BoundType, pgtype.BoundType) error | methods an interface dictates, never counted; adds to the default list |
| `mixed-receivers` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
<!-- END GENERATED -->

Delegated commands add their own ids (see the README). A `config` finding (error) reports an
invalid `.pulsarules.yaml`; it is not an analyzer and cannot be configured.

The `.dockerfile` extension is a pseudo-extension: list it (not `Dockerfile`) in `extensions`.
It covers a file named `Dockerfile` or `Containerfile`, `Dockerfile.<suffix>` or
`Containerfile.<suffix>` when the suffix is not a known language extension, `.md` or
`.dockerignore` (so `Dockerfile.prod` counts, `Dockerfile.md` stays Markdown), and
`<name>.Dockerfile` or `<name>.Containerfile`, case-insensitively. Heredoc bodies in
`.dockerfile` and `.tf`/`.tfvars`/`.hcl` files are string data, never comments.

## Text and layout

- `file-size`: a source file longer than `max_lines` (default 180). A test file gets 2.6 times
  the limit (468). `error_lines` (default 0, off for every language) is a hard cap reported as an
  error, also times 2.6 for tests; when both are set it must exceed `max_lines`. Only these two
  params can vary per path. `extensions`: every source extension.
- `text-markers`: invisible and no-break characters (zero-width, bidi controls, soft hyphens,
  exotic spaces). One that may be load-bearing, such as an emoji joiner, is a warning. It also
  reports AI provenance keys in Markdown frontmatter.
  `extensions`: every source extension and `.md`.
- `typographic-markers`: AI typographic punctuation such as an em dash or curly quotes. The
  installed hooks can bake another severity with `--typographic-severity`. `extensions`: as above.
- `import-groups`: import blocks out of order. Go: standard library, third party, project. Dart:
  `dart:`, `package:`, relative. TypeScript, JavaScript and Svelte: builtins, external packages,
  local paths and aliases. The `import-groups/path` warning flags a `../` import that an alias
  covers, an own-directory alias, and an import that climbs out of its directory or package.
- `package-file-count`: a Go package directory with more than `max_files` (default 10) non-test
  files. `exempt` takes path patterns (`dir/**` exempts a tree). `extensions` defaults to every language's.
- `top-level-dirs`: a changed file whose first path segment is not in `allowed`. Dot directories and
  root files are ignored, deleted files are not flagged, and each directory is reported once. Idle
  until `allowed` is set; the project file `layout` key fills it (`go-base`: cmd, internal, pkg,
  build, tools, docs; `go-service` adds database, api, test).

## Comments

- `top-of-file`: a file whose first content is a comment. Generated markers and tool directives
  are skipped. `extensions`: `.go .proto .sql .nix .svelte .ts .tsx .dart .js .mjs .cjs .jsx`.
- `big-comment`: a hand-written comment block longer than `max_lines` (default 3); directive
  lines do not count. `extensions`: every source extension.
- `simplification-path`: a `simplification:` comment that names no upgrade path (`upgrade path:`
  or `revisit when`). `extensions`: every source extension.
- `history-narration`: a comment that narrates history ("used to", "was replaced by", "no longer
  needed") instead of stating what holds. `extensions`: every source extension.
- `workaround-comment`: a comment that justifies a workaround ("for now", "temporary",
  "workaround", "hack", "quick fix", "do not remove", "don't touch", `IMPORTANT:`, "too risky",
  "fine for now") instead of fixing the cause. Whole words only, so "hackathon" and
  an identifier such as `isHack` are not hits, and code spans are skipped. "temporary" counts
  only at a clause end or before fix, solution, hack and the like (read across the comment
  run), not as in "temporary file". A block carrying a
  tracker id (`PROJ-12`, `#12`), a `simplification:` marker, a copyright or license line, or a
  directive is exempt, as is a generated file. An all-caps `phrases` entry matches that case only.
  `extensions`: every source extension. `phrases`: the list above; setting it replaces the list.
- `doc-comment`: a doc comment on a Go func, method, type or interface method. Directive-only
  groups and a short `Deprecated:` note are exempt; tests belong to `test-comment`.
- `body-header-comment`: a comment block of `min_lines` (default 2) or more prose lines opening a
  Go function body.
- `test-comment`: a doc comment on a Go, Python, TS/JS or Dart test function or helper, or a comment
  inside one, except directives and an Example's `// Output:`.

## Names and declarations

- `naming`: numbered names, Hungarian notation and noise words, in Go, Dart, TypeScript,
  JavaScript, Svelte and Python. Two further rules have their own finding ids, so an override can
  turn each one off alone; they skip aliases and names the parser marks exempt:
  - `naming/acronym`: a word that is a listed acronym written with capitals only in part
    (`HttpClient` for `HTTPClient`, `UserIds` for `UserIDs`). `acronyms` (default `ID`, `HTTP`,
    `URL`, `JWT`, `API`, `RPC`) is the closed list. Python is judged on
    class names only. Overriding methods are skipped. A binding named by an object property,
    through unrenamed destructuring or a shorthand property, is skipped.
  - `naming/port`: an interface declared as `Port` (also `port` in Go).

  Struct and class fields and interface methods are not judged by any `naming` rule.
- `single-letter-name`: any declared identifier that is one letter, in Go, Dart, TypeScript,
  JavaScript and Svelte. `allowed_names` (default empty) exempts exact names. With
  `exported_only` (default false) only an upper-case letter naming a function, method, type,
  constant, variable, field or interface method is reported; `--preset minimal` sets it. A
  `*testing.T`-style parameter is exempt.
- `forbidden-token`: a name that holds a word from `tokens` (default none, which turns the
  analyzer off; set it in the project file, with generic words such as `draft`, `legacy` or
  `expired`). A name is split into lower-cased words at case changes and at any character that is
  not a letter or digit, so `legacyKept` and `legacy_kept` both hold `legacy` but `legacies` and
  `legacy2` do not: matching is by whole word, not by stem. A multi-word token such as
  `without reload` matches only those words next to each other, in order. Declared names of every
  kind are checked, test files included, but not generated files or names the parser marks
  exempt. A file name is checked without its extension, and each directory on a path is reported
  once, as `forbidden-token/dir`. `allowed_names` (default none) exempts exact names, file base
  names and directory names.
- `shadowing`: an inner name that hides an outer one or a Go built-in, and a Go `:=` that
  redeclares a parameter, receiver or named result in the block that declares it
  (`short-decl-reuse`). Every language reads a `scopes` fact: function, block, loop, catch and
  closure scopes for Go, Dart, TS, JS and Svelte, and function, lambda and comprehension scopes for
  Python. The body of a function literal is read against the scope around it, so a name it declares
  again is reported, in goroutines, `defer`, arguments and callbacks alike. In TS, JS and Svelte a
  `const` or `let` name is already visible inside its own initializer, so
  `const run = () => { const run = 1 }` is reported; in Go the same form is not. Not reported:
  - `ok`, the comma-ok idiom;
  - module-level and package names, which are not outer scopes (in Go, a function's own name
    still counts inside its body);
  - a method's name, which is reached only through its receiver;
  - a parameter of a function literal (arrow, function expression, lambda or closure);
  - in Go, any parameter, receiver or named result, literal or not. In the other languages a
    parameter of a named function or method counts, nested ones included.
  For a Go self-copy (`x := x`) the hint is to rename the copy (`xSnapshot := x`), not to delete it:
  without the copy both names are one variable again.
- `single-use-declaration`: a Go declaration referenced only inside one function; move it there.
- `package-level-var`: a package-level Go `var`. Sentinel errors, `//go:embed` variables,
  interface assertions and constant enum groups are exempt.
- `stray-output`: a bare `fmt.Print`, `fmt.Printf`, `fmt.Println`, `print` or `println` in Go,
  `console.log`, `console.debug` or a `debugger` statement (a `debugger` call fact) in TS, JS and
  Svelte, `print` in Python and `print`, `debugPrint` or `dart:developer` `debugger()` in Dart, read from `calls` facts through one per-language callee table. Entry files
  (`File.Entry`), test and test-support files, generated files and the `output_paths` globs are
  exempt, and so is a Python `print` with a `file=` sink; `fmt.Fprint*` to an injected writer is
  not a listed callee. Overlap: the `no-print` clause of the style family (Go clause
  `fmt.Println`/`log.Println`) is the policy this enforces. `forbidigo` in golangci-lint reports
  the same Go calls when configured, so the two can report one call; `forbidden-call` is
  config-only and not entry-aware, so list no print callee there. A Dart file with a top-level
  `main()` is an entry. Known false positives: a `console.log` guarded by `import.meta.env.DEV`
  or a Dart `print` behind `kDebugMode` is still reported.
- `map-order-leak`: a loop over an unordered map or set that appends to a slice declared outside
  the loop, when that slice is returned, written (`Write*`, `Encode`, `Marshal*`, `Fprint*`),
  or joined (`Join`, `Sprint*`) with no sort call between the loop and the leak. Read from the
  `unordered-loops` fact through one language table: Go `map` and `maps.Keys/Values/All` apply;
  Python `set`, Dart `HashMap` and `HashSet` apply; JS/TS `Map`, `Set` and object keys, Python
  `dict` and Dart `LinkedHashMap` and `LinkedHashSet` iterate in insertion order and are N/A by
  language fact. Sums, counts, min/max, building another map, a slice that never leaves, a loop
  that stops after its first append and a sort on any helper whose name contains `sort` are
  exempt. The Go front end resolves the ranged type from the package's own declarations; an
  unresolved type is skipped. The Python front end reads a set literal, `set()`, `frozenset()`,
  set algebra, a name bound to one of those and a `set[...]`/`frozenset[...]` annotation, and
  takes `.sort()` and `sorted()` as sorts. The Dart front end reads a `HashMap` or `HashSet`
  construction, a name bound to one, a `HashMap`/`HashSet` annotation and the `keys`, `values`
  and `entries` of a `HashMap`, and takes `.sort()` and `..sort()` as sorts. Test and
  test-support files are exempt. Known miss: a slice handed to a callback or stored in a field
  and written elsewhere.
- `type-escape`: the `no-untyped` clause of the style family, read from `typeescapes` facts.
  `checks` defaults to `cast`; `untyped` is opt-in. `untyped` flags TS `any`, Python `Any`, Dart
  `dynamic` and Go `any`/`interface{}` in a parameter, result or field. Not flagged: a generic
  constraint or type argument, a body-local `any`, a variadic `...any` forwarded to a variadic
  callee, a pass-through `any` parameter only handed to calls, and methods of a type asserted to an
  interface (`var _ I = (*T)(nil)`). `cast` flags TS `as` and `<T>x`, Python `cast(T, x)` and Dart
  `as`. Boundary narrowing is exempt: `as const`, `as unknown`, `satisfies`; an operand that is a
  decode or DOM read (`JSON.parse(`, `.json()`, `.target`, `jsonDecode(`, `window`, `navigator`);
  a record key read (`row['k']`); a cast inside a function whose parameter is `unknown` (TS) or
  `Object?`, `dynamic` or `Map<String, Object?>` (Dart; Python has no param types yet); and the
  `boundary_paths` (transport, infra, interop, adapter, client, wire, `+server` and `*port` code:
  `internal/transport`, `internal/infra`, `cmd/<app>/interop`, `apps/<app>/grpcport` and
  `packages/<pkg>/lib/src/client` in the measured repos), `fixture_paths` (seed builders), test
  and test-support files and generated files. Go casts are not emitted: `forcetypeassert` already
  reports an unchecked `x.(T)`. No other analyzer flags `any` or `map[string]any`. The
  exhaustive-switch check is N/A: the IR has no fact saying a discriminant is a union, and Go
  `exhaustive` and the Dart and Python compilers cover closed variants. Trade-off: the neutral
  analyzer could own every language and drop `forcetypeassert`, but it sees no types, so the
  linter stays. Measured on five real repos: `untyped` 170 findings before, 56 after the
  exemptions; 25 random samples, 11 true positives (44%), so it stays OFF (remaining false
  positives: `any` handed to `json` encode and decode, wire DTO fields, `database/sql` methods).
  `cast` 128 findings before, 105 after; 30 random samples, 25 true positives (83%), so it is ON
  as a warning. Remaining cast false positives: Dart `Match as RegExpMatch` downcasts, SvelteKit
  form helpers and a protocol parser. A cast of a SvelteKit `result.data` is reported as a true
  positive: it narrows network data in many components. Python found no non-generated findings.
- `ungrouped-interfaces`: a Go file with two or more interfaces outside one `type ( ... )` block.
- `mixed-receivers`: a Go type whose methods mix pointer and value receivers, one finding per type
  on a changed method. It reads the other files of the same folder and package, and skips generated
  and test code and a whole type that declares one method twice (build-tag variants). A method an
  interface dictates never counts for either side, such as `MarshalJSON`, `Scan`, `String`,
  `DecodeMsgpack`, `Push(any)` or `Read([]byte) (int, error)`; the whole default list is the
  `except` row above. `except` adds to that list and never replaces it. An entry is a method name
  with an optional `*` at the start or the end, and an optional signature of unnamed types. Limit:
  methods that two of the project's own interfaces dictate still count, so list them in `except`.
  Variants per operating system or build tag can still make it warn, or stay silent, wrongly.
- `loose-dict`: a public signature, exported field, named type or interface method that holds a
  map of untyped values. It is a reminder: said once to the agent that writes it, then listed only
  by the strict preset or `governance --reminders`, and it never fails a run. Serializers are
  exempt (`toMap`, `from_dict`, `decode...`, and any name whose last word is `json`), and so are
  the `boundary_paths`. Signatures are always judged; `shapes` chooses the rest: `field`, `type`
  (the declaration, once), `method` (a method of an interface or an abstract one) and `key` (a Go
  map with a key that is not `string`, in every place judged). The list replaces the default one,
  an empty list keeps it, and `[none]` leaves only the signatures. An interface method and its
  implementation are two findings. Read a finding as a question: on 39 real repos a type with known
  fields was missing in 50 of 156 sampled fields (32%), 9 of 72 named types (12%) and 8 of 39
  interface methods (21%). A field that holds a list of maps did better, 36 of 46 (78%, counting 46
  more libraries). The rest was open on purpose: error metadata, analyzer parameters, log fields,
  JSON Schema, a body passed through.

## Signatures and control flow

- `complexity`: a function, in any supported language, over `max_complexity` (default 15)
  cyclomatic complexity, `max_func_lines` (default 80) lines or `max_params` (default 5, 4 on
  strict) parameters passed by position. A Python keyword-only parameter, `**kwargs` and a Dart
  named parameter do not count; Python `*args` and a Go or TypeScript rest parameter count once.
  Test files get 1.5 times the line limit.
- `magic-number`: a numeric literal that is not in `allowed_numbers`, in Go and Dart. The list
  replaces the built-in one (`0 1 -1 0.0 1.0 2 10 60 100 1000 3600 86400 255 256 1024 1025`)
  rather than extending it, and its items are strings, so quote them
  (`["0", "1", "24"]`). Test files are exempt. Go checks function bodies and skips `const`
  blocks, octal file modes and bit-size arguments of the standard library. Dart skips only the
  literals of a `const` declaration (a `const` expression elsewhere still counts), and a literal
  inside a string interpolation counts. Python, TypeScript, JavaScript and
  Svelte are checked too; TypeScript, JavaScript and Svelte skip `.d.ts` files, numeric literal types,
  the initializer of a `const` named in upper case (`const MAX_RETRIES = 3`) and every literal
  outside a function, method or arrow body (module-level `const`, `let`, `as const` objects, class
  fields), as Go checks function bodies only. Svelte also checks the markup: every
  `{...}` expression, block header and attribute expression, and the numbers written in a quoted
  attribute (`min="5"`, `maxHeight="24em"`, a unit is not part of the number), except in an
  attribute named in `exempt_attributes` (default: `cx cy d fill-opacity offset opacity points r
  rx ry stop-opacity stroke-opacity stroke-width transform viewBox x x1 x2 y y1 y2`; a configured
  list replaces it). Text between tags, unquoted attribute values and `<style>` are not read.
  `--preset minimal` turns it off.
- `control-flow`: nesting deeper than 4, and an `else` after a branch that already returns,
  throws, breaks or continues (Go: an `else` block holding a return, a panic, a loop or a
  branch statement). The `else` findings carry the sub-id `control-flow/else`. With
  `forbid_else` (default false) every `else` is reported instead; the nesting check stays.
  It also weighs each outermost `if` of a function body as golangci's `nestif` does: an `if`
  costs the number of `if` arms around it, each `else` or `else if` costs one, and loops and
  switches add nothing. A weight of `min_if_complexity` or more is reported as
  `control-flow/nested-if`, in Go, Python, TypeScript, JavaScript, Svelte and Dart. The default,
  5, is golangci-lint's own for `nestif`. A `//nolint:nestif` silences that finding over the lines
  golangci-lint would (its own line, or the declaration or statement right under it), and
  `nolint-reason` accepts the name while `control-flow` is on, even with `nestif` off.
- `loop-defer`: a `defer` inside a `for` or `range` loop body of the same function, unless a
  closure sits between the loop and the defer or every path after the defer leaves the loop
  without starting another pass. An enclosing loop that can repeat still flags a defer in a
  nested loop. Test files are judged too; one finding per deferred call, with dot-import
  duplicates reported once.
- `unchecked-value`: a value used before the error that came with it is checked, in a non-test,
  non-generated Go file: `user, err := find(id)` followed by `user.Name` ahead of any read of `err`.
  It reports only when every function of the repository that the call may reach declares an error
  last and hands back nothing (`nil`, `0`, `""`) beside every failure it returns. A call with a
  receiver reaches every method of that name and result count; it also needs the error name to be
  treated as an error in the body, a name outside `partial_names`, and a complete repository index.
  It does not see a function only an interface declares, a function of an external module or the
  standard library, a failure that passes on another call (`return load(id)`), or a value or error a
  closure holds. Reading a field in the same `return` that hands the error on is silent. A
  conversion is another name for the value, and a size held against a limit or a value handed to a
  deferred call is no use.

  ```go
  // bad: user, err := find(id); log(user.Name); if err != nil { return err }
  // good: user, err := find(id); if err != nil { return err }; log(user.Name)
  ```

- `unclosed-resource`: a file opened into a local of a function and never closed there, in a
  non-test, non-generated file of Go, Python, TypeScript, JavaScript, Svelte or Dart. It is silent
  by default: the file has to be opened by a listed call, and every later use of the name has to be
  a known one that only reads or writes it, or hands it to a listed standard-library function such
  as `io.ReadAll` or `json.load`. A close, a return, a store, a send, a capture by an inner
  function, a method taken as a value, a goroutine, a `with` or any other use silences it.
  Connections, sockets, database handles and HTTP bodies are left out. Python `open` counts only
  when the file neither defines nor imports another `open`, and `Path(...).open` only with `Path`
  imported from `pathlib`. Dart counts a receiver named `file`, or ending in `File` or `_file`, and
  a `File(...)` receiver. `Deno.open` counts when the file declares and imports no `Deno`. It does
  not see an unnamed opening (`open(path).read()`, `os.ReadFile`), a file closed on one path and
  forgotten on another, a file handed to a project function that does not close it either, two
  blocks that reuse one name, a module- or class-level binding, a Python list comprehension over
  the file, a Dart cascade on the opening, or a destructured JavaScript `require("fs")` or the
  wrappers a transpiler puts around it. A JavaScript stream given a listener with `on` or `once`,
  and a Dart file locked and never unlocked, stay silent too. `const fs = require("fs")` counts
  like an import.

  ```go
  // bad: file, err := os.Open(path), then return io.ReadAll(file)
  // good: defer file.Close() after the error check
  ```
- `unreachable-code`: a statement after `return`, `throw`, `raise`, `break` or `continue` in the
  same block, in Python, TypeScript, JavaScript and Svelte. It stays silent when a Python `yield`
  later in the block makes the function a generator, and in TypeScript and JavaScript for a
  function declaration, a type declaration, an empty statement, an uninitialized `var`, a
  `declare` declaration, a `const enum`, a namespace that holds only types, an `import`, an export
  list, `export * from`, `export default` and a `break` directly in a `case`. A statement after an
  `if`/`else` whose branches leave is silent, and Svelte reads only its scripts, not the markup.
  Test files are judged; generated files are skipped. One finding per block names the exit that
  cuts it; Go is left to `go vet` and Dart to `dart analyze`.
- `mirrored-if`: an `if` and its `else` that run the same statement with one difference, in Go,
  Python, TypeScript, JavaScript, Svelte and Dart. It is a reminder, reported on the `else` line:
  said once to the agent that writes it, then listed only by the strict preset or
  `governance --reminders`, and it never fails a run. It suggests only a form that costs no more
  than the `else`: in Go one that is not slower and does not allocate more, elsewhere a
  conditional that fits one line of 80 columns and keeps the type the condition narrows. It stays
  silent where no such form exists, on `else if`, on two differences and in generated files; test
  files are judged and Svelte markup is not read. Outside Go, where code may run before the choice,
  it says to name a literal value first and stays silent for any other. It does not read Dart's
  static types or a TypeScript guard kept in a variable, so there check that the result compiles.
  A plain name as the condition counts as running nothing, so a `__bool__`, `__len__` or implicit
  conversion that rebinds a name the statement already read goes unnoticed, and so does a Dart
  getter written as a plain name.
  Where `control-flow` forbids every `else` (the strict preset), `control-flow` speaks about that
  line instead.
- `named-returns`: a Go function returning more than one unnamed result of the same type.
- `too-many-results`: a Go function returning more than `max_results` (default 3) values.
- `variadic-index`: positional indexing of a variadic parameter, such as `opts[0]`.
- `flag-parameter`: a positional bool parameter read directly in the condition of an `if`, a
  ternary, a `switch` or a `match` of the body, when at least one call site in the repository passes
  a bool literal in that position (callee matched by language, name and arity), in Go, Python,
  TypeScript, JavaScript, Svelte and Dart. A bool that is stored, passed on, handed to a call in the
  condition or returned is not a mode switch and is not reported, and neither is a keyword-only or
  named bool. Exempt: setters (an accessor or a `set` name), overrides, a method whose name and
  arity an interface or function type of the repository declares, local and anonymous functions,
  and test files and `test_support` paths.
- `field-chain-compare`: a Go comparison chain over `min_fields` (default 3) or more fields of one
  value - `!=` (or `!x.Equal(y)`) joined by `||`, or `==` (or `x.Equal(y)`) joined by `&&` - where
  comparing the whole struct, or a named key struct, says it. The value under test is the left
  operand, or the right one behind a literal; comparisons against a zero literal (`""`, `0`, `nil`,
  `false`) are presence checks and do not count. It runs on test and production files alike.
- `same-sides`: a value compared with itself or a variable assigned to itself, in Python,
  TypeScript, JavaScript, Svelte and Dart. A comparison warns only on a property chain
  (`user.id == user.id`); a bare name (`x == x`) is a NaN check and stays silent. An assignment
  warns only on a bare name (`name = name`), when writing it has no other effect: in Python
  inside a function, including a `global` name; in TypeScript and JavaScript, including a module
  or global variable; and in Dart only a parameter or local variable. A property assignment
  (`user.name = user.name`), a Dart field or setter target, a Python class or module assignment,
  an annotated assignment, a parameter default and a destructuring default are silent. Svelte
  assignment (`items = items`) is silent because it signals change, and Go is left to `vet` and
  `staticcheck`. It skips generated files, test files and `test_support` paths. Known limits: a
  getter that changes on each read warns wrongly; a property NaN check (`point.x != point.x`)
  warns (the advice names `isNaN`); a bare-name comparison stays silent; `location = location`
  warns even though the assignment reloads the page; a Dart variable declared in a `case` stays
  silent; ruff still reports PLW0127, so a simple Python self-assignment is reported twice; and
  `this.id == this.id` in Dart, Svelte markup, multiple assignment, `&&`/`||` chains, arithmetic
  like `x - x` and Go are out of scope.

## Errors

- `error-flow`: Dart, TypeScript, Python, Svelte and Go code that throws or catches instead of
  returning a result. A panic is one throw kind: `error-flow/throw` reports it outside an entry
  point (the `File.Entry` fact: Go `package main`, Dart and TypeScript `bin/`, Python
  `__main__.py`; Svelte has none) and outside a test file, excused by the same allow tag on its
  line or the line above (`// panic: <invariant>`). The Go front end marks a panic sanctioned,
  and it is not reported, when it re-panics a `recover()` value (or an `any` parameter, a value
  handed in), is `panic(http.ErrAbortHandler)`, or sits in a `Must*` function. Files matching the
  `test_support` globs (default: `**/testutil/**`, `**/*test/**`, `**/tests/**`, `**/fixtures/**`,
  `**/genfixtures/**`, `**/dbtest/**`; a configured list replaces them) are judged like test
  files; the mechanism is shared in `pass`, and a `*test` directory that holds production code is
  covered too, so narrow the list there. The panic check and the thrown-error check need no
  `edges` param, while every other check stays idle until `edges` is set. Without `edges`, a
  thrown error is judged by the class it names: a specific error is an `error-flow/thrown`
  warning in the `warn_languages`, and a generic one, or a specific one in another language, is an
  `error-flow/thrown-hint` reminder. A bug class (Dart `StateError`, Python
  `NotImplementedError`), a rethrow, a framework call, a throw in a constructor, a TypeScript, JavaScript,
  Svelte or Dart setter, an override or loose module code, and an allow tag are silent. The tag
  counts on the line of the `throw` or on the line above it, with the reason on that same line. A `severity` set on `error-flow` without
  `edges` covers both sub-ids, so it turns the reminder into a warning. Without `edges` and with no
  `extensions` of its own, a project also has `.tsx`, `.jsx`, `.mts`, `.cts`, `.mjs` and `.cjs`
  read. Sub-ids, each
  configurable in `overrides`: `error-flow/throw` (a `throw`, or a SvelteKit `error()`, `redirect()` or `this.error()` call, with no allow tag on its line or the line above;
  a throw of a `domain_root` subtype or a `never_throw` type, tagged or not), `error-flow/rethrow`
  (`rethrow`, `throwWithStackTrace`), `error-flow/catch` (a `catch`, `on` clause, `.catchError(`
  or `.catch(` in a file not listed in `edges`; a catch of a `domain_root` subtype anywhere),
  `error-flow/matcher` (a `throwsXxx` matcher), `error-flow/result` (a result record or object
  with both `value` and `error` null, outside tests) and `error-flow/edge` (an `edges` entry with
  no `# edge: <why>` reason, naming a missing file, or listing a file with no third-party catch).
  `edges` is a list of `<path>  # edge: <why>` strings; the reason travels in the string so a
  config reader sees why the file may catch. The subtypes of `domain_root` are found from the
  `extends` and `implements` clauses of the files analyzed in the run, so a run over a few
  changed files knows only the hierarchy those files declare. `allow_tags` are matched as
  substrings of the throw line and the line above. Scope a project to its own paths with
  `overrides`; `extensions`: `.dart .ts .svelte`. The catch checks are idle until `edges` is set;
  an empty list `[]` turns them on with no catch allowed anywhere.
- `deferred-commit` (Go only, outside test and generated files): a commit inside a `defer` closure
  that the named error alone selects, which a panic also reaches because the error is still nil. It
  reads a `.Commit(...)` call on the `err == nil` path, and a finisher (or `.Finish` on it) that
  takes `err` or `err == nil`. A finisher is a result, other than the trailing error, of a call
  named `Begin` or `Begin...` with `Tx`, `Transaction`, `Scope`, `Savepoint` or `Write` in it; a
  `Finish` or `NewScope` value built over one of those; or a variable declared as `OnFinishFunc`. A
  finisher that takes the error gets the advice to settle it in a directly deferred function; the
  other shapes get rollback deferred and commit last. A wrapper not named `Begin...` whose finisher
  lands in an untyped variable is not seen. It stays silent when the condition has another part (a
  done flag), when the closure or the function recovers, when a deferred call takes `&err`, and for
  a commit reached through a helper it cannot see into.
- `error-message-shape`: an error constructor call in Python, TypeScript, JavaScript, Svelte or
  Dart whose first message word starts with a capital and is not an acronym, or whose message ends
  with `.`, `!` or `?`. A label before ` | ` is skipped and the text after the last ` | ` is
  judged; `proper_names` lists project names allowed at the start, matched exactly by the whole
  word. The constructor name must end in `Error`, `Exception` or `Failure`, or be a project class
  whose parents reach such a name; a project class with one of those suffixes is skipped when
  every declaration has a parent and none reaches an error. The judgment reads the literal edges
  of the first positional string argument, or the argument keyed `message`; a Dart call with only
  named arguments is skipped. Test and test-support files and generated files are skipped.
- `error-text-match`: an error matched by its message text: a text form of an error value
  (`X.Error()` in Go; `str(X)`, `X.message` or `X.args[0]` in Python; `X.message`, `X?.message`,
  `String(X)` or `X.toString()` in TypeScript, JavaScript and Svelte; `X.message`, `X?.message`
  or `X.toString()` in Dart) tested by equality, inequality, containment, prefix, suffix, match
  or switch against a known string literal or same-file string constant. Case and trim calls are
  looked through; a local name stands for the last assignment before the test in its block, and
  a conditional whose branches are a text form of the same value is a text form. In Go every
  match is reported; elsewhere it is reported when the value is bound by an enclosing catch/except
  or the last name of the source is an error word (`err`, `error`, `exc`, `exception` or a
  compound ending in one), except that a conversion of a field is not a caught name. Blank text
  and comparisons against a parameter, interpolated string or mutable variable are silent. Test
  and test-support files and generated files are skipped. In Svelte only the script blocks are
  read.
- `swallowed-error`: a handler that takes every error and does nothing with it, in Python, TypeScript,
  JavaScript, Svelte and Dart, outside test files and end-to-end scripts. A comment inside the handler
  that says why silences it; above a one-line `.catch(() => {})` it counts on the line before too. A
  reason has two words or more, one of them beyond `ignore`, `error`, `do`, `nothing` and the like, and
  does not open with `TODO` or `FIXME`: `# Already disconnected` passes, `/* do nothing */` does not.

## Dart tests

- `missing-test-mirror`: a changed Dart source under `lib/src/` with no test at the mirrored path,
  `<root>/lib/src/<path>.dart` to `<root>/test/<path>_test.dart`, where `<root>` is the package
  directory (empty for a single package). A directory `<root>/test/<path>/` holding any
  `_test.dart` also counts, for a source whose tests are split. Generated files, `.g.dart` files,
  files that declare only typedefs and abstract signatures (no logic to test), and paths matching
  an `exempt` glob are skipped. `exempt`: globs of source paths; `extensions`: `.dart`.
  Setting `extensions: [".dart", ".go"]` adds Go (the list replaces the default): a changed
  `foo.go` with logic and no `foo_test.go` beside it; a `foo_linux.go` or `foo_linux_amd64.go`
  mirrors `foo_test.go`, and its own `foo_linux_test.go` also counts. Types-only
  files, `main.go` of a main package, `doc.go`, `ports.go`, `errors.go`, `models.go`, mock files
  and generated files are skipped. Idle for Go by default: this repo alone would report dozens of
  files whose tests are grouped, so a project opts in.
  Listing `.py` adds Python: a changed `foo.py` with logic and no `foo_test.py` beside it. Listing
  `.ts .tsx .js .jsx .mts .cts .mjs .cjs .svelte` adds script sources: `foo.ts` wants `foo.test.ts`
  (any script test extension counts), `Card.svelte` wants `Card.test.ts`. For these languages a
  changed test under a `tests/` or `test/` tree (scripts also `__tests__/`), or a Python
  `test_foo.py`, is reported as not beside its source. `conftest.py`, `__init__.py`, `.d.ts`, `.spec.` files and test doubles are skipped. Dart
  is exempt from the tree check, a toolchain fact: `dart test` requires `test/`.

## Dart packages

- `cross-package-src`: a Dart `import`, `export` or `part` of `package:<name>/src/...` where
  `<name>` is a workspace package other than the one owning the file (the nearest `pubspec.yaml`
  above it). Third-party packages are not judged, so a pinned `package:grpc/src/...` import passes.
  `packages`: the package names to protect, replacing the names found in the tree's pubspecs;
  `extensions`: `.dart`.

## Directory names

- `directory-name`: a directory segment that is not one lowercase word (`pattern`). Every directory
  above a changed file matching an `include` glob is judged, once, and reported at the directory
  path. With no `include` the analyzer is idle. `exempt`: globs of directory paths that keep their
  name, such as framework route trees (`web/src/routes/**`). One built-in allowance: under a
  `<root>/test/` tree a `snake_case` segment passes when `<root>/lib/src/<same path>.dart` exists,
  the directory of tests split out of one large source file.

## Tool references

- `tool-reference`: a line of any text file that contains one of the `terms`, matched
  case-insensitively as a whole word (`co-authored-by` matches `Co-Authored-By:`). Meant for a
  project that keeps agent and vendor names out of its versioned code and docs. With no `terms` the
  analyzer is idle. One finding per line. Binary files and the config file that lists the terms
  are never judged; `exempt`: globs of files that may name the terms, such as a denylist.

## Concurrency and security

- `time-discipline`: a `time.Sleep` in a file that does not import `testing/synctest`, and a `func() time.Time`
  struct field used as a clock seam. Python judges `time.sleep`, `asyncio.sleep` (`asyncio.sleep(0)`
  yields and is exempt) and a `Callable[[], datetime]` class attribute. TypeScript, JavaScript and
  Svelte judge a bare `sleep` call in every file, `setTimeout` in a test file only (it schedules
  rather than blocks in production code), a file that calls `useFakeTimers`, exempt, and a
  `() => Date` property or parameter property. In a test file, a wait written inside a function that
  answers a request is the latency a fake server simulates: it is neither reported nor charged to a
  wait wrapper, and a wrapper that only such functions call is not reported. A function answers a
  request when it calls `writeHead`, `write`, `end`, `send`, `status(code)` or `json(body)` on its
  `response`, `res` or `reply` parameter, calls its `reply` parameter, writes or closes
  `request.response`, takes only `request` or `req` and returns a `...Response` it builds
  (`new Response`, `HttpResponse.json`, `json_response`), is a `do_` method calling
  `self.send_response`, or, in Go, takes an `http.ResponseWriter`. Only that function is exempt, never
  one around it: a write counts for the innermost function that declares the parameter it goes
  through. When in doubt the wait stays reported: a test or fixture function is never a handler, and
  a wait on a handler's first or last line stays reported when another function begins or ends there,
  so a handler written on one line with its callback is still reported.
  In every language a wait wrapper (a function whose body is only one wait) is followed to its call sites, in its own file and in the files that import
  it, and weighed as the literal duration times the calls. Findings carry the estimated cost and are
  ordered by it: the ten costliest sites of at least one second are errors, the rest warnings. A file
  that runs a controlled clock (imports `testing/synctest`, calls `useFakeTimers`, `page.clock.install`,
  `fakeAsync`, `FakeAsync` or `withClock`, or imports freezegun, time_machine or looptime) has its
  waits exempt, and wrapper calls from such a file are not counted. A file
  importing puppeteer or playwright is advised on the page clock (`page.clock`,
  `evaluateOnNewDocument` fake timers, CDP `Emulation.setVirtualTimePolicy`), not `vi.useFakeTimers`.
  A duration held in a module constant is resolved in every language (Go `5 * time.Second` and
  aliases of it, Dart `Duration(seconds: 4)`, TypeScript and Python numbers). A production timer
  whose period is a literal or such a constant (`time.NewTicker`, `time.Tick`, `time.AfterFunc`,
  `time.NewTimer`, `setInterval`, `setTimeout`, `Timer`, `Timer.periodic`, `threading.Timer`,
  `call_later`) reports as info when no test can drive it: recurring ones from one second, one-shot
  ones from five. A period from a parameter, a field or config is injected and is not reported,
  nor is a test file, `package main`, a `main` or `__main__` module, or a `cmd` or `bin` path.
- `context-discipline`: a ticker-paced loop with no `<-ctx.Done()` arm and no
  `//pulsarules:process-lifetime <reason>` marker, and a goroutine that only waits on
  `<-ctx.Done()` (use `context.AfterFunc`). TypeScript, JavaScript and Svelte judge a
  `setInterval` handle never passed to `clearInterval` (a `this.` handle in the whole file, a local
  one in its function; a bare `setInterval` is not judged), and an `addEventListener` on a
  page-wide target (`window`, `document`, `globalThis`, `self`, `navigator`, `screen` or the global
  scope; a listener on an element dies with it) whose handler is an inline function or `.bind`
  result, or has no `removeEventListener` in the file with the same target, event name and handler
  text. A `once` or `signal` option exempts it.
  - `context-discipline/position`: one path over the IR, driven by a per-language cancellation type
    table: Go `context.Context` (a leading `*testing.T`, `*testing.B`, `*testing.F` or `testing.TB`
    is allowed; a method receiver is not a parameter), TypeScript, JavaScript and Svelte
    `AbortSignal`, Dart `CancelToken` (a `this` parameter is not counted; judged from the type
    annotation, so untyped JavaScript is not). Only declared functions, methods, interface methods
    and (Go) named func types are judged; a func literal, or a callback passed as an argument, takes
    its shape from the type it satisfies. A parameter named `_`, and an optional or defaulted one
    (`signal?: AbortSignal`, `signal = undefined`, `[CancelToken? token]`), are skipped. Dart
    abstract methods are not judged, as the Dart front end emits no bodiless signatures.
    In Go it overlaps the revive `context-as-argument` check, which reports the same misplaced
    `context.Context`; keep one of the two on, or accept both findings.
  - `context-discipline/fresh-root`: a root created where a cancellation parameter is in scope: Go
    `context.Background()` or `context.TODO()`; TypeScript, JavaScript and Svelte
    `new AbortController()` and `AbortSignal.timeout(...)`, unless passed to `AbortSignal.any([...])`
    or given an `abort` listener; Dart `CancelToken()`, unless built from the parameter. A blank
    parameter puts nothing in scope, and a root that is only compared (`ctx == context.Background()`)
    is not a created context. `context.WithoutCancel(ctx)` is the sanctioned detach; a deliberate
    one is excused by a `// detach: <why>` comment on the line or the line above. Python has no
    context concept (a task is cancelled through its handle), so it is skipped by that language fact.
- `observer-subscription`: Go only. A `Subscribe`, `Subscriber`, `NewSubscriber`, `AddObserver` or
  `AddListener` call whose result is bound to a name that the same function never releases. A
  release is a `Close`, `Unsubscribe`, `Unregister`, `Cancel`, `Stop`, `Drain` or `Dispose` on the
  handle (or the handle called as a cancel func), the handle passed to any call or as a method
  value, or handed out (returned, stored, sent, aliased). An unbound result is not judged. The
  last non-`err` name of a multi-value call is the handle. A `var sub = ...` declaration binds
  like `:=`. Known limits, judged by name within the function: a handle shadowed in an inner scope
  or reassigned is not told apart from the original, and `_ = sub` or `use(sub)` counts as a
  handover.
- `observer-fanout-send`: Go only, `_test.go` files skipped. A bare `ch <- evt` inside a `range`
  loop whose channel comes from the loop (`ch`, `sub.events`, or `subs[id]` for the ranged
  `subs`). Not flagged: a send in any `select` (a `default` case drops, another arm cancels), a send
  in a closure or goroutine, and a send to a channel the loop does not iterate. A buffered channel
  still blocks once full and the buffer size is not visible, so only a select clears the send.
- `pprof-labels`: a `pprof.Labels` key that names personal data or a secret (`user`, `email`,
  `token`, `password`, ...), since label values reach panic tracebacks.
- `tls-verify-off`: a client or context that turns certificate or host name verification off, in every
  language, outside test files. A written reason silences it, on the line or on the line above:
  `//nolint:gosec // <why>` (alone or in a list), `// #nosec G402 -- <why>`,
  `# noqa: S501  # <why>` or `S323`, and `pulsarules:unverified-tls <why>` where no linter has a twin
  rule. A reason is any text after the second mark, as `nolint-reason` asks; `//nolint`,
  `//nolint:all` and a bare `# noqa` name no rule, so they silence nothing here. A `//nolint:gosec`
  above a statement covers all its lines, as in golangci-lint. A marker with no reason is a finding.
- `git-init-without-branch`: test files only. A call that names `git` (a helper such
  as `gitIn` or an `exec.Command("git", ...)` argument) with an `"init"` argument and no `-b` or
  `--initial-branch` argument. A list literal of strings counts as arguments, and a single string
  that starts with `git ` is split on spaces, as `execSync` and `subprocess.run(shell=True)` take.
- `secret-log`: test files skipped. Python judges `print`, `logging.*` and logger receivers;
  TypeScript, JavaScript and Svelte judge `console.*` and logger receivers. A Go `slog`, `log` or `fmt.Print*`/`Fprint*` call
  whose argument names a secret; a logger method counts only when its receiver is a logger (last
  word `logger` or `log`, or a variable from `slog.New`, `Default`, `With` or `log.New` in the
  same function). Not covered: zap, logrus, `fmt.Errorf`, `s.Token()` calls, map lookups and
  `logger.With`. Names split into camel and snake words; a word of `token`,
  `secret(s)`, `password(s)`, `passwd`, `passphrase`, `apikey`, or `key` after `api`, `private`,
  `access` or `secret`, flags it. A bare `key` and `keyboard` do not, nor do names with a
  `count`, `len`, `size`, `type`, `name`, `path`, `id`, `next`, `page`, `url`, `endpoint`,
  `policy` or similar word. Calls (a redaction helper) are not followed, except `string(...)` and
  `slog.String`-style attributes; a secret key literal alone flags only when the value is no call.

## Commits and branches

- `commit-lint`: the commit message format, type, scope, emoji (from the catalog), length limits
  (subject 72, body line 100, body 150) and tool attribution trailers. The same emoji within the
  last `emoji_hard_window` (default 5) commits is an error; within `emoji_soft_window` (default 20)
  it is info. `emoji_suggestions` (default 7) caps the suggested replacements. When the
  `tool-reference` `terms` are set (the strict preset), a message that names one of them as a whole
  word is a `commit-tool-mention` error; a merge subject and a message already reported for an
  attribution trailer are skipped. With `--scope history --range` it judges the message of every
  commit of the range too, and the finding names the short hash; a merge commit is skipped, an
  emoji is compared only with the earlier commits of the range, because a rebase changes what comes
  before it, and the soft emoji advice is not given.
- `commit-move-purity`: a staged rename below `min_similarity` (default 90) percent, a rename that
  carries an edit beyond its package clause and imports, renames mixed with unrelated edits, and
  moves that change build inclusion or what a `//go:embed` pattern includes. A Dart move is pure
  when its directives (`import`, `export`, `part`, `library`) are the old ones, with the same
  shape apart from the URIs, and the code outside them is byte-identical. Each URI must keep its
  text and still resolve to a target that moved with it, or change text so that it reaches the
  moved target: a relative import rewritten for the new location, or `package:` and relative
  swapped inside one package's `lib/`. A `dart:` or `file:` URI, or a package neither side
  knows, must be unchanged. Re-sorting the directives is an edit. A move of identical bytes whose
  relative imports no longer resolve gets the relocation finding, as in Go. It is always an edit
  when two `pubspec.yaml` files claim one package name, a URI holds `%`, `?`, `#`, `\` or `$`, a
  `package:` path has an empty or dot segment, or the source does not parse.
- `branch-name`: a checked-out branch, or in the `pre-push` hook a pushed one, without a type
  prefix (`<type>/<description>`, a Conventional Commit type or a gitflow line). `main`, `master`
  and `develop` are exempt.
  `extra_types` adds prefixes; the `pre-push` hook can bake them with `--branch-extra-types`.
- `agent-tooling-files`: a tracked path under `.claude/`, `.codex/`, `.opencode/`, `.agents/` or
  `.cursor/` (or a file named like one), or named `CLAUDE.md`, `AGENTS.md`, `.mcp.json` or
  `opencode.json`, in any case. It lists the git index, so the default skip dirs do not hide
  `.claude/`, and `AGENTS.md.tmpl` does not match. `allow` globs accept a path and are
  case-sensitive, although detection is not; `paths` globs add more (for example
  `.github/copilot-instructions.md`, `GEMINI.md`). It reports every tracked match, not only the
  staged ones. The `agent-tooling-files/gitignore` sub-id (warning, same `allow` globs matched on
  the `.gitignore` path) flags a tracked `.gitignore` at any depth with a line one of whose path
  segments (after stripping `/`, `**` and `*`) is one of the agent names above, in any case, so
  `.claude/settings.local.json` and `.claude*` count; those belong in `.git/info/exclude`.
  `pulsarules install` writes every one of them there except `CLAUDE.md`. `.pulsarules*` files are
  meant to be committed and are not checked.
- `foreign-source`: a tracked file whose language is listed under `forbidden_languages` (names from
  the language table, such as `python` or `javascript`, in any case; an unknown name is a config
  error). Idle until the list is set, and the list carries no default. It lists the git index and
  maps each file by extension, case-insensitively. `allow` globs accept a path.

## Architecture and delegation

- `arch-boundary`: an inner-layer package importing an outer-layer one.
- `import-cycle`: a cycle among the project's packages. For TypeScript, JavaScript, Svelte and
  Python a file is the unit, test files are skipped, and a specifier resolves when it is relative,
  a SvelteKit `$lib/` path, or a Python dotted module found in the repo. A TypeScript
  `import type` is erased at compile time, and a Python `from pkg import name` may name a
  submodule or an `__init__` attribute (the facts do not say which), so those edges count as layer
  dependencies but never close a cycle. Other tsconfig aliases are not resolved.
- `golangci-lint`: runs `golangci-lint` and reports each issue as `golangci-lint/<linter>`, an
  error when the linter says so and a warning otherwise. `config_path` (default: golangci-lint's
  own lookup) names the config file; `governance --golangci-config` sets it for one run.
  `--scope full` lints each `use` directory of the `go.work`, plus every other module in the
  repository with `GOWORK=off`. With no `go.work` at the project root it lints every `go.mod`: the
  root one as `go` runs it there, a nested one with `GOWORK=off` unless the `go.work` above the
  project (in a parent directory, or named by `GOWORK`) lists it. A `go.mod` git ignores, or one
  under `vendor/`, `testdata/`, `node_modules/`, a `skip_dirs` entry or a directory whose name
  starts with `.` or `_`, is left out. A module found this way that has no Go file to read reports
  nothing. `--module` lints only the modules it names.

## Syntax

`go-syntax`, `dart-syntax`, `typescript-syntax`, `javascript-syntax`, `svelte-syntax`,
`python-syntax`, `rust-syntax` and `sql-syntax` report `<lang>-syntax/unparsed` (warning) for a file that does not
parse or exceeds a parser limit, and `<lang>-syntax/unavailable` (info) once when the tool the
language's parser needs is not installed. The SQL front end reads statements only (kind, target table, sqlc query name,
line), so `sql-syntax/uncovered` judges only the analyzers that name SQL among their languages.
`<lang>-syntax/uncovered` (info) lists an analyzer that cannot read the language yet. It is a
reminder: every preset shows it and it fails no run, whatever `fail_on` says.

A file that should have been read and was not is not a finding, so no setting, baseline or
`--new-findings` removes it. The report says `governance: not checked: ...` and the run exits 2, or
1 when it also has an error finding. This covers a parser that ran out of time or memory, was
killed, answered badly or could not be built, and a file that is there and cannot be opened, in a
directory that cannot be entered included. A symbolic link whose target cannot be opened is not
counted, since a commit takes the link itself. A file outside the change that a rule reads for
context is not counted either; the run logs one warning with its path. One file that always runs
past a parser limit keeps the run at exit 2 until `skip_dirs` leaves it out. `--baseline write`
writes nothing on such a run. A run in which no enabled analyzer reads syntax parses nothing, so it
reports no parser failure; a file its rules cannot open is still named. In SARIF the same text is a
`toolExecutionNotifications` entry of the first run.

### History analyzers

Analyzers in the history group.

<!-- BEGIN GENERATED: History analyzers -->
| ID | Scope | Rule | Severity |
| --- | --- | --- | --- |
| `commit-size` | commit | `commits` | error |
| `commit-author` | commit | `commit-author` | error |
| `commit-order` | history | `commits` | info |
| `history-leak` | history | `history-leak` | error |
| `root-commit` | history | `root-commit` | error, info when a shallow clone hides the root |
| `generated-in-git` | commit | `generated-in-git` | error |

| ID | Param | Default | Notes |
| --- | --- | --- | --- |
| `commit-size` | `max_added` | 900 | added hand-written lines a commit may carry |
| `commit-size` | `generated` | - | globs added to the built-in generated-file list; a header decides the .go files on the default list |
| `commit-size` | `exempt` | - | globs added to the built-in lock-file list that are not counted |
| `commit-size` | `allow_mixed_generated` | false | let a commit mix generated files with hand-written ones |
| `commit-size` | `derived` | none | list of {source, generated} glob pairs a commit may regenerate |
| `commit-author` | `expected_email` | - | the one email every commit must carry; empty is off |
| `commit-order` | `automation` | .github/workflows/**,**/.claude/**,**/.codex/**,**/.opencode/**,**/CLAUDE.md,**/AGENTS.md,**/.mcp.json,**/opencode.json | globs of automation and agent files that must come last |
| `commit-order` | `range` | - | git range to judge when no --range is given; empty means the unpushed commits |
| `history-leak` | `private_terms` | - | terms no commit message, identity or blob may name |
| `history-leak` | `detect` | - | built-in detectors to run: home-path, ipv4 |
| `history-leak` | `detect_exempt` | **/testdata/** | globs of fixture files the built-in detectors skip |
| `history-leak` | `require_scanned` | false | report an error when a non-empty range scans zero lines |
| `root-commit` | `root_subject` | - | the one subject every root commit must carry; empty is off |
| `generated-in-git` | `generated_in_git` | true | false when CI generates the code, so the rule judges commits |
| `generated-in-git` | `allow` | - | globs of generated-looking files that may be committed |
| `generated-in-git` | `generated` | - | globs added to the built-in generated-file list; a header decides the .go files on the default list |
<!-- END GENERATED -->

- `generated-in-git`: idle while `generated_in_git` is true (the default). Under
  `policy.generated_code: ci` it is false, and one error names the staged files judged generated:
  a generated header, a path in a configured `generated` glob, which counts without reading the
  header, or a non-Go name on the default list; a `.go` file on the default list counts only with
  a generated header. A staged deletion (`git rm`, `git rm --cached`) is never judged, so a
  repository can commit the switch to CI. Atlas
  migration directories are not judged: versioned migrations are source and are committed. With
  `--range` (history scope) it judges each commit in the range instead, reading the header from the
  commit's own blob, and a commit with no added lines in a file does not count that file. The
  finding carries no file, since a generated file's own findings are suppressed. `allow` globs
  accept a path. A merge in progress is not judged at commit time. Under `ci`, `commit-size` still
  excludes generated files from its size count but reports neither them nor mixing.
- `commit-size`: counts the lines a commit adds, from `git diff --cached --numstat`, so it judges
  the staged change. With `--range` (history scope) it judges each commit in the range instead. A
  file in `exempt` counts nothing; a file detected as generated, or one matching a `generated`
  glob, is counted apart and never against `max_added`. A generated header decides the `.go` files
  on the default list, a configured `generated` glob counts without reading the header, and other
  default-list files count by name. A configured `exempt` or `generated` list adds to the defaults
  and never replaces them. In a range the generated header is read from
  each commit's own blob (one `git cat-file --batch` for the whole range), so a commit is judged
  the same way at commit time and in the range. For a deleted file the header is read from its
  previous version, so a deleted `.go` on the default list follows that header and a deleted
  hand-written file stays hand-written; a deleted file outside both lists whose previous version
  carries a header counts as neither generated nor hand-written, and a root commit falls back to
  the name. A commit over `max_added`
  hand-written lines is an error, as is one that holds both generated and hand-written files
  (`allow_mixed_generated: true` allows it). A hand-written source declared with its generated
  files in the same commit is not a mix, and its lines still count against `max_added`: a
  `*.sql` file with `atlas.sum` in its directory, a `//go:generate mockgen` directive's file or
  `-source` with its `-destination`, and each `derived` pair whose source and a generated file
  are both present. A pair only waives the mixed check: its outputs count as generated by a
  `generated` glob or their own header alone, a file matching a source is never an output, and
  a glob that matches every path is a config error. A file whose lines only shrank has its
  header read too. The staged change, the
  commit-msg hook and the history range judge a commit through the same code. A merge commit carries
  no files of its own, so lines added by a conflict resolution are not counted. A merge in progress
  is not judged at commit time, because its staged diff is the whole branch: merges are not judged
  at commit time; their commits were. Generated files are only counted apart: whether a repository
  may commit them at all is `generated-in-git`. Binary files count no lines. Findings carry no file,
  so generated-file suppression never hides them. Silent when the staged diff cannot be read; an
  unreadable `--range` is an error finding naming the range and the git error. A malformed glob is a
  `config` finding.
- `commit-order`: runs only in `--scope history`. In the range, a commit that touches an
  `automation` path must not be followed by a commit that changes any other path; one info finding
  per such automation commit, naming the first later commit. A renamed file counts under both its
  old and new path. The root commit is exempt, so a scaffold commit may hold workflows and code
  together. The range is `--range`, else the `range` param; one of those that git cannot read is
  an error finding naming the range and the git error. Only the default `@{upstream}..HEAD` stays
  silent, because a branch with no upstream has nothing to order. It is not part of the commit,
  changed or full runs; the `pre-push` hook runs it over the pushed commits. A malformed glob is a
  `config` finding.

- `history-leak`: runs only in `--scope history`. Every blob added in the range and every commit
  message is scanned, as whole words and case-insensitively, for the `tool-reference` `terms` and
  the `private_terms`. A tracked `.pulsarules.yaml` that sets `private_terms`, `detect`, `detect_exempt` or `require_scanned` is a config error:
  the list is read only from the user config (`pulsarules/pulsarules.yaml` under the user config
  directory) and the private file in the git common dir. Neither that file nor a `--config` file
  inside the work tree may set `enabled`, `severity` or an override for this id. A wrongly typed
  `private_terms` is a config error. Idle while both lists are empty. A blob over 1 MiB is read up
  to its first 1 MiB; binary and UTF-16 blobs are skipped and listed in one info finding with a
  count and short ids. Each blob is streamed through one `git cat-file --batch`, files added by a
  merge are covered, and at most ten hits are reported per blob. The path of every added blob is
  scanned too. The `exempt` globs and `skip_dirs` of `tool-reference`, and `.pulsarules.yaml`, spare
  only the tool terms, never a private term. A private term is never echoed: when a path holds one,
  the finding names the short blob id and the commit instead of the path, and every path of a blob
  is checked, so a copy or a move into a term-named directory is caught. The author and committer
  name and email of each commit are scanned too, and a hit names only the commit and the field. A
  blank private term is a config error. The range is `--range`, else `@{upstream}..HEAD` when that
  upstream is a remote-tracking ref; with no such upstream it is `HEAD --not --remotes`, and with no
  remotes the whole history, with an info line naming the range used. Replace refs are ignored. An
  unreadable explicit range is an error finding. One info line reports how many added lines and
  commit messages were scanned; with `require_scanned: true`, zero lines over a non-empty range is
  an error instead, so a gate never trusts a scan that read nothing. The `detect` param turns on
  built-in detectors, off by default: `home-path` (`/home/<user>/`, `/var/home/<user>/`,
  `/Users/<user>/`, `C:\Users\<user>\`; a placeholder such as `user`, `alice`, `runner` or
  `$HOME` is not a leak) and `ipv4` (not the documentation ranges, loopback, `0.0.0.0` or an
  address from 224 up, which is multicast or a netmask; a match after `version`, `release` or `oid` on its line, or under the 2.5., 2.16., 1.3.6. and 1.2.840. OID prefixes, is skipped, while a bare quoted dotted quad still is flagged). A hit names only the kind, never the
  match. Blobs under the `detect_exempt` globs (default `**/testdata/**`) are skipped by the
  detectors; messages never are.
- `root-commit`: runs only in `--scope history`. Every root commit of the repository (not only
  those in `--range`) must have exactly the `root_subject` as its subject; idle while it is unset.
  The value is read only from the user config and the private file in the git common dir; neither a
  tracked `.pulsarules.yaml` nor a `--config` file inside the work tree may set it, `enabled`,
  `severity` or an override for this id. A wrongly typed value is a config error, and the configured
  subject is never printed, nor is the actual one: the finding names no value. The commits a shallow
  clone cuts off are not roots; when no true root is visible in a shallow clone an info finding says
  so. An unreadable repository is an error finding.
- `commit-author`: the author email of a commit must equal `expected_email`, compared
  case-insensitively; idle while it is unset. At commit time it judges the identity git would use
  (`git var GIT_AUTHOR_IDENT` and `GIT_COMMITTER_IDENT`, the email part only) while the index holds
  staged changes or the commit-msg hook is running, so an empty commit is judged too; in
  `--scope history` with a `--range` it judges the author and the committer of every commit of the
  range, and with nothing staged and no range it is silent.
  A merge in progress is not judged, and an unreadable identity stays silent at commit time. The
  value is read only from the user config and the private file in the git common dir; neither a
  tracked `.pulsarules.yaml` nor a `--config` file inside the work tree may set it, `enabled`,
  `severity` or an override for this id. A wrongly typed value is a config error, and the configured
  email is never printed, nor is the actual one.

### Tooling analyzers

Analyzers in the tooling group.

<!-- BEGIN GENERATED: Tooling analyzers -->
| ID | Scope | Rule | Severity |
| --- | --- | --- | --- |
| `go-mod-version` | commit | `build` | warning |
| `nolint-reason` | commit | `build` | warning |
| `suppression-expiry` | commit | `build` | warning |
| `lint-config-change` | commit | `lint-config-change` | warning |
| `build-tag-coverage` | commit | `build` | error |
| `go-mod-sibling-replace` | changed | `build` | error |
| `formatter-drift` | changed | `formatter-drift` | error |

| ID | Param | Default | Notes |
| --- | --- | --- | --- |
| `suppression-expiry` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `build-tag-coverage` | `tags` | - | build tags the gate compiles; empty is off |
| `build-tag-coverage` | `exempt` | tools | directories whose build tags are not compared |
| `go-mod-sibling-replace` | `ignore` | - | module paths that may import a sibling without a replace |
| `formatter-drift` | `formatters` | detected | formatters to run; unset detects them, an empty list is off |
| `formatter-drift` | `max_line_length` | 0 | golines line length; 0 reads the golangci config, then 100 |
| `formatter-drift` | `concurrency` | 4 | formatter processes that run at once |
| `formatter-drift` | `timeout_seconds` | 30 | seconds one formatter run may take |
<!-- END GENERATED -->

- `go-mod-version`: a `go` directive with a patch version (`go 1.26.1`; `go 1.26` and `go 1.27rc1`
  are fine) or any `toolchain` directive in a `go.mod`. A `go.mod` that does not parse is one
  finding naming the file.
- `nolint-reason`: a `//nolint` directive with no linter (bare, or an empty name in the list),
  `nolint:all`, or no reason after a second `//`, in any Go file, tests included.
  Other languages need a rule and a reason too: Python `# noqa: E501  # why` and
  `# type: ignore[code]  # why` (a second `#`), ESLint `eslint-disable... rule -- why`,
  `@ts-ignore: why` and `@ts-expect-error: why`, and for Dart `// ignore: rule` and
  Svelte `<!-- svelte-ignore rule -->` a plain comment on the line above (neither tool documents
  an inline reason).
  It also reports a suppression that silences nothing: a `//nolint:<name>` whose linter the
  project's config (`config_path` of `golangci-lint`, else the discovered
  `.golangci.{yml,yaml,toml,json}` at the root, `tools/` or `build/`) leaves off. A name outside the
  golangci-lint 2.16 list is reported under `default: none` or `standard` and not under `all` or
  `fast`, where a newer linter may run unnamed. The delegation's forced linters count as on, and
  with no config, or a `vxc.yml` lint section, it says so once (info). A Dart `ignore:` of a rule
  the nearest `analysis_options.yaml`, or a file it includes, turns off (a `package:` include needs
  `.dart_tool/package_config.json`), and a Python `noqa:` of a code the nearest ruff config ignores,
  are reported too.
  In TypeScript, JavaScript and Svelte it reports three more, only when the nearest config of that
  tool proves the rule off, read without running it. ESLint: `eslint-disable`, `-line` and
  `-next-line` of a rule set `off` or `0` by `eslint.config.{js,mjs,cjs}` or, with no flat config,
  by `.eslintrc.json` or `.eslintrc`, parents included. A flat config counts only an entry with no
  `files`, `ignores`, `basePath` or unknown key, with nothing unreadable after it, and no `/* eslint rule: level */` comment
  in the file. A rule no plugin defines is left to ESLint, which reports it. Biome:
  `biome-ignore`, `-all` and `-start` of a rule or group that `biome.json{,c}` (or the dotted
  name) sets `off` and no `overrides` entry may turn on; a config with `extends` proves nothing. Svelte:
  `svelte-ignore` of a code that `svelte.config.{js,mjs,cjs}` drops in
  `compilerOptions.warningFilter`. A `vite.config.*` in the same or a nearer directory comes
  first, as in `svelte-check`: `svelte.config` counts only beside one that calls `sveltekit()` or
  `svelte()` with no options. `onwarn` does not count: `svelte-check` and the editor ignore
  it, so the directive is still needed there.
  TypeScript configs (`eslint.config.ts`, `svelte.config.ts`), `.eslintrc.{js,cjs,yaml,yml}`,
  `package.json` `eslintConfig` and options passed in `vite.config.*` are not read.
  Type checker directives (`@ts-ignore`, `@ts-expect-error`, `# type: ignore`) are not checked, and
  neither is a directive on an enabled rule that no finding needs: both take the tool's own result.
- `suppression-expiry`: a suppression comment (Go `//nolint`; `eslint-disable*`, `biome-ignore`,
  `@ts-ignore`, `@ts-expect-error`, `svelte-ignore`; Python `# noqa`, `# type: ignore`; Dart
  `// ignore:`, `// ignore_for_file:`; any `pulsarules:` marker) that carries `until: YYYY-MM-DD`.
  A date before today (UTC, the clock is `pass.Context.Now`) is a warning, as is a value that is not
  a real date. A marker with no `until:` is not judged. The summary prints `N waived` for the
  markers whose date has not passed; the engine does not judge reasons, so this counts markers seen
  with a live date, and `nolint-reason` still owns the reason. Test files are exempt.
- `override-reason`: an `overrides` entry with `files` that sets `enabled: false` or a severity
  below the analyzer's own, and has no `reason:`. A finding, never a load error, so an existing
  config keeps loading. Open overrides (preset and personal switches) are not judged. Raised
  thresholds are not judged: the engine has no per-param direction.
- `lint-config-change`: a staged `.golangci.yml` or `.golangci.yaml` that adds an entry to
  `linters.disable`, `linters.exclusions.rules`, `paths` or `presets`, or to `issues.exclude`,
  `exclude-rules`, `exclude-dirs` or `exclude-files`; that removes an entry from `linters.enable` or
  `formatters.enable`, moves `linters.default` down `all > standard > fast > none` or turns a v1
  `enable-all` off or turns a v1 `disable-all` or `fast` on; or a staged `.pulsarules.yaml` that
  disables an analyzer, sets a severity of `off`, downgrades a severity, or overrides one to below
  `error`, in `analyzers` or in an `overrides` entry. The base is the HEAD blob and the files are
  compared as parsed YAML. A merge in progress, a file with no valid YAML and a deleted file are
  skipped. `//nolint` is `nolint-reason`'s. No params.
- `build-tag-coverage`: idle until `tags` lists the build tags the gate compiles. A Go file whose
  `//go:build` expression (or legacy `// +build` lines, when there is no `//go:build`) is false for
  the `tags` plus the current platform is never built, vetted or tested by the gate; each custom
  tag it uses positively and that is absent from `tags` is one finding, at the first file using
  it. `linux || integration` builds by default, so it is silent. GOOS, GOARCH, `go1.N`, `cgo`,
  `netgo` and similar toolchain tags are skipped, as are the `exempt` tags (default `tools`, the
  `//go:build tools` idiom whose file must never compile; setting `exempt` replaces the default).
  A leading BOM is ignored, and so is a constraint inside a leading `/* */` comment.
- `go-mod-sibling-replace`: runs only when a `go.work` exists at the project root; a `go.work` in
  a sub-directory is not read. A workspace module that imports another workspace module without
  a `replace` for it in its own `go.mod` makes `go mod tidy` write a pseudo-version. A `replace`
  in `go.work` does not count. Direct imports (tests of the module itself included) are errors;
  a sibling reached only through a third module is a warning, because the closure is computed per
  module, not per package, and ignores the `_test.go` files of the intermediate modules. Each
  member directory is walked pruning only `vendor`, `testdata`, dot directories and nested
  modules, so a member named `build/` is scanned. Findings sit on the `module` line. A `go.work`
  or member `go.mod` that does not parse is one warning naming the file. `ignore` lists module
  paths to skip.

- `formatter-drift`: a changed, non-generated `.go` file that a configured formatter would change.
  Each file is copied to a temp directory under the OS temp dir and every command runs on the copy
  with the copy's path as its last argument; the file drifts when the command prints anything (the
  `-l` and `--dry-run` forms) or rewrites the copy (a `-w` form). `{max}` in a command becomes
  `max_line_length`. The analyzer is idle until `commands` is set. Each command's program must be a
  bare name from `gofumpt`, `golines`, `gofmt`, `goimports` (no path), and no argument may carry
  `;|&$`, a backtick or a newline; anything else, or a `timeout_seconds` of 0 or less, is an error
  finding naming the key and nothing runs. The copy sits at its module-relative path beside a copy
  of the nearest `go.mod`, so module paths and the Go version are known. A command whose binary is
  not on PATH is one info finding, as is a command that fails or times out on a file, or a worker
  that panics; none of them is ever an error. The formatters are run, not linked,
  so they are not module dependencies. At most `concurrency` files run at once and each file's
  commands share the `timeout_seconds` budget.

### Infra analyzers

Analyzers in the infra group.

<!-- BEGIN GENERATED: Infra analyzers -->
| ID | Scope | Rule | Severity |
| --- | --- | --- | --- |
| `grpc-unknown-code` | commit | `grpc` | error |
| `http-client-timeout` | commit | `http-clients` | warning |
| `url-path-escape` | commit | `http-clients` | warning |
| `migration-dml` | commit | `database` | error |
| `sql-order-tiebreak` | commit | `database` | warning |
| `sql-lock-order` | commit | `database` | warning |
| `table-per-file` | commit | `database` | warning |

| ID | Param | Default | Notes |
| --- | --- | --- | --- |
| `http-client-timeout` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `url-path-escape` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `migration-dml` | `paths` | **/migrations/**/*.sql | globs of the migration files that are judged |
| `sql-order-tiebreak` | `paths` | **/*.sql | globs of the sqlc query files that are judged |
| `sql-order-tiebreak` | `unique_columns` | id | column names that are unique, so an ORDER BY ending in one is stable |
| `sql-order-tiebreak` | `time_columns` | *_at,*_on,*_time,*_date,*_timestamp,created,updated,date,time,timestamp,ts | column names that are time-like and so tie often |
| `sql-order-tiebreak` | `batch_names` | Claim*,Delete*,Mark*,ListDue*,ListStale*,ListExpired* | query name globs of worker batches, which are judged by no order |
| `sql-lock-order` | `paths` | **/*.sql | globs of the sqlc query files that are judged |
| `sql-lock-order` | `unique_columns` | id | column names that are unique, so a lock keyed or ordered by one is safe |
| `table-per-file` | `paths` | **/schema/**/*.sql,**/schemas/**/*.sql,**/schema.sql | globs of the schema files that must create one table each |
| `table-per-file` | `exclude` | **/migrations/** | globs left out of paths; a migration may create several tables |
<!-- END GENERATED -->

- `grpc-unknown-code`: a `codes.Unknown` reference whose package resolves to
  `google.golang.org/grpc/codes`, through any import alias or a dot import, that produces a code: a
  call argument, a return operand, an assignment or var value, or a composite-literal value.
  Comparisons, `case` clauses, composite-literal keys, dot-import selectors on other values and
  `_test.go` files are skipped. Known gap: `codes.Code(2)` and other numeric forms are not flagged.
- `http-client-timeout`: an HTTP client or call with no request timeout, outside tests. Go: an
  `http.Client{...}` literal without `Timeout` (an unkeyed literal is not judged), `http.DefaultClient`
  as a receiver or value, and `http.Get`, `Post`, `Head`, `PostForm`. Python: `requests`
  calls without `timeout=` (a `**kwargs` is not judged), and `httpx` calls and `httpx.Client`/
  `AsyncClient` only with `timeout=None`, since httpx has a 5s default. TypeScript, JavaScript, Svelte: `fetch` with no options
  object or no `signal` key (an options variable or spread is not judged; this is the AbortSignal clause
  of the concurrency rule, which had no analyzer). Dart: a prefixed `package:http` call, or a call on a
  variable bound to `http.Client()`, whose Future is not chained `.timeout(...)`; an unprefixed
  import or a client received as a parameter is not resolved, so it is not judged. A streaming client
  is exempt with `pulsarules:streaming <reason>` on the line above or trailing; no reason is a finding.
- `url-path-escape`: an identifier or field spliced into the path of a URL with no escape. Read from
  the `calls` fact: the string argument of a URL sink is split into literal and value parts (Go
  concatenation and `fmt.Sprintf` verbs, TS template literals, Python f-strings, Dart `$id`
  interpolation) by one dialect table, then one zone walk (scheme and host, then path, then query)
  decides. Sinks: Go `http.NewRequest*`, `http.Get/Head/Post/PostForm`, `url.Parse` and any struct
  literal with a `Path` key; TS `fetch` and `new URL`; Python `requests` and `httpx` verbs; Dart
  `Uri.parse`, `Uri.https/http` and `Uri(path:)`. Exempt: a value left of the first path slash (a
  base URL or host), a bare value that is the whole path, anything after `?` or `#` (the query
  is a different check), a call result such as `url.PathEscape(x)`, `encodeURIComponent(x)`,
  `quote(x)` or `Uri.encodeComponent(x)`, numeric printf verbs, a numeric literal, a parameter or
  field typed int, float, bool, number or UUID, and a non-web scheme such as `postgres`. Known
  gaps: a path built into a variable and passed on later is not followed; Go string constants
  are not in the IR so a constant segment is judged like a value; the Python front end has no
  parameter types, so an `int` parameter is still reported. Test and test-support files are exempt.
- `migration-dml`: an `INSERT`, `UPDATE`, `DELETE`, `MERGE`, `TRUNCATE` or `COPY ... FROM` statement
  in a file matching `paths` (default `**/migrations/**/*.sql`). A `WITH` list or `EXPLAIN` in
  front, and the body of a `DO $$ ... $$` block, are looked through; `CREATE FUNCTION` and trigger
  bodies are skipped, as are comments and quoted strings (backslash escapes only in `E'...'`). A
  keyword inside a statement (`ON DELETE CASCADE`, `FOR UPDATE`) is not a statement. A `--
  pulsarules:reference-seed <reason>` comment above the first statement allows every DML statement
  in the file, above a later one only that statement; a marker with no reason is flagged and allows
  nothing. Known gaps: `COPY ... FROM STDIN` data lines and `DELIMITER` trigger bodies are scanned
  as SQL, and nested block comments are not nested.
- `sql-order-tiebreak`: a sqlc `-- name: X :many` query, or a `:one` query with `LIMIT` or `OFFSET`,
  whose top-level `ORDER BY` ends in a time-like column (`time_columns`) and has no key matching
  `unique_columns` (default `id`, bare or table-qualified). Subqueries, window clauses, comments and
  strings are skipped; only top-level keys count. Exempt: a name matching `batch_names` (default
  `Claim*`, `Delete*`, `Mark*`, `ListDue*`, `ListStale*`, `ListExpired*`), `FOR UPDATE`/`SHARE` and
  `SKIP LOCKED`, and `:exec`. Heuristic: no schema is read, so a
  composite or `*_id` primary key must be added to `unique_columns`; an expression key is not judged.
- `sql-lock-order`: a `FOR [NO KEY] UPDATE` or `FOR [KEY] SHARE` clause, at the top level or inside a
  CTE or subquery, with no `SKIP LOCKED` and no key of its own select matching `unique_columns` in
  `ORDER BY`. Exempt: a `WHERE` that equates a unique column to one parameter or scalar subquery
  with no `OR` (one row), `LIMIT 1`, and a `:one` query. Comments and strings are skipped. Heuristic: a join is judged by the lock's own
  select, so `FOR UPDATE OF` a table is not narrowed, and no schema is read.
- `table-per-file`: a SQL file matching `paths` (default `**/schema/**/*.sql`, `**/schemas/**/*.sql`,
  `**/schema.sql`) and not `exclude` (default `**/migrations/**`) that creates two or more distinct
  tables, reported once at the second `CREATE TABLE`. Names compare case-insensitively, so one table
  created twice counts once. It reads the SQL front end's statement facts; `CREATE TABLE` inside a
  `DO` block or function body is not seen, and a partition (`PARTITION OF`) counts as a table.

### Repo analyzers

Analyzers in the repo group.

<!-- BEGIN GENERATED: Repo analyzers -->
| ID | Scope | Rule | Severity |
| --- | --- | --- | --- |
| `agent-tooling-files` | commit | `agent-tooling-files` | error |
| `foreign-source` | commit | `foreign-source` | error |
| `override-reason` | commit | `lint-config-change` | warning |
| `markdown-link` | commit | `documentation` | warning |
| `stale-doc` | changed | `documentation` | warning |

| ID | Param | Default | Notes |
| --- | --- | --- | --- |
| `agent-tooling-files` | `paths` | - | extra globs of agent tooling files that must not be tracked |
| `agent-tooling-files` | `allow` | - | globs of tracked agent files that are accepted |
| `foreign-source` | `forbidden_languages` | - | languages whose source files must not be tracked; empty is off |
| `foreign-source` | `allow` | - | globs of tracked files that are accepted |
| `stale-doc` | `owners` | none | the pages that describe each part of the code, as {code: globs, docs: paths}; none keeps the analyzer idle |
<!-- END GENERATED -->

- `markdown-link`: a relative link or link definition in a Markdown file whose target is not in the
  repository, or whose `#anchor` names no heading of the target page. A changed page is checked
  whole. An untouched page is checked only for links to a path the change edited, removed or
  renamed, so deleting a page reports every page that still links to it. Anchors follow the GitHub
  form (lower case, punctuation dropped, spaces as `-`, a repeated title numbered `-1`) and also
  match an explicit `id` or `name` attribute and a `{#id}` after the title. Not judged: a link in an
  HTML comment, a line anchor (`#L3`), a URL with a scheme or host, a path that
  starts with `/` or leaves the repository, a target holding a placeholder (`{`, `}`, `$`, `<`,
  `>`), and anything any Markdown reading takes for code. A target without its extension, or with
  `.html`, matches the `.md` page of that name. `--preset minimal` turns it off.
- `stale-doc`: code that changed while none of the pages listed as describing it did. Idle unless the
  project does both things that ask for it: installs the `documentation` skill and sets `owners`, a
  list of `{code: [globs], docs: [paths]}` entries. An entry gives at most one finding, on the first
  changed file its `code` matches; test and generated files do not count, and a change to any one of
  its `docs` is enough. That finding is a reminder: it is printed and does not fail
  the gate, unless the project sets the severity to `error`. A page that does not exist is an
  ordinary finding and fails it. It judges the change and not the
  tree, so `--new-findings` never hides it, and a run over every file finds nothing. In CI the skill
  has to be installed as well, since a checkout does not carry it.

  ```yaml
  analyzers:
    stale-doc:
      params:
        owners:
          - code: ["internal/cli/**"]
            docs: [docs/reference/commands.md]
  ```

### Layout analyzers

Analyzers in the layout group.

<!-- BEGIN GENERATED: Layout analyzers -->
| ID | Scope | Rule | Severity |
| --- | --- | --- | --- |
| `top-level-dirs` | commit | `code-placement-go` | warning |
| `raw-ui-element` | commit | `raw-ui-element` | warning |
| `each-without-key` | commit | `svelte5-reactivity` | warning |
| `effect-only-assign` | commit | `svelte5-reactivity` | warning |

| ID | Param | Default | Notes |
| --- | --- | --- | --- |
| `top-level-dirs` | `allowed` | - | top-level directory names; none keeps the analyzer idle |
| `raw-ui-element` | `elements` | - | raw elements the atoms wrap; none keeps the analyzer idle |
| `raw-ui-element` | `atoms_dir` | src/lib/presentation/atoms | directory whose components may use the raw elements |
| `raw-ui-element` | `shapes` | none | handwritten markup and style shapes with the replacement named; none keeps them idle |
<!-- END GENERATED -->

- `raw-ui-element`: reports two things, each idle until configured. `elements`: a `.svelte` file
  outside `atoms_dir` that opens one of the `elements` as a raw HTML tag (`button`, `input`,
  `table`, ...). The match is the exact lower-case tag name, so a `<Button>` component is never
  flagged. `<script>` and `<style>` bodies, comments, `{...}` expressions and attribute values are
  not markup. A path is inside `atoms_dir` when it starts with it or contains it as a whole
  directory sequence, so a monorepo `web/src/lib/presentation/atoms` is exempt too. `atoms_dir` is
  normalised first (`./` stripped, backslashes read as `/`). `shapes`: each `{match, message,
  allow, files}` entry names a raw markup selector (`p[role=alert]`, `button.primary`,
  `[role=alert]`) or a style declaration (`{box-shadow: var(--shadow)}`) with the replacement
  `message`, which is required. Tag, class and fixed attribute values must match; an expression
  value never matches a fixed value, and style values compare after joining spaces and dropping
  `!important`. `allow` and `files` are globs like `forbidden-call`. Markup comes from Svelte,
  TSX/JSX and Dart widget calls.

- `each-without-key`: a `.svelte` `{#each items as item}` block with no `(key)` expression, or keyed
  by its own index variable (`{#each rows as row, idx (idx)}`). A key is looked for only after the
  top-level `as`, so a cast inside parentheses and a call in a destructuring default are not read as
  one. A block with no `as` is skipped. Script text, comments and attribute values are not markup.

- `effect-only-assign`: a `.svelte` `$effect(() => { ... })` whose block body is nothing but plain
  identifier assignments (`a = b + 1`, `a ??= b`), which is a `$derived`. Compound arithmetic
  (`total += n`) is not a derivation and is left alone. Every right-hand side must read at least
  one name, and none may read a browser global (`window`, `document`, `navigator`, `localStorage`,
  `sessionStorage`, `location`, `matchMedia`, `globalThis`, `self`), so `mounted = true` and
  `width = window.innerWidth` stay effects. It is deliberately narrow: a call, a cleanup `return`,
  a comment, an `await`, a function value, a declaration, a member or index target
  (`el.scrollTop = x`) or a non-block arrow leaves the effect alone. Only the
  `.svelte` script blocks are read, comments and quoted text are blanked before the search, and
  `$effect.pre` is not matched.

### CLI analyzers

Analyzers in the cli group.

<!-- BEGIN GENERATED: CLI analyzers -->
| ID | Scope | Rule | Severity |
| --- | --- | --- | --- |
| `cli-exit-code` | commit | `cli-commands` | warning |

| ID | Param | Default | Notes |
| --- | --- | --- | --- |
| `cli-exit-code` | `allowed` | 0,1,2 | exit codes a command may pass; a list, an integer or comma text |
| `cli-exit-code` | `paths` | cmd/** | globs of the files whose exit calls are judged |
| `cli-exit-code` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
<!-- END GENERATED -->

- `cli-exit-code`: an `os.Exit` or `syscall.Exit` call whose argument is an integer literal
  (a leading `-` or `+` included) outside `allowed` (default 0, 1, 2), in a non-test, non-generated
  Go file matching `paths` (default `cmd/**`). A non-literal argument, including a named
  constant such as `os.Exit(codeBusy)`, is skipped. Only the repository-root `cmd/` tree is
  scanned by default, so an exit inside a helper package under `internal/` is out of scope.
  `allowed` takes a list or a comma-separated string of whole numbers (ints or numeric strings).
  An absent param means the defaults; an explicit empty list means no literal code is allowed.
  A wrong type or a rejected entry is reported as a config finding naming the value, never
  replaced by the defaults.

### Strict analyzers

Analyzers in the strict group. All except `unused-export` are idle by default; `--preset strict`
switches on all but `forbidden-call` and `house-function`, which no preset configures.

<!-- BEGIN GENERATED: Strict analyzers -->
| ID | Scope | Rule | Severity |
| --- | --- | --- | --- |
| `forbidden-import` | commit | `go-strict` | warning |
| `forbidden-call` | commit | `minimalism` | warning |
| `house-function` | commit | `minimalism` | warning |
| `file-role` | changed | `go-strict` | warning |
| `assertion-position` | commit | `go-strict` | warning |
| `unused-export` | changed | `minimalism` | warning |

| ID | Param | Default | Notes |
| --- | --- | --- | --- |
| `forbidden-import` | `imports` | none | forbidden import paths and their subpaths, each a path or a {path, message, allow, files} map (per path) |
| `forbidden-import` | `allow_only` | - | when set, the only import paths allowed, with their subpaths; $gostd is the Go standard library (per path) |
| `forbidden-import` | `allow_tests` | true | let test files import them |
| `forbidden-import` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `forbidden-call` | `calls` | none | forbidden callees, each a name or a {callee, message, allow, files} map; empty is off |
| `forbidden-call` | `allow_tests` | true | let test files make them |
| `forbidden-call` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `house-function` | `homes` | none | home globs whose exported functions may not be redeclared, each a glob or a {home, message, allow, files} map; empty is off |
| `file-role` | `roles` | - | file roles to enforce: ports, errors, models |
| `file-role` | `min_files` | 2 | non-test Go files a package needs before roles apply |
| `assertion-position` | `enabled` | false | turn the rule on; it is off until a project asks |
| `assertion-position` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
| `unused-export` | `public` | pkg/**,**/pkg/** | globs of public API paths, used by another repository |
| `unused-export` | `allow` | - | names that may stay unused |
| `unused-export` | `test_support` | **/testutil/**,**/*test/**,**/tests/**,**/fixtures/**,**/genfixtures/**,**/dbtest/** | globs of test-support code judged like test files |
<!-- END GENERATED -->

- `forbidden-import`: an import of a listed entry or one of its subpaths (aliased and blank imports
  included), in a non-generated file of any language with import facts. A subpath starts after `/`,
  or after `.` in Python. The strict preset lists `regexp`. An entry is a plain path
  or a `{path, message, allow, files}` map: `message` is the suggestion the finding shows, `allow`
  is a list of globs for paths that may import it, and `files` limits the ban to matching paths.
  Every entry that applies to a file counts, so layer rules add up.
  `allow_only` turns the check into an allow list: an import of any other path is reported, relative
  imports excepted (a leading `.`, or in Dart a URI with no scheme). `imports` still wins over it.
  `$gostd` stands for the Go standard library, told apart by a first path element with no dot, so a
  private module named without one also passes. Nothing stands for the built-ins or project aliases
  of other languages: list `node:fs`, `@/` roots and the like. Only the import statements the syntax
  layer records are judged: `export ... from`, `require()`, `import()` and Dart `export` are not.
  Test files are skipped unless `allow_tests` is false. `imports` and `allow_only` can be set per
  path under `overrides`, which is how a mixed-language repo keeps a list to its Go files.

  ```yaml
  # bad: the domain reaches a driver, and nothing lists golang.org/x/term
  # internal/domain/store.go: import "database/sql"
  # internal/tty/tty.go:      import "golang.org/x/term"
  forbidden-import:
    params:
      allow_tests: false
      allow_only: [$gostd, github.com/acme/app]
      imports:
        - {path: database/sql, message: declare a port, files: ["**/internal/domain/**"]}
  # good: internal/infra/store.go imports "database/sql", and golang.org/x/term is listed
  ```
- `sdk-outside-adapter`: an import of a metrics, tracing or error-reporting SDK root (or one of
  its subpaths) outside the adapter that implements the port, in a non-generated file of Go,
  Python, TypeScript, JavaScript, Svelte or Dart. One finding per file, at the first listed
  import. The file is skipped when it is a test or test support, is the entry point (`package
  main`, `__main__.py`, or a Dart `main` or `bin` file), or when its path or package path matches
  `adapters` (compared lowercase); an import is skipped when it is type-only or matches `wiring`.
  `modules` replaces the SDK roots, `wiring` replaces the SDK paths that only expose or wire
  instrumentation, `adapters` replaces the adapter and startup globs, and `test_support` follows
  the other rules. Logging SDKs are left out. It is a reminder: a normal run stays silent, while
  `--reminders` or a strict full run lists it. Known false positives: reading a trace context
  (`trace.SpanContext`) for a header or log, a public option that receives a provider, wiring
  outside `bootstrap` or `cmd`, and an adapter package with no adapter word in its name (add the
  path to `adapters` to accept it).

  ```yaml
  # bad: internal/orders/place.go imports "go.opentelemetry.io/otel"
  # good: the adapter under internal/infra/metrics imports the SDK; the use case calls its port
  sdk-outside-adapter:
    params:
      adapters: ["internal/ocgremlin/**"]
  ```
- `port-call-under-lock`: a method call made while the same function still holds a `Lock` or
  `RLock`, in a non-generated Go file. The receiver has a dot-separated part whose last word is in
  `ports`, and the first word of the method is an event word: `record`, `observe`, `inc`, `emit`,
  `report`, `trace`, `started`, `finished`, `succeeded` or `failed`. `reporter` is left out on
  purpose: in Go it usually writes to the screen and holds the lock to keep output together.
  `ports` replaces the receiver word list and `test_support` follows the other rules. A lock
  released by `defer mu.Unlock()` stays held through the function, while a branch that releases and
  leaves (`return`, `goto` or `panic`) does not free the rest. After a loop, switch, type switch or
  select, a lock stays held only if it is held on every way out: each body or clause end, each
  `break` or `continue` that belongs to it, and for a loop, a switch or type switch without
  `default`, or a select, the state on entry. It does not
  see a port called through a helper function, a call inside `defer func() { ... }()`, `TryLock`,
  `sync.Once`, locks with an argument or a port named outside `ports` (add the name to `ports`).

  ```yaml
  # bad: pool.monitor.Succeeded(event) is called while pool.mu is held
  # good: copy what the event needs, release pool.mu, then call pool.monitor.Succeeded(event)
  port-call-under-lock:
    params:
      ports: [monitor, observer, stats]
  ```
- `forbidden-call`: a call whose callee equals a listed entry, in a non-generated file of any
  language with call facts (Go, Python, TypeScript, JavaScript, Svelte, Dart). An entry is a plain
  callee or a `{callee, message, allow, files}` map. A bare callee (`setTimeout`) matches the call with no
  qualifier, or, in TypeScript, JavaScript and Svelte only, on `window`, `globalThis` or `self`; a
  qualified one (`time.Sleep`) matches that package or receiver; a namespace (`$effect`) also
  matches its members (`$effect.pre`). Test files are skipped unless `allow_tests` is false. It is
  idle with no `calls`, and no preset lists any: a bare `setTimeout` or `requestAnimationFrame`
  also wraps legitimate timers and debouncers, so a project picks its own entries and `allow`
  globs. Overlap in Go: an entry such as `time.Sleep` or `fmt.Println` is also reported by
  `forbidigo` (golangci-lint) when it lists the same call, and `time.Sleep` by `time-discipline`
  as well, so one call can be reported three times. List in `forbidden-call` only callees those two do not already cover, or
  switch the others off for that call.
- `house-function`: a function or a constant holding a function in a changed file whose name
  matches an exported one of the same language family from a configured `homes` entry, in a
  non-generated file of Go, Python, TypeScript, JavaScript, Svelte or Dart. TypeScript, JavaScript
  and Svelte share one family; Go, Python and Dart each stand alone. `homes` is a list of `home`
  globs (or `{home, message, allow, files}` maps): a home is the whole glob, not one file - its
  exported names come from all files it matches, so a new export guards the project without a
  config edit, `files` limits the changed files, `allow` exempts paths and `message` is the
  suggestion shown. Methods, constructors, accessors, object properties and constants that are
  not functions are not judged. Test files count, but Go `_test.go` files are not read as a home,
  and a file matched by any home glob is never reported. When one entry matches several files
  exporting a name, the finding cites the first path alphabetically; when several entries do, the
  first entry in the list wins. A home glob matching no file, a home glob whose files export no
  function or a matched file that cannot be read is a warning at `.pulsarules.yaml:0`. Idle with
  no `homes`; no preset configures it.
- `file-role`: with `ports`, a non-test interface declaration outside `ports.go` (a type constraint,
  an alias and an interface marked `//goverter:converter` are skipped); with `errors`, a `var Err... = errors.New(...)` outside `errors.go`;
  with `models`, a struct named `*Request`, `*Response` or `*DTO` outside `models.go`. Test and
  generated files are skipped, and so are packages under `min_files` source files. For Dart,
  TypeScript, JavaScript and Python `models` applies as a type named `*Request`, `*Response` or `*DTO`
  outside `models.dart`, `models.ts` or `models.py`, and `ports` as an interface-kind type outside
  `ports.dart`, `ports.ts` or `ports.py`: a Dart `abstract interface class`, a TS interface that
  declares a method or call signature (a property-only one is a data shape), a Python `Protocol`
  or `ABC` class. `errors` applies as a top-level `Err...` declaration built by a `...Error` or
  `...Exception` constructor outside `errors.dart`, `errors.ts` or `errors.py`, as Go's sentinel;
  an error class is not judged, as Go does not judge an error struct.
- `assertion-position`: a `var _ I = (*T)(nil)` group that follows a declaration other than the
  imports or another assertion group. Test and generated files are skipped.
- `unused-export`: an exported function or type in a non-test, non-generated file whose name
  appears only at its declaration, counting whole words in every repository source, markup and
  config file, makefile and script that opens with `#!` (comments blanked, directives and `@`
  annotations kept). Names used in their own file, in tests or in generated files stay silent, as do
  implicit names (decorated Python functions and classes, decorated and default TypeScript exports,
  goverter converters, Dart extensions and entry-point pragmas), Python classes nested in a class,
  dictated names, SvelteKit route, hooks and param matcher files, `.d.ts` files, `main`, `init`,
  `allow` names and paths matching `public` (default `pkg/**`, `**/pkg/**`). `test_support` globs are
  skipped like test files; a declaration is only judged in a changed file.
  - A published library is not judged, since its callers live elsewhere. The nearest manifest says
    so: a `package.json` that is not `private` and sets `exports`, `types`, `typings`, `module` or
    `publishConfig`; a `pubspec.yaml` without `publish_to: none`, without `lib/main.dart` and without
    a direct `path:` dependency; a
    `pyproject.toml` with `[project.urls]`; a `go.mod` whose path starts with a host, in a repository
    with no `package main` outside tools, bench, benchmark, benchmarks, examples, scripts, tests
    and `internal`. A manifest that
    does not parse silences the rule. A library that also ships a command, or a Python library
    without that table, lists its paths in `public`.
  - A Python module that no file imports is skipped when the repository uses `import_module`,
    `spec_from_file_location`, `SourceFileLoader`, `iter_modules`, `walk_packages`, `run_path`
    or `__import__`, since a plugin loader finds it by path.
  - It runs at the end of a turn and in the full run, not after an edit nor at commit, so an export
    written before its first caller is reported until that caller exists.
  - Not counted as a use: `.txt`, `.env`, `.graphql`, `.md`, files git ignores, skipped folders such
    as `testdata`, and files over 1 MiB. A type that only proves something at compile time, a class
    found by inheritance and a name built from text go in `allow`.

`--preset strict` also turns on, beyond the three above: `control-flow` with `forbid_else`,
`forbidden-token` with the tokens `util`, `utils`, `helper`, `common`, `misc` and `tt`,
`tool-reference` with the terms `claude`, `anthropic`, `codex`, `opencode`, `copilot`, `chatgpt`,
`co-authored-by` and `pulsarules` (exempting `AGENTS.md`, `CLAUDE.md`, `.claude/**`, `.agents/**`,
`.cursor/**`, `opencode.json`, `.mcp.json` and `.pulsarules*`), and the `magic-number` severity at
warning. The preset also sets
`imports: [regexp]` and `roles: [ports, errors, models]` for the two analyzers above.

For `field-shape` the strict preset turns off the intent skips (`skip_converted_pairs`,
`skip_port_pairs`, `skip_layer_pairs`, `skip_bookkeeping_pairs`, `skip_role_suffix_pairs` and
`skip_component_props_pairs`) and keeps `skip_boundary_pairs` on by design, since a domain type
and its infra or transport mirror cannot be merged. To pick a side, `layer_roles` entries win,
then the outermost `domain`, `infra` or `transport` folder, then the default layer table.

### Clones analyzers

Analyzers in the clones group.

<!-- BEGIN GENERATED: Clones analyzers -->
| ID | Scope | Rule | Severity |
| --- | --- | --- | --- |
| `cross-package-clone` | changed | `code-smells` | warning |
| `type-name-collision` | changed | `naming` | warning |

| ID | Param | Default | Notes |
| --- | --- | --- | --- |
| `cross-package-clone` | `min_packages` | 2 | packages a copied func must span; 0 is off |
| `cross-package-clone` | `min_test_packages` | 3 | test packages a copied test func must span; 0 is off |
| `cross-package-clone` | `min_statements` | 0 | statements a func needs to count as a copy |
| `cross-package-clone` | `min_words` | 8 | words a copied func needs to count as a copy |
| `cross-package-clone` | `allow` | - | func names that may be copied across packages |
| `type-name-collision` | `allow` | - | type names that may repeat across packages |
| `type-name-collision` | `min_packages` | 3 | packages that must declare a name to flag it; 0 is off |
| `type-name-collision` | `suffixes` | Request,Response,Query,Result,Row,Item,Entry | role suffixes that make a type name a collision candidate |
<!-- END GENERATED -->

- `cross-package-clone`: a top-level function body, hashed with identifiers and literals kept and
  comments dropped, found in 2 or more units (a package in Go, a file elsewhere) and in at least
  `min_words` words (default 8); test helpers need `min_test_packages` units (default 3). Bodies
  that use a name of their own unit, or a name imported from different modules, are skipped; a name
  the function declares itself does not count. Methods, overrides, class members, generated files,
  vendor paths, `Error()`, `String()`, `main`, `init`, `TestMain` and the names SvelteKit reads from
  each `+page*`, `+layout*`, `+server*`, `hooks*` and `src/params` file are skipped too.
  `min_statements` is an optional statement floor (default 0). Every copy is its own
  finding, anchored at its own position; the other sites are listed in the suggestion.
- `type-name-collision`: an exported type named a qualifier plus one of `suffixes`, declared in
  `min_packages` or more packages. A bare role name never qualifies, and a type alias
  (`type X = Y`) is not a declaration. Every declaration is its own finding.
- `allow` on both analyzers is an exact name match: there are no globs, and a name is exempt in
  every package. An empty `suffixes` or `allow` list falls back to the defaults rather than
  disabling the check; use `min_packages: 0` to turn the analyzer off.
