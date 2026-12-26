---
id: config
name: Config
description: Typed Config loaded once from TOML + env via a config loader; env names are package-private constants; no os.Getenv outside config; secrets zeroed after load.
tags:
    - go
    - config
dependencies:
    - startup
linters:
    - forbidigo
    - depguard
target: rules/domain/config.md
---

# Config

> Typed `Config` loaded once from TOML + env via a config loader; env names are package-private
> constants; no `os.Getenv` outside the config package; secrets zeroed after load.

## When

- Adding a config field.
- Loading configuration at boot.
- Binding an env variable to a typed field.

## Clauses

### define-typed-config

### load-once-boot

### bind-env-through-loader

### zero-secret-fields

### provide-example-config

### bootstrap-owns-switches

### generate-example-config

### validate-at-boot
