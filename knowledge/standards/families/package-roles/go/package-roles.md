---
id: package-roles
name: Role-suffixed package names
description: Name a package by its role with a short role suffix - serv, repo, rpc, ctrl, errs - never a uc prefix, so a controller never shares a name with its use case; test helpers end in test, doubles start with fake, fixtures end in fix.
tags:
    - go
    - style
target: rules/style/package-roles.md
---

# Role-suffixed package names

> A package name says what the package does for the system. A role suffix keeps neighbours apart: the
> use case `wishlist`, its repository `wishlistrepo`, its controller `wishlistctrl`.

## When

- Creating a package or choosing its name.
- Two packages in one feature would otherwise share a name.
- Naming a test helper, a test double or a fixture package.

## Clauses

### role-suffix

### controller-suffix

### test-package-names

### generic-name-ban
