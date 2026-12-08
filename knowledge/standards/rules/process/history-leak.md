---
id: history-leak
name: History leak
description: No private term or tool reference enters a blob or a commit message of a range about to be published; the private terms live only in the user or private config.
tags:
    - git
    - security
analyzers:
    - history-leak
enforced_by:
    "2": [history-leak]
---

# History leak

> Before a range is published, every blob it adds and every commit message in it is scanned for the
> tool references of `tool-reference` and for the `private_terms` of the owner, as whole words.

Applies to: every repository whose history is rewritten or published, run with `--scope history`.

{{define "when"}}
- Publishing a branch, or tagging a release.
- Rewriting or scrubbing history before it leaves the machine.
- Adding a name, a path or a host that belongs to a private project.
{{end}}

{{define "must"}}
1. Keep the owner's private names out of every blob and every commit message that is published. A name
   removed in a later commit is still in the history, so the scan reads each added blob, not only the
   final tree.
2. Set `private_terms` of `history-leak` in the user config (`pulsarules/pulsarules.yaml` under the user
   config directory) or the private file in the git common dir, never in a tracked `.pulsarules.yaml`:
   the loader refuses it there, because the list itself names the private projects. Neither a tracked
   file nor a `--config` file inside the work tree may set `enabled`, `severity` or an override for
   this analyzer either.
3. The tool terms are the `terms` param of `tool-reference`; the same list is reused, so there is
   one place to maintain it.
4. A match is a whole word, case-insensitive: `acme` matches `Acme Corp` and not `acmeless`.
5. A blob over 1 MiB is read up to its first 1 MiB and binary or UTF-16 blobs are skipped, so the scan
   stays bounded in memory; the skipped blobs are listed by short id in one info finding.
6. The analyzer never echoes a private term, so a CI log does not become the leak. A path that holds
   one is replaced by the short blob id and the commit in the finding, and every path of a blob is
   checked, so a copy or a move into a term-named directory is caught.
7. The author and committer name and email of each commit are scanned too; a hit names only the commit
   and the field.
8. An upstream counts only when it is a remote-tracking ref. Otherwise the range is
   `HEAD --not --remotes`, and without remotes the whole history; an info line names the range used.

```yaml
# user config, not tracked
analyzers:
  history-leak:
    params:
      private_terms: [acme]
```
{{end}}

{{define "forbidden"}}
- A `private_terms` list in a tracked config file.
- Fixing a leak with a follow-up commit and publishing both: the blob stays in the range.

```text
:memo: docs(readme): Describe the acme integration
```
{{end}}

{{define "validation"}}
- [ ] `governance --scope history --range <range>` reports no `history-leak` finding before publishing.
- [ ] `private_terms` is set only in the user or private config layer.
{{end}}
