```yaml
# bad: allow hides every Python file, so the rule forbids nothing
analyzers:
  foreign-source:
    params:
      forbidden_languages: [python]
      allow: ["**"]
```

```yaml
# good: one fixture directory is accepted
analyzers:
  foreign-source:
    params:
      forbidden_languages: [python, javascript]
      allow: ["testdata/fixtures/**"]
```
