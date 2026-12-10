```go
window := window.Window{
    Min: 1_000_00, Max: 50_000_00, Step: 500_00, Currency: money.BRL,
}

if err := window.Validate(proposed); err != nil {
    // ErrBelowMin / ErrAboveMax / ErrOffStep / ErrCurrency -> map to 422
}
clamped := window.Clamp(aiSuggested) // snaps to nearest in-range, step-aligned
steps := window.Steps()              // allowed values for UI selectors
```

Money is minor-unit `int64`, never float:

```go
amount := money.FromMinor(1_500_00, money.BRL)
```

Rigid AI output (validated before render; never auto-applied):

```go
type Proposal struct {
    TemplateID    entities.ID
    ProposedValue money.Money
    ValidUntil    time.Time
    Variables     []tplate.ResolvedVar
}
```

Versioned windows: a logical `template_id` with rows per `version` chained by `supersedes_id`; edit
a version in place only while no record references it; once referenced, an edit creates a new
`version`. A record pins the exact `template_version_id` it was validated against. A sent record is
append-only; renegotiation is a new revision row (`revision_number++`, `supersedes_id` -> prior,
same `root_id`); only the terminal revision closes.
