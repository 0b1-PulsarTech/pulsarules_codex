---
family: history-leak
languages: [any]
---

# History leak family

## Applies to

Applies to: every repository whose history is rewritten or published, run with `--scope history`.

## Clauses

### keep-private-names-out

Keep the owner's private names out of every blob and every commit message that is published. A name
removed in a later commit is still in the history, so the scan reads each added blob, not only the
final tree.

- Forbidden: Fixing a leak with a follow-up commit and publishing both: the blob stays in the range.

- Check: `governance --scope history --range <range>` reports no `history-leak` finding before publishing.

### private-terms-private-config

Set `private_terms` of `history-leak` in the user config (`pulsarules/pulsarules.yaml` under the user
config directory) or the private file in the git common dir, never in a tracked `.pulsarules.yaml`:
the loader refuses it there, because the list itself names the private projects. Neither a tracked
file nor a `--config` file inside the work tree may set `enabled`, `severity` or an override for
this analyzer either.

- Forbidden: A `private_terms` list in a tracked config file.

- Check: `private_terms` is set only in the user or private config layer.

### tool-terms-reused

The tool terms are the `terms` param of `tool-reference`; the same list is reused, so there is
one place to maintain it.

### whole-word-match

A match is a whole word, case-insensitive: `acme` matches `Acme Corp` and not `acmeless`.

### bounded-blob-read

A blob over 1 MiB is read up to its first 1 MiB and binary or UTF-16 blobs are skipped, so the scan
stays bounded in memory; the skipped blobs are listed by short id in one info finding.

### never-echo-private-term

The analyzer never echoes a private term, so a CI log does not become the leak. A path that holds
one is replaced by the short blob id and the commit in the finding, and every path of a blob is
checked, so a copy or a move into a term-named directory is caught.

### author-and-committer-scanned

The author and committer name and email of each commit are scanned too; a hit names only the commit
and the field.

### upstream-range

An upstream counts only when it is a remote-tracking ref. Otherwise the range is
`HEAD --not --remotes`, and without remotes the whole history; an info line names the range used.
