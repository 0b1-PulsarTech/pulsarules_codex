---
id: dependency-injection
name: Dependency injection
description: Constructor-based DI via an injector (remy); RegisterConstructor* only; consumer-declared interfaces; bootstrap is the only switchboard; no service-locator usage.
references:
    - goremy-di
tags:
    - go
    - di
linters:
    - depguard
target: rules/architecture/dependency-injection.md
---

# Dependency injection

> Constructor-based DI via an injector (source repos use `remy`/goremy-di with
> `Config{DuckTypeElements: true}`): `RegisterConstructor*` only, consumer-declared interfaces,
> the bootstrap is the only switchboard, no service-locator usage outside bootstrap.

## When

- Registering a service, repository, facade, or router in the injector.
- Deciding singleton vs per-request factory lifetime.
- Wiring a use-case or repository `di.go`.
- Choosing how to inject something at resolve time.

## Clauses

### register-constructors-only

### consumer-declared-interfaces

### repository-di-bindings

### bootstrap-owns-selection

### singleton-or-factory

### constructors-take-dependencies

### inject-at-resolve-time

### injector-built-once

### keep-duck-typing-enabled

### decorate-unowned-binds
