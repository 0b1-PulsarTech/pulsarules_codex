{{clauses "build-tags"}} - a build tag keeps the integration tests out of the default `go test`, and the dev tools
live in their own `tools/` module.

```go
//go:build integration

package thingrepo

import "testing"

func TestRepoInsert(t *testing.T) {
	t.Parallel()
}
```

```text
// tools/go.mod
module example.test/acme/tools

tool github.com/golangci/golangci-lint/v2/cmd/golangci-lint
```

{{clauses "enforced-by-analyzer"}} - a directive names a linter the config turns on.

```go
// Bad: funlen is off in .golangci.yml, so this silences nothing.
//nolint:funlen // long table of cases
func route() {}
```

```go
// Good: no directive for a linter that does not run.
func route() {}
```

{{clauses "build-tag-coverage"}} - a tag no gate run sets leaves the file uncompiled.

```go
// Bad: no gate run passes -tags integration, so this file is never compiled.
//go:build integration

package store

const driver = "sqlite"
```

```yaml
# Good: the gate runs `go test -tags integration ./...` and the config says so.
analyzers:
  build-tag-coverage:
    params:
      tags: [integration]
```

{{clauses "git-init-explicit-branch"}} - an explicit initial branch.

```go
// Bad: the branch name depends on the machine's git config.
func initRepo(dir string) error {
    return exec.Command("git", "-C", dir, "init", "-q").Run()
}
```

```go
// Good: the branch is explicit.
func initRepo(dir string) error {
    return exec.Command("git", "-C", dir, "init", "-q", "-b", "main").Run()
}
```
