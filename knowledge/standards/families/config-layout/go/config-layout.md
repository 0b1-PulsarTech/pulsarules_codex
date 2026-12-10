---
id: config-layout
name: Config layout
description: Typed Config struct loaded from TOML + env; a defaults function; an env updater with private name constants; conf.example.toml committed, real config gitignored.
tags:
    - go
    - config
dependencies:
    - config
target: patterns/bootstrap/config-layout.md
---

# Config layout

> Typed `Config` struct loaded from TOML + env; a defaults function; an env updater that binds
> package-private env-name constants to fields; shared cross-app types in a shared infra-config
> module; `conf.example.toml` committed, real config gitignored.

## Applies to

## When

- Adding a config field.
- Loading configuration at boot.
- Sharing config types across apps.

## Clauses

### typed-config-env-updater

### read-env-in-config-only

### load-once-read-only

### example-config-committed
