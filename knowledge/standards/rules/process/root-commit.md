---
id: root-commit
name: Root commit
description: The root commit carries the one subject the owner configured, so a history reads the same everywhere.
tags:
    - git
    - commits
analyzers:
    - root-commit
---

# Root commit

> The subject of every root commit equals `root_subject` of the `root-commit` analyzer, which the
> owner sets in the user or private config. It is idle while unset.

Applies to: every repository whose owner fixed a root commit subject.

{{define "when"}}
- Creating a repository or its first commit.
- Rewriting history, where the root commit is recreated.
{{end}}

{{define "must"}}
1. Make the root commit subject exactly the configured `root_subject`, byte for byte.
2. Set `root_subject` only in the user config or the private file in the git common dir, never in a
   tracked `.pulsarules.yaml`: the loader refuses it there, as it refuses `enabled`, `severity` and an
   override for this analyzer.
3. Check every root, not only the first: a history with unrelated roots is judged root by root.
   A shallow clone cuts the history, so its boundary commits are not roots; when no true root is
   visible the analyzer says so in an info finding and judges nothing.
4. The finding prints no subject: neither the actual one nor the configured one.

```yaml
# user config, not tracked
analyzers:
  root-commit:
    params:
      root_subject: ":ghost: Initial Commit"
```

```text
:ghost: Initial Commit
```
{{end}}

{{define "forbidden"}}
- A root commit whose subject differs from the configured one, even by case or spacing.

```text
Initial commit
```
{{end}}

{{define "validation"}}
- [ ] `governance --scope history` reports no `root-commit` finding after a rewrite.
{{end}}
