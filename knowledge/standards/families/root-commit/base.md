---
family: root-commit
languages: [any]
---

# Root commit family

## Applies to

Applies to: every repository whose owner fixed a root commit subject.

## Clauses

### subject-equals-root-subject

Make the root commit subject exactly the configured `root_subject`, byte for byte.

- Forbidden: A root commit whose subject differs from the configured one, even by case or spacing.

- Check: `governance --scope history` reports no `root-commit` finding after a rewrite.

### root-subject-private-only

Set `root_subject` only in the user config or the private file in the git common dir, never in a
tracked `.pulsarules.yaml`: the loader refuses it there, as it refuses `enabled`, `severity` and an
override for this analyzer.

### check-every-root

Check every root, not only the first: a history with unrelated roots is judged root by root.
A shallow clone cuts the history, so its boundary commits are not roots; when no true root is
visible the analyzer says so in an info finding and judges nothing.

### finding-prints-no-subject

The finding prints no subject: neither the actual one nor the configured one.
