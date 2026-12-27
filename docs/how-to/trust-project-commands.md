# Trust project commands

A cloned repository never runs a command you have not read. The commands of the versioned
`.pulsarules.yaml`, and of a `--config` file inside the work tree, are skipped with one
`delegated-command/untrusted` warning until you grant them:

```sh
pulsarules_cli trust                   # dry: prints each command's exact argv
pulsarules_cli trust --apply           # records a sha256 of that command set
pulsarules_cli trust --config ci/governance.yaml --apply   # the file governance --config reads
```

- The grant lives in `<user config dir>/pulsarules/trusted-commands.json`, keyed by the git common
  dir, so every worktree of a repository shares it. Adding, removing or changing a command voids
  it. A record `--apply` cannot read is kept as `trusted-commands.json.bak`.
- The sha256 also covers every argument that names a regular file inside the work tree: editing
  `lint.sh` in `run: [sh, ./lint.sh]` voids the grant. What an interpreter, `make` or `go run`
  loads from there is not pinned, so review those files as well.
- Commands from the user config, the private `.git/pulsarules.yaml`, a `--config` file outside the
  work tree, and the built-in `ruff` and `tsgo` need no grant.
- Known limit: `.git/pulsarules.yaml` is trusted as yours, so a repository unpacked from a
  downloaded archive that ships a `.git` dir brings its own trusted commands, like `.git/hooks`.
- The [GitHub Action](github-action.md) skips project commands unless you set `trust-project-commands: true`, which
  runs `pulsarules_cli trust --apply` first. A pull request from a fork can then run any command
  it writes into `.pulsarules.yaml` with the job's token and secrets, so enable it only for
  workflows that never run fork pull requests.
