```yaml
# bad: CI regenerates code, yet the commit stages it
policy:
  generated_code: ci
# staged: api/service.pb.go
```

```yaml
# good: the generated file stays unstaged; one fixture is allowed
policy:
  generated_code: ci
analyzers:
  generated-in-git:
    params:
      allow: ["testdata/**"]
```
