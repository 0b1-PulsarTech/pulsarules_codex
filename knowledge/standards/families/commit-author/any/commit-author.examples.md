```yaml
# user config, not tracked
analyzers:
  commit-author:
    params:
      expected_email: dev@example.test
```

```sh
git config user.email dev@example.test
```

The forbidden form:

```sh
git -c user.email=me@work.example.test commit -m ":memo: docs: Note"
```
