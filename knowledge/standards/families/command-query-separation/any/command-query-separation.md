---
id: command-query-separation
name: Command-query separation
description: A command mutates state and returns only an error outcome; a query is side-effect-free and returns a value; never return a status or bool code meant to be branched on - signal failure with an error value compared by identity, not by string or status code.
tags:
    - style
target: rules/domain/command-query-separation.md
---

# Command-query separation

> Split commands from queries. A command changes state and returns only an error outcome (plus the
> created/updated value when the caller needs it back). A query computes a value and causes no
> observable side effect. Never return a status integer or bool that the caller branches on to
> discover success - an error value, compared by identity/type, is for that.

## When

- Deciding what a state-changing method returns.
- Writing a function the caller branches on for success/failure.
- Reviewing a query that quietly mutates, or a command that returns a status code.

## Clauses

### command-mutates-state

### query-returns-value

### callers-branch-failure

### do-not-blend
