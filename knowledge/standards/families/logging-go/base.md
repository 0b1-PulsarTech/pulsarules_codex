---
family: logging-go
languages: [go]
---

# Logging - log/slog family

## Applies to

Applies to: all production logging in a Go project. Canonical reference: `log/slog` directly, no
wrapper logger.

## Clauses

### slog-only-injected

Use `log/slog` only. Convenience funcs (`slog.Info`) only at the top of `main()`/boot; inside
libraries and handlers take a `*slog.Logger` from the constructor or context, or use a package logger
bound once (see [[logging#inject-the-logger]]).

- Forbidden: `fmt.Println`/`log.Printf`/third-party loggers in production code.

- Forbidden: Positional slog args; `slog.Info` and its siblings inside libraries, since they read the
  global logger at each call.

### typed-attributes-only

Always typed attributes: `slog.String`, `slog.Int`, `slog.Any`, `slog.Group`. Never positional
`slog.Info("msg", "key", v)` (sloglint rejects it).

- Check: Logging uses `slog` typed attributes only; no positional kv; no `fmt.Println`.

### log-error-once

Log an error exactly once, at the top of the call chain: `slog.Error("msg", slog.String("error",
err.Error()))`.

### lowercase-short-messages

Lowercase, short, no-trailing-punctuation messages; `snake_case` attribute keys
(`request_id`, `user_id`).

- Check: Messages lowercase, no trailing punctuation; keys `snake_case`.

### setdefault-in-main

Set `slog.SetDefault` in `main()` before any other call; never in a library.

- Forbidden: `slog.SetDefault` in a library.

- Check: Libraries take a `*slog.Logger` or bind one once; `slog.SetDefault` set in `main()` first.
