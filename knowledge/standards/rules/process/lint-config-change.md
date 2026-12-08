---
id: lint-config-change
name: Lint configuration changes
description: A commit that weakens a lint or governance configuration states why in its body, and code is fixed before a rule is excluded.
tags:
    - git
    - lint
analyzers:
    - lint-config-change
    - override-reason
---

# Lint configuration changes

> Adding an exclusion, a disabled linter, `severity: off`, or a severity downgrade changes what the
> gate protects. Fix the code first; when the exclusion is right, the commit body says why.

Applies to: `.golangci.yml`, `.golangci.yaml` and `.pulsarules.yaml` in every project.

{{define "when"}}
- Adding a linter to `linters.disable` or an entry to the exclusions of `.golangci.yml`.
- Removing a linter from `enable`, lowering `linters.default`, or turning on v1 `disable-all` or `fast` in `.golangci.yml`.
- Adding `enabled: false`, `severity: off` or a lower severity to `.pulsarules.yaml`.
- A lint finding looks easier to silence than to fix.
{{end}}

{{define "must"}}
1. Fix the finding in the code unless the rule is wrong for that code.
2. Scope an exclusion as narrowly as the finding, one path and one linter, never a whole linter.
3. Put the reason in the commit body, so the history explains the weakening:

```yaml
# bad: a blanket disable with no reason anywhere
linters:
  disable:
    - gosec
```

```yaml
# good: one path, one linter, and the commit body says why
linters:
  exclusions:
    rules:
      - path: _test\.go
        linters:
          - gosec
```
{{end}}

{{define "forbidden"}}
- Disabling a linter or analyzer to get a commit through without saying why.
- Reading the analyzer's warning as the reason: it only asks that the reason exist.
{{end}}

{{define "validation"}}
- [ ] Every added exclusion or downgrade has a reason in the commit body.
- [ ] No exclusion is wider than the finding it silences.
{{end}}
