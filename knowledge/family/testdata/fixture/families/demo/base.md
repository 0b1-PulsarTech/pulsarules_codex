---
family: demo
languages: [go, dart]
variants: [named]
---

# Demo family

## Applies to

Applies to: any {{.subject}} function that can fail.
The principle is stated in [[demo-go#result-form]].

## Clauses

### result-form

A function returns {{.result}}, never {{.raises}}.
Past 3 results, name them.

- Forbidden: {{.raising}} to signal failure.
- Check: Every function returns {{.result}}.

### caller-checks

A caller checks the error first: {{.check}}.

- Forbidden: A value used before its error is checked.

### catch-at-boundary

Catch at the boundary of an API that {{.api_raises}} and convert it.

- Check: Every raising API is wrapped once.

### log-once

Log an error once, where it is handled.

## Variant: named

### named-result

Return {{.named}} for every result.
