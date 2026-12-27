# Delegated commands

A project can hand a check to its own tool and get the output back as findings. The formats are
`dart-analyze-json`, `ruff-check-json` (`ruff check --output-format=json`), `tsc-text`
(`tsc --noEmit --pretty false`, or the same flags on `tsgo`) and `svelte-check-machine-verbose`
(`svelte-check --output machine-verbose`), `biome-json` (`biome lint --reporter=json`),
`shellcheck-json1` (`shellcheck -f json1 <files>`), `sqruff-json` (`sqruff lint --format=json`),
`actionlint-json` (`actionlint -format '{{json .}}'`) and `sarif-2.1.0` (any SARIF 2.1.0 output); `dart-analyze-json` looks like:

```yaml
delegated:
  - id: dart-analyze            # unique; not a built-in analyzer id
    dir: apps/mobile            # optional; must stay inside the project
    format: dart-analyze-json
    rule: dart-style            # optional rule attached to the findings
    run: [dart, analyze, --format=json]
```

- A project with Python files and `ruff` on PATH gets `ruff check` by default, as findings
  `ruff/<code>`, with no entry. Its own `ruff-check-json` entry replaces it, and `analyzers.ruff.enabled: false`
  turns it off. The `strict` preset also adds `ruff` to the formatter-drift formatters.
  A project with no ruff config of its own gets a recommended rule set on top of the ruff defaults: `raise`
  without `from`, mutable defaults, missing annotations, unused arguments, dropped `asyncio` tasks, bare suppressions, hard-coded secrets, requests without a timeout, skipped
  certificate checks, weak hashes, shell calls and SQL built from strings. Test files are exempt from the `S`,
  `ANN` and `ARG` rules. A `ruff.toml` or a `[tool.ruff]` table anywhere in the project switches the set off, so
  the project's own `ignore` list always wins. `BLE001`, `S110` and `S112` are ignored and the `G` codes are left
  out, since `swallowed-error` and `interpolated-log` judge those lines and read the reason beside them;
  `external` keeps a `# noqa: BLE001` from being called unused. To keep the set there, copy it:

  ```toml
  [tool.ruff.lint]
  extend-select = [
    "B006", "B904", "TRY002",
    "ANN001", "ANN201", "ANN401", "ARG001", "ARG002", "RUF006", "PGH003", "PGH004",
    "S105", "S106", "S107", "S108", "S113", "S323", "S324", "S501", "S602", "S605", "S608",
  ]
  ignore = ["BLE001", "S110", "S112"]
  external = ["BLE001", "S110", "S112"]
  ```
- `run` is executed without a shell, and only once you grant it (see [Trust project commands](../how-to/trust-project-commands.md)).
- Delegated commands run only at full and history scope: a plain `governance` run, and the `pre-push`
  hook when the pushed commit is checked out in a clean worktree.
- A change to a `.ts` or `.tsx` file with `tsgo` on PATH runs `tsgo` by default in every
  directory holding a `tsconfig.json`, as findings `tsgo/<code>`. A `tsc-text` entry on that
  directory replaces it, a `svelte.config.*` beside it leaves it to svelte-check (tsgo cannot read
  `.svelte`), and `analyzers.tsgo.enabled: false` turns it off.
- A change to a `.ts`, `.tsx`, `.mts` or `.cts` file (not `.js` or `.svelte`) with `biome` on PATH
  runs `biome lint` by default in every directory holding a `biome.json` that has no `biome.json`
  in an ancestor directory (a nested config extending the root is covered by the root run), as
  findings `biome-lint/<rule>`. `noUnusedVariables` and `noUnusedImports` are skipped, since they misfire on Svelte template references. A SQL change with `sqruff` on PATH
  runs it in every directory holding a `.sqruff`, as `sqruff/<rule>`. A shell change with `shellcheck` on PATH
  runs it once over every listed `.sh` and `.bash` file, as `shellcheck/sc<code>`, and a YAML change
  in a repo with `.github/workflows/` files runs `actionlint` once at the root. Both are skipped
  without the tool, and a `delegated:` entry of the same format replaces the built-in.
  `hadolint` (every `Containerfile` and `Dockerfile*`), `tflint` (`*.tf` files or a `.tflint.hcl`,
  recursive from the root) and `zizmor` (`.github/workflows/`) run the same way over SARIF, as
  `hadolint/<code>`, `tflint/tflint_<rule>` and `zizmor/zizmor_<audit>`; only a `delegated:`
  entry running the same binary replaces one.
  A Nix change runs `deadnix` (as `deadnix/dead_code`) and `statix` (as `statix/<code>`) once at
  the root, and a SQL change with files under a `migrations` directory runs `squawk` over those
  files, as `squawk/<rule>` (hyphens turned into `_`; squawk reads Postgres only, so its parse
  errors are warnings). All three are skipped without the tool, and a `delegated:` entry of
  the same format replaces the built-in.
- `sarif-2.1.0` reads any tool that prints SARIF 2.1.0 (for example `bandit -f sarif`,
  `hadolint -f sarif`, `trivy ... --format sarif`, `semgrep --sarif`). Each `runs[].results[]` entry
  becomes `<id>/<rule>` (the rule id lowercased, other characters turned into `_`; the tool name is
  a prefix only when one output holds several tools). `level` maps `error` to error, `warning` (or
  no level, then the rule's default) to warning, and `note` or `none` to info. The first
  `physicalLocation` gives the path (relative, or `file://` made relative to the project) and
  `startLine`; the column is not kept. Results with `suppressions` or a `baselineState` of
  `unchanged` are skipped. Go linters that golangci-lint already runs (gosec, staticcheck, revive
  and the like) belong in golangci-lint, not in `sarif-2.1.0`, or each finding is reported twice.
- Two optional entry keys tune any format: `exits` lists the exit codes that mean "findings were
  found" (default: the format's own, `[1]` for `sarif-2.1.0`; any other non-zero exit is a
  `<id>/failed` finding), and `min_severity` (`info`, `warning` or `error`) drops findings below it.

  ```yaml
  delegated:
    - id: bandit
      format: sarif-2.1.0
      run: [bandit, -r, ., -f, sarif, -q]
      exits: [1]
      min_severity: warning
  ```
- Each run has a 5 minute timeout and a 32 MiB cap per output stream.
- Findings are `<id>/<code>` with the tool's severity, plus `<id>/unavailable` (the tool is
  missing, or `dart pub get` has not run), `<id>/config`, `<id>/timeout`, `<id>/failed` and
  `<id>/dropped` (diagnostics on paths outside the project). Tune them under `analyzers.<id>` or,
  for one code or path, in `overrides` with a sub-id such as `dart-analyze/unused_import`.
