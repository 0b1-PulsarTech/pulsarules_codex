---
family: errors
languages: [go, dart, typescript, python]
variants: [named]
---

# Errors family

## Applies to

Applies to: any {{.subject}} function that can fail with a domain error: validation, a not-found lookup, a retryable operation.
{{.no_throws}}
This is the {{.lang}} counterpart of [[errors]]'s `(T, error)`.

## Clauses

### result-form

Return {{.result}}; never {{.raises}} to signal failure.
Past 3 results, return {{.named}}.

- Forbidden: {{.raising}} to signal failure.
- Check: Failures return {{.result_short}}.

### named-option

Positional is the default; `errors: {result_form: named}` in `.pulsarules.yaml` returns {{.named}} instead ([[{{.rule}}-named]]).

### one-side-set

Error {{.unset}}: the value is the result. Error {{.set}}: the value is meaningless.

- Forbidden: {{.both}}.
- Check: Exactly one side carries the outcome.

### caller-checks

Check the error before using the value: {{.check}}.
A function that documents a partial result, like a stream read, is read before its error.

- Forbidden: A value used before its error is checked.
- Check: Call sites check the error first.

### catch-at-boundary

Convert an API that {{.api_raises}} ({{.raising_apis}}) to the result in one wrapper; the {{.exception}} never travels past it.

- Forbidden: An API {{.exception}} escaping its wrapper.
- Check: Each API that {{.api_raises}} is wrapped once.

### no-silent-swallow

Never take every error and drop it: name the kind you expect, or return, report or re-raise what arrived.
When dropping it is right, a comment inside the handler says why.

- Forbidden: A handler that takes every error and does nothing with it.
- Check: No handler drops an error with no written reason.

### raise-only-boot

{{.raise_noun}} only {{.where}}, never for a recoverable failure.

- Forbidden: {{.forbid_raise}}.
- Check: {{.check_raise}}

### wrap-with-cause

Wrap a failure crossing a {{.unit}} boundary: {{.wrap}}.
Lead with a verb ({{.verbs}}), not "error while".

- Forbidden: A wrap that drops the cause.
- Check: Boundary errors are wrapped {{.wrapped_with}} and verb-prefixed.

### wrap-adds-context

A wrap carries a message of its own that says what the caller was doing; a wrap with no message adds nothing.
When a linter demands a wrap only to accept the call, add the domain error constructors to the linter's ignore list and return the constructor's error directly.

- Forbidden: A wrap with no message of its own.
- Check: Every wrap states the action that failed.

### match-by-kind

Match an error by kind ({{.match}}), never by its message text.

- Forbidden: Matching on message text.
- Check: Errors match by kind.

### closed-error-type

The error type is {{.closed}}; this rule changes delivery (returned, not {{.thrown}}), never the type.

- Check: The error's type is {{.error_type}}.

### status-at-transport

A use case returns the domain error; the transport maps its code to a status. {{.status_how}}
Never write {{.transport}} status in a use case.

- Forbidden: Writing {{.transport}} status in a use case.
- Check: Use cases write no status.

### join-multiple

Fold several errors into one with {{.join}}.

- Check: Errors fold with {{.join}}.

### standard-error-only

Use {{.stdlib}}; never {{.banned}}.

- Forbidden: {{.banned}}.
- Check: No use of {{.banned}}.

### message-shape

Messages are lowercase, acronyms included, unpunctuated.
Error messages MUST be low-cardinality: variable data (ids, paths, input) goes in {{.field}}, never in the text.

- Forbidden: A capitalized or punctuated message; variable data in the text.
- Check: Messages are lowercase, unpunctuated and data-free.

### log-once

Log an error once, where it is handled; never log and return it.

- Forbidden: Logging an error and returning it.
- Check: An error is logged once.

## Variant: named

### named-result

Return {{.named_form}} for every result, never {{.positional}}; {{.async_named}}.

- Forbidden: A positional result in a project on `errors.result_form: named`.

### named-check

Check the error by name first: {{.named_check}}.

- Forbidden: Reading `result.value` before checking `result.error`.
