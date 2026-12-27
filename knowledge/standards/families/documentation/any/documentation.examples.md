One page that serves two needs, split:

```text
bad:  docs/cache.md              how the cache works, all its keys, and how to clear it
good: docs/explanation/caching.md     why entries expire instead of being invalidated
      docs/reference/cache-keys.md    every key, its type and its default
      docs/how-to/clear-the-cache.md  the steps to clear it in production
```

A moved page:

```text
bad:  docs/setup.md now says "moved to docs/how-to/set-up.md"
good: docs/setup.md is gone and the three pages that linked to it name the new path
```

The map from code to pages, in `.pulsarules.yaml`:

```yaml
analyzers:
  stale-doc:
    params:
      owners:
        - code: ["internal/cli/**"]
          docs: [docs/reference/commands.md]
```
