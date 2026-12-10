A report, bad and good:

```text
bad:  Grep found no other callers, so this is safe.
good: Safety fact: no stored record carries the old field.
      Risks: internal/store/load.go:41 still reads it for records before v3.
      Cleared: no other-language consumer (RUN `grep -r oldfield ./clients`, no hits).
      Before merging: run the migration over the v2 fixtures (RUN: 0 records changed).
```
