---
family: startup
languages: [go]
---

# Startup family

## Applies to

Applies to: process startup and package initialization.

## Clauses

### import-time-purity

Import-time purity: packages only define symbols. No I/O, connections, goroutines, timers, env
reads, or registrations in `init()`. Allowed exceptions: driver `_` imports in `main.go` with a
comment, and compile-time `var _ Iface = (*impl)(nil)` assertions.

- Check: No side effects at import/`init()`; only driver registration / interface assertions.

- Forbidden: Side effects in `init()` or at package load.

### keep-main-thin

Keep `main()` thin (~15-20 lines): load config, open the DB, run migrations (if gated), build
the injector, wire boot, run the server. `panic` only here on impossible boot states.

- Check: `main()` is thin and follows the config -> DB -> migrations -> injector -> server sequence.

- Forbidden: `panic` outside `main()` (libraries return errors).

### effects-inside-main

Connections, goroutines, file reads, and env access happen inside `main()` -> the bootstrap
composition root, never at package load.

- Forbidden: Connections, goroutines, or env reads at package load.

### setdefault-in-main-first

`slog.SetDefault` is set in `main()` before any other call.

- Forbidden: `slog.SetDefault` in a library.

- Check: `slog.SetDefault` set in `main()` first.

### no-package-level-state

No caches, clients, config, or mutexes at package level; the package-var policy and its
exemptions live in [[code-smells]] (`package-level-var`). Singletons live in the injector (see
[[dependency-injection]]); shared state is a field of a constructor-built value, passed
explicitly (see [[concurrency]]).

- Check: No package-level var outside the [[code-smells]] exempt set; singletons in the injector.

- Forbidden: A package-level var outside the [[code-smells]] exempt set (`package-level-var`), mutable or not.
