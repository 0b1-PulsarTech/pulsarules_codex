---
family: commit-author
languages: [any]
---

# Commit author family

## Applies to

Applies to: every repository whose owner fixed an author email.

## Clauses

### commit-with-configured-email

Commit with the configured email: set `user.email` per repository when the global one differs.

- Forbidden: Committing with a work or throwaway email in a repository that expects another one.

### expected-email-private-only

Set `expected_email` only in the user config or the private file in the git common dir, never in a
tracked `.pulsarules.yaml`: the loader refuses it there, as it refuses `enabled`, `severity`
and an override for this analyzer.

### check-reads-author-and-committer

At commit time, with changes staged or from the commit-msg hook, the check reads the author and
the committer email git would use; with nothing staged, outside the hook and with no `--range` it
is silent. In `--scope history --range` it reads both emails of every commit of the range, so a
wrong one is found before the range is published.

- Check: `governance --scope history --range <range>` reports no `commit-author` finding before publishing.

### finding-names-no-email

The finding names only the commit and the field: neither the actual email nor the configured one
is printed.
