---
id: generated-in-git
name: Generated code in git
description: When CI produces generated code, a commit never stages it; the repository policy decides.
tags:
    - git
    - generated
analyzers:
    - generated-in-git
---

# Generated code in git

> A repository whose `policy.generated_code` is `ci` regenerates code in CI, so a commit that stages a
> generated file is an error unless an `allow` glob accepts it.

Applies to: repositories that set `policy: {generated_code: ci}`. Under `own-commit` (the default) generated
code is committed on its own and this rule is idle.

{{define "when"}}
- Staging output of a code generator, such as `*.pb.go` or `*.sql.go`, or any file with a generated-code header.
- A repository switches its generated code from committed to CI-produced.
- A fixture must stay committed even though CI produces the real file.
{{end}}

{{define "must"}}
1. Record the choice once with `policy.generated_code: ci` in `.pulsarules.yaml`; it sets the
   `generated_in_git` param of this analyzer to false, which is what turns it on.
2. Keep generated files out of the index and have CI regenerate them. Deleting or untracking one
   (`git rm`, `git rm --cached`) is never judged, so the switch itself can be committed. Versioned Atlas
   migrations are source, not generated output, and are committed.
3. A path counts as generated when it carries a generated header or matches the `generated` globs (the
   `commit-size` defaults, plus any you add). With `--range` each commit in the history range is judged too.
   A staged merge is not judged, and the finding names the files rather than one path, because findings on a
   generated file are suppressed by the pipeline.
4. Accept a committed exception with an `allow` glob scoped to that file or directory.

```yaml
# bad: CI regenerates code, yet the commit stages it
policy:
  generated_code: ci
# staged: api/service.pb.go
```

```yaml
# good: the generated file stays unstaged; one fixture is allowed
policy:
  generated_code: ci
analyzers:
  generated-in-git:
    params:
      allow: ["testdata/**"]
```
{{end}}

{{define "forbidden"}}
- Staging a generated file under the `ci` policy without an allowlist entry.
- An `allow` glob that covers every generated file to silence the check.
{{end}}

{{define "validation"}}
- [ ] No staged file is generated code unless an allow glob names it.
- [ ] The policy matches how the repository really produces generated code.
{{end}}
