Clause 5 - a decision is a typed comment with its source.

```text
bad:  comment "we agreed to ship on Friday"
good: comment kind=decision "Ship the release on Friday. Source: owner answer, link to the thread."
```

Clause 9 - dates come from a source.

```text
bad:  start_date=2026-01-01 target_date=2026-01-02   (guessed so the chart looks full)
good: start_date=2026-03-04 target_date=2026-03-11   (tag v1.2.0 and the release note of that tag)
```
