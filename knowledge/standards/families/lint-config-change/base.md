---
family: lint-config-change
languages: [any]
---

# Lint configuration changes family

## Applies to

Applies to: `.golangci.yml`, `.golangci.yaml` and `.pulsarules.yaml` in every project.

## Clauses

### fix-the-code-first

Fix the finding in the code unless the rule is wrong for that code.

### scope-exclusion-narrowly

Scope an exclusion as narrowly as the finding, one path and one linter, never a whole linter.

- Check: No exclusion is wider than the finding it silences.

### reason-in-commit-body

Put the reason in the commit body, so the history explains the weakening.

- Forbidden: Disabling a linter or analyzer to get a commit through without saying why.

- Forbidden: Reading the analyzer's warning as the reason: it only asks that the reason exist.

- Check: Every added exclusion or downgrade has a reason in the commit body.
