# pulsarules_codex

Engineering standards kept as Markdown, and one Go binary, `pulsarules_cli`, that puts them to
work. The binary embeds the standards and:

- renders them into AI agent skills and installs them into a project or your home directory, for
  Claude Code, Codex, Antigravity, opencode, Cursor, or any agent that reads a root `AGENTS.md`;
- installs hooks that remind the agent to load the skills a file needs, and git hooks that check
  each commit;
- runs the governance analyzers, which check a Go, Dart, Python, TypeScript, JavaScript or Svelte
  project against the standards.

The standards live in `knowledge/standards/`: rules, patterns and workflows as Markdown with YAML
frontmatter, and one `skills.yaml` that composes them into skills. The binary embeds that tree with
`//go:embed` and renders skills on demand; nothing it derives is committed. With `--root DIR` the
commands read `DIR/knowledge` from disk instead, so an edited rule shows up without a rebuild.

## Install

Go 1.27 or newer is the only requirement. The binary needs no cgo and never runs Node.

```sh
go install -tags grammar_subset,grammar_subset_python,grammar_subset_rust,gotreesitter_no_copyleft \
  github.com/0b1-PulsarTech/pulsarules_codex/cmd/pulsarules_cli@latest
```

Without the tags, gotreesitter links about 120 extra grammar scanners, some GPL-3.0 or MPL-2.0,
which makes the binary larger and changes the license of a distributed binary.

From a checkout, `task build:bin` writes `build/bin/pulsarules_cli` with the same tags.

Then install the skills and hooks into a project, or globally:

```sh
pulsarules_cli install --project /path/to/project --all
pulsarules_cli install --global --all
pulsarules_cli install --project . --skills go-style,errors-logging,commits
```

The skills, the hooks, the MCP servers and every flag are in the
[install reference](docs/reference/install.md). `uninstall` reverses it.

## Use

```sh
pulsarules_cli governance --project .                    # full check of the files git reports as changed
pulsarules_cli governance --project . --scope changed    # quick check of the branch, after each slice
pulsarules_cli gate --project .                          # build, test, governance and history of the branch
```

Limits, severities and paths are set in an optional `.pulsarules.yaml`
([configuration](docs/reference/configuration.md)).

## Documentation

- New here: [your first check](docs/tutorials/first-check.md).
- Get one thing done: [GitHub Actions](docs/how-to/github-action.md),
  [trust project commands](docs/how-to/trust-project-commands.md),
  [replace a merge script](docs/how-to/replace-a-merge-script.md),
  [coordinator bots](docs/how-to/coordinator-bots.md).
- Look something up: [commands](docs/reference/commands.md),
  [configuration](docs/reference/configuration.md), [analyzers](docs/reference/analyzers.md),
  [hooks](docs/reference/hooks.md), [gate and merge](docs/reference/gate.md).
- Understand why: [which check runs when](docs/explanation/which-check-runs-when.md).

The whole list is in [docs/README.md](docs/README.md).

## Credits and licences

This project is licensed under the MIT licence in `LICENSE`. The binary links these modules:

- `github.com/Zzzen/typescript-go`, a fork of `microsoft/typescript-go` (Apache-2.0): the
  TypeScript, JavaScript and Svelte parser.
- `github.com/go-json-experiment/json` (BSD-3-Clause).
- `github.com/wrapped-owls/goremy-di` (MIT): dependency injection.
- `golang.org/x/mod`, `golang.org/x/sync`, `golang.org/x/sys`, `golang.org/x/term` and
  `golang.org/x/text` (BSD-3-Clause).
- `gopkg.in/yaml.v3` (MIT and Apache-2.0).

`go version -m <binary>` prints the exact versions.
