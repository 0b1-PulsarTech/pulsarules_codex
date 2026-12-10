---
id: coded-errors
name: Coded domain error
description: One base error type per domain with Is, Unwrap and a code, constructors per category, one table mapping the code to every transport, and one function per driver converting driver errors.
tags:
    - go
    - errors
dependencies:
    - errors
target: patterns/domain/coded-errors.md
---

# Coded domain error

> A domain has one error type carrying a code and the wrapped cause. The code is the contract: a
> single table maps it to an HTTP status, a gRPC status and a database state, so no transport invents
> its own mapping. It is the concrete shape of [[errors#status-at-transport]]: the `*Error` implements the
> `statusCoder` interface by returning the table status for its code.

## Applies to

## When

- Defining the error type of a domain or module.
- Mapping domain errors to HTTP, gRPC or SQLSTATE.
- Converting a driver error into a domain error.

## Clauses

### one-base-type

### one-transport-table

### one-converter-per-driver

### sentinels
