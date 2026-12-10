---
id: frameworks-as-plugins
name: Frameworks and the database are plugins
description: Frameworks, the database engine, and the web are details kept behind ports; their imports live only in cmd, adapter, and infra packages, the concrete is chosen at the composition root, and no framework base-type or annotation leaks into the domain.
tags:
    - go
    - architecture
    - modularity
linters:
    - depguard
target: rules/architecture/frameworks-as-plugins.md
---

# Frameworks and the database are plugins

> Treat every framework, database engine, and the web itself as a replaceable detail behind a port,
> not as the thing your domain is built on. Framework and driver imports are confined to `cmd/`,
> adapter, and `internal/infra/**` packages; the concrete choice is made only at the composition
> root; the domain embeds no framework base-type and carries no framework annotation.

## When

- Adding a web framework, ORM/ent runtime, DB driver, broker client, or vendor SDK.
- Deciding which package may import that dependency.
- Wiring the concrete implementation at bootstrap.
- Reviewing whether a framework has leaked into the domain.

## Clauses

### framework-is-a-plugin

### framework-imports-confined

### select-at-composition-root

### no-framework-in-domain-types

### defer-framework-decision
