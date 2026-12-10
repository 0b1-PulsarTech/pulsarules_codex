```yaml
# bad: a blanket disable with no reason anywhere
linters:
  disable:
    - gosec
```

```yaml
# good: one path, one linter, and the commit body says why
linters:
  exclusions:
    rules:
      - path: _test\.go
        linters:
          - gosec
```
