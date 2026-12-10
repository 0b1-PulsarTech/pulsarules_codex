---
family: formatter-drift
languages: [go]
---

# Formatter drift family

## Applies to

Applies to: every Go project that formats with gofumpt and golines.

## Clauses

### run-formatters-on-change

Run the formatters on every changed Go file before committing; do not hand-format.

- Forbidden: Committing a changed Go file that gofumpt or golines would still rewrite.

- Check: `gofumpt -l` and `golines --dry-run` print nothing for every changed Go file.

### project-line-length

Use the line length the project's golangci configuration sets: golines `max-len` (v2) or lll
`line-length` (v2 `linters.settings`, v1 `linters-settings`), and 100 when it sets none.

- Forbidden: Lowering the configured line length to make existing drift disappear.

- Check: The line length matches the project's golines `max-len`.

### name-formatters-in-param

Name the formatters in the `formatters` param, a list of bare names from `gofumpt`, `golines`,
`gofmt`, `goimports`, `dart` (it judges `.dart` files only, `dart format`) and `ruff` (it
judges `.py` files only, `ruff format`, with the nearest ruff config); the analyzer
is idle without it. The analyzer builds every command line
itself, so a name with arguments, any other name or the old `commands` key is a config error that
runs nothing.

### install-formatters-on-gate-machine

Install the formatters on the machine that runs the gate; the analyzer reports an info finding,
never an error, when one is missing.
