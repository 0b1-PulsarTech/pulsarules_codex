---
family: config-layout
languages: [go]
---

# Config layout family

## Applies to

Reference tools: `BurntSushi/toml`; a typed env binder.

## Clauses

### typed-config-env-updater

Load a typed `Config` through a defaults function and an env updater that binds package-private (never public) env-name constants to its fields.

### read-env-in-config-only

Read the environment only inside the config package, never with `os.Getenv` elsewhere.

### load-once-read-only

Load the configuration once via the loader and treat it as read-only after boot; never commit a real `conf.toml` with secrets.

### example-config-committed

Commit `conf.example.toml` and gitignore the real config.
