---
family: proposal-window
languages: [go]
---

# Proposal window family

## Applies to

Reference tools: a bounded-value engine; a money type (minor-unit int64).

## Clauses

### validated-window

Build a `Window{Min, Max, Step, Currency}` from a stored template row; gate any proposed value with
`Window.Validate` (`ErrBelowMin`/`ErrAboveMax`/`ErrOffStep`/`ErrCurrency`, mapped to 422).

### clamp-and-steps

Clamp AI-suggested values to policy with `Window.Clamp` (snaps to the nearest in-range, step-aligned
value); generate UI step selectors with `Window.Steps`.

### minor-unit-money

Represent money as minor-unit `int64` (`money.FromMinor(1_500_00, money.BRL)`); never float.

### rigid-proposal

Produce rigid `Proposal`/`Suggestion` structs (validated before render, never auto-applied, never
re-parsed from AI free text).

### versioned-windows

Version windows: a logical `template_id` with rows per `version` chained by `supersedes_id`.
Edit a version in place only while no record references it; once referenced, an edit creates a new `version`.
A record pins the exact `template_version_id` it was validated against.

### append-only-revisions

Keep sent records append-only; renegotiation is a new revision row (`revision_number++`,
`supersedes_id` -> prior, same `root_id`); only the terminal revision closes.

### windows-from-stored-rows

Take every default window from stored rows, never from a package-level definition.
