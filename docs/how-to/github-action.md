# Run governance in GitHub Actions

The repository root is a composite action. It installs pulsarules with `go install` at the given
version (with the grammar tags, no curl or shell installer) and runs `governance --all-files`.

```yaml
permissions:
  contents: read
  security-events: write # only for sarif: true

steps:
  - uses: actions/checkout@v7
  - uses: 0b1-PulsarTech/pulsarules_codex@main
    with:
      version: latest
      preset: recommended
      args: --scope full
      sarif: "true"
```

| Input | Default | Meaning |
|---|---|---|
| `version` | `latest` | module version for `go install` (tag, commit or `latest`) |
| `preset` | project config | `recommended`, `strict` or `minimal` |
| `args` | empty | extra `governance` arguments, split on spaces (for example `--range main..HEAD`) |
| `sarif` | `false` | write `pulsarules.sarif` and upload it with `github/codeql-action/upload-sarif` |
| `go-version` | `stable` | handed to `actions/setup-go` |
| `trust-project-commands` | `false` | run `pulsarules_cli trust --apply` first, so the project's delegated commands run; never for fork pull requests (see [Trust project commands](trust-project-commands.md)) |

With `sarif: "true"` the run uses `governance --format sarif`, so findings appear as code-scanning
annotations on the pull request. The upload happens even when the gate fails, and the step then
fails with the gate's exit code. Pin the action to a commit SHA in your own workflow.

`pulsarules_cli governance --format sarif` is also usable alone: SARIF 2.1.0 goes to stdout, the
summary to stderr, and the exit codes do not change.
