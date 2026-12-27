---
family: security
languages: [go]
---

# Security family

## Applies to

Applies to: any code touching secrets, input, SQL, auth, or containers.

## Clauses

### load-secrets-from-env

Load secrets from env into a typed `Config` via a config loader.
Never `os.Getenv` outside the config package. Never commit secrets;
`.env` is local-only and gitignored.

- Forbidden: Committing secrets; `os.Getenv` outside the config package.

- Check: Secrets loaded via the config loader only; no stray `os.Getenv`; source fields zeroed.

### zero-secret-fields

Zero the secret source field after registering it so cleartext does not linger in a long-lived
struct. Treat `Config` as read-only after boot.

### validate-network-inputs

Validate all network inputs at the boundary (HTTP body/query/path, gRPC request, webhook
payload) using typed binding/validation before calling the use case. Use cases assume valid input
and enforce business invariants, returning a domain invalid/conflict error.

- Check: All inputs validated at the transport boundary before the use case.

- Forbidden: Validating input inside the use case (boundary responsibility) or passing unvalidated input
  through.

### never-log-credentials-or-bodies

Never log Authorization headers, JWTs, raw request/response bodies, or customer PII. IDs are
fine; log a redacted summary (`slog.Int("body_size", n)`) when unsure.

- Forbidden: Logging secrets, Authorization headers, JWTs, raw bodies, or PII.

- Check: No secrets/tokens/PII/raw bodies in any log line.

### sql-via-generated-queries

All DB access goes through generated queries (sqlc); never string-concatenate SQL (gosec G201).
Migrations with `DROP`/irreversible `ALTER` need explicit reviewer sign-off.

- Forbidden: String-concatenated SQL; hand-rolled JSON bypassing proto contracts.

- Check: SQL only via generated queries; zero string-built queries (gosec G201 clean).

### jwt-verified-at-middleware

JWT/identity: keys generated once by a config-gen tool; middleware verifies the signed identity
and stores claims on context; use cases consume the principal, never re-parse a token. Token
expiration is mandatory.

- Check: JWT verified at middleware; use cases read the principal, not raw tokens; expiry enforced.

- Forbidden: Re-parsing a JWT inside a use case.

### pin-images-and-dependencies

Pin container base images by digest (no `:latest`); pin dependencies (`go mod tidy`).

- Forbidden: `:latest` or unpinned base images; mutating `Config` after boot.

- Check: Container base images pinned by digest; deps pinned in `go.mod`.

### verify-tls-certificates

Every client verifies the certificate chain and the host name of its peer (`tls-verify-off`), and a
test of a real peer does too; the check skips test files, so review covers those. A private authority goes into the trust store of that client;
turning verification off is never the fix for a failing chain. A peer whose protocol encrypts with no
certificate to check says so where the setting is: `pulsarules:unverified-tls <reason>`, or the
reasoned suppression of the linter that reads the same line (`//nolint:gosec // <reason>`,
`# noqa: S501  # <reason>`).

- Forbidden: A setting that turns certificate or host name verification off with no written reason.

- Check: No client or context runs with verification off and no reason beside it (`tls-verify-off`).

### obey-gosec

Obey gosec; justify any suppression inline: `// #nosec G<n>: <reason>`.

### no-pii-in-pprof-labels

Never put PII or a secret in a `runtime/pprof` goroutine label. A module declaring `go 1.27`
prints a goroutine's pprof labels in its traceback header
(`goroutine 1 [running] {user_id: "..."}:`), so a value attached purely for profiling
correlation becomes cleartext in the crash dump that `recover()` middleware, a supervisor, or a
crash reporter forwards straight into logs. It leaks through two paths:
`pprof.SetGoroutineLabels` with no restore leaks on its own goroutine's panic, and
`pprof.Do` - whose deferred restore does protect its own goroutine - still leaks under
`GOTRACEBACK=all` when a different goroutine panics while the labeled one is alive. Label with an
opaque correlation id (trace/span id) instead of a user id, email, or token. Do not treat
`GODEBUG=tracebacklabels=0` as the fix: it is a deployment flag the consumer can lose, not a
property of the code.

- Forbidden: A user id, email, token, or any PII as a `runtime/pprof` goroutine label value - Go 1.27 prints
  labels in panic traceback headers.

- Check: No `runtime/pprof` goroutine label carries PII or a secret; correlation labels are opaque ids.

### never-print-secrets

Never print a token, secret, password or API key, or the contents of a key file, to a log or
 smoke-script output; `secret-log` flags such a name passed to `slog`, `log` or `fmt` print
 calls, and skips `_test.go` files. Out of scope: zap, logrus, `fmt.Errorf`, `s.Token()`.

- Forbidden: A token, secret, password or API key in a log or smoke-script output line.

- Check: No secret-named value reaches a `slog`, `log` or `fmt` print call (`secret-log` clean).
