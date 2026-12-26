# Your first check

In about five minutes you will wire pulsarules into a new Go project, see it report two findings,
fix them, and see it refuse a badly written commit message. You need Go 1.27, git and
`pulsarules_cli` on `PATH` ([install the binary](../../README.md#install)).

## 1. Create a project

```sh
mkdir hello && cd hello
git init -b main .
go mod init example.test/hello
```

`go mod init` may write a patch version, such as `go 1.27.1`. Change that line of `go.mod` to
`go 1.27`: the patch version is a finding of its own.

## 2. Install the git hooks

```sh
pulsarules_cli install --project . --components git-hooks
```

This part of the install writes only the git hooks. It ends with:

```text
installed git hooks: commit-msg,pre-commit
installed governance binary
```

## 3. Write a file with two problems

Save this as `main.go`:

```go
package main

import "fmt"

// main greets.
func main() {
	n := "world"
	fmt.Printf("hello %s\n", n)
}
```

Stage it and run the check the `pre-commit` hook runs:

```sh
git add -A
pulsarules_cli governance --project . --scope commit
```

Each block names the analyzer, the skill that explains the rule, and the place:

```text
  main.go:5 main carries a doc comment
  main.go:7 variable "n" is a single letter

0 error(s), 2 warning(s), 0 info(s)
```

The exit code is 0, because only a finding of error severity fails the check.

## 4. Fix them

Delete the comment, rename `n` to `name`, then run the same two commands again:

```text
governance: no findings
```

## 5. Commit

First try a message with no form:

```sh
git commit -m "add greeting"
```

The `commit-msg` hook refuses it, with one error for the missing emoji, one for the missing type
and one for the lower case letter. Now give it the form the rule asks of a first commit:

```sh
git commit -m ":ghost: Initial Commit"
```

The commit goes through. From here on every commit in this project is checked the same way.

## Where to go next

- Install the skills and the agent hooks as well: [install reference](../reference/install.md).
- Change a limit or turn an analyzer off: [configuration](../reference/configuration.md).
- See what each analyzer looks for: [analyzer reference](../reference/analyzers.md).
- Understand the later checks: [which check runs when](../explanation/which-check-runs-when.md).
