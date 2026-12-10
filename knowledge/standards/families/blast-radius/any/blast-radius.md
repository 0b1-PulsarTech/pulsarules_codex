---
id: blast-radius
name: Blast radius
description: Before a change lands, name the one safety fact that makes it safe, look past text search for what it can break, report Risks, Cleared and Before merging, and prove the fact with one runnable command, changing nothing while you assess.
tags:
    - process
    - risk
target: rules/process/blast-radius.md
---

# Blast radius

> Assess what a change can break before it merges. Name the single fact that would make it safe,
> hunt for what search cannot see, and prove the fact by running something. Adapted in our own
> words from the MIT-licensed pstack `blast-radius` skill in the public cursor/plugins repository,
> with thanks.

## When

- About to change a signature, a persisted or wire format, a config key, a flag or a dependency.
- Planning or scouting a change whose callers are not obvious.
- A reviewer is asked how far a diff reaches.

## Clauses

### name-safety-fact

### look-past-text-search

### report-three-headings

### prove-fact-by-running

### assess-read-only
