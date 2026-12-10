---
family: generated-in-git
languages: [any]
---

# Generated code in git family

## Applies to

Applies to: repositories that set `policy: {generated_code: ci}`. Under `own-commit` (the default) generated
code is committed on its own and this rule is idle.

## Clauses

### record-ci-policy

Record the choice once with `policy.generated_code: ci` in `.pulsarules.yaml`; it sets the
`generated_in_git` param of this analyzer to false, which is what turns it on.

- Check: The policy matches how the repository really produces generated code.

### keep-generated-out-of-index

Keep generated files out of the index and have CI regenerate them. Deleting or untracking one
(`git rm`, `git rm --cached`) is never judged, so the switch itself can be committed. Versioned Atlas
migrations are source, not generated output, and are committed.

- Forbidden: Staging a generated file under the `ci` policy without an allowlist entry.

- Check: No staged file is generated code unless an allow glob names it.

### generated-path-detection

A path counts as generated when it carries a generated header or matches the `generated` globs (the
`commit-size` defaults, plus any you add). With `--range` each commit in the history range is judged too.
A staged merge is not judged, and the finding names the files rather than one path, because findings on a
generated file are suppressed by the pipeline.

### allow-narrowly

Accept a committed exception with an `allow` glob scoped to that file or directory.

- Forbidden: An `allow` glob that covers every generated file to silence the check.
