---
family: logging
languages: [any]
---

# Logging family

## Applies to

Applies to: all production logging, in any language or logging library.

## Clauses

### inject-the-logger

Take the logger from the constructor or the request context. A module logger bound once and never
rebound is accepted (`package-level-var` exempts it); a logger looked up or swapped at the call is not.

- Forbidden: Looking up a global logger at the call, or rebinding a module logger.

- Check: The logger is injected (constructor/context), or bound once at the top of the module.

### typed-attributes

Attach structured, typed key-value attributes to every log call; never format variable data into
the message string.

- Forbidden: Formatting variable data into the message string instead of a structured attribute.

- Check: Logging uses structured, typed attributes; no data formatted into the message string.

### log-error-once

Log an error exactly once, at the top of the call chain. Do not log and return the same error
(see [[errors]]).

- Check: Each error logged once at the chain top, never logged-and-returned.

- Forbidden: Logging an error then returning it (log or return).

### never-log-secrets

Never log secrets, tokens, Authorization headers, raw request/response bodies, or PII. IDs are
fine; log a redacted summary (a size or count) when unsure.

- Forbidden: Logging secrets, tokens, raw bodies, or customer PII.

- Check: No secrets/tokens/PII/raw bodies in logs.
