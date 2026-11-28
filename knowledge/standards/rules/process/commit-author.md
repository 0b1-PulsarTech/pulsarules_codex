---
id: commit-author
name: Commit author
description: Every commit is authored with the one email the owner configured, so no work identity leaks into a personal history or the reverse.
tags:
    - git
    - commits
analyzers:
    - commit-author
---

# Commit author

> The author email of a commit equals `expected_email` of the `commit-author` analyzer, which the owner
> sets in the user or private config. It is idle while unset.

Applies to: every repository whose owner fixed an author email.

{{define "when"}}
- Cloning a repository onto a machine with another global git identity.
- Before publishing a range, to confirm every commit carries the right author.
{{end}}

{{define "must"}}
1. Commit with the configured email: set `user.email` per repository when the global one differs.
2. Set `expected_email` only in the user config or the private file in the git common dir, never in a
   tracked `.pulsarules.yaml`: the loader refuses it there, as it refuses `enabled`, `severity` and an
   override for this analyzer.
3. At commit time, with changes staged or from the commit-msg hook, the check reads the author and
   the committer email git would use; with nothing staged, outside the hook and with no `--range` it
   is silent. In `--scope history --range` it reads both emails of every commit of the range, so a
   wrong one is found before the range is published.
4. The finding names only the commit and the field: neither the actual email nor the configured one
   is printed.

```yaml
# user config, not tracked
analyzers:
  commit-author:
    params:
      expected_email: dev@example.test
```

```sh
git config user.email dev@example.test
```
{{end}}

{{define "forbidden"}}
- Committing with a work or throwaway email in a repository that expects another one.

```sh
git -c user.email=me@work.example.test commit -m ":memo: docs: Note"
```
{{end}}

{{define "validation"}}
- [ ] `governance --scope history --range <range>` reports no `commit-author` finding before publishing.
{{end}}
