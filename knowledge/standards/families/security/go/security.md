---
id: security
name: Security
description: Secrets via typed config (zeroed after load), no secrets/PII in logs, validate inputs at the boundary, SQL via generated queries, JWT verified at middleware, images pinned by digest.
tags:
    - go
    - security
dependencies:
    - config
    - database
linters:
    - gosec
analyzers:
    - golangci-lint
    - pprof-labels
    - secret-log
    - tls-verify-off
enforced_by:
    "never-print-secrets": [secret-log]
    "verify-tls-certificates": [tls-verify-off]
target: rules/domain/security.md
---

# Security

> Secrets only via typed config (zeroed after load), no secrets/PII in logs, validate all inputs at
> the transport boundary, SQL only through generated queries (no string concat), JWT/identity
> verified at middleware, base images pinned by digest.

## When

- Loading secrets or credentials.
- Writing a log line that could touch PII or tokens.
- Attaching `runtime/pprof` goroutine labels for profiling or tracing correlation.
- Validating user/network input at a boundary.
- Constructing or executing SQL.
- Working with JWT/identity verification.
- Editing a Containerfile/Dockerfile or pinning dependencies.

## Clauses

### load-secrets-from-env

### zero-secret-fields

### validate-network-inputs

### never-log-credentials-or-bodies

### sql-via-generated-queries

### jwt-verified-at-middleware

### pin-images-and-dependencies

### verify-tls-certificates

### obey-gosec

### no-pii-in-pprof-labels

### never-print-secrets
