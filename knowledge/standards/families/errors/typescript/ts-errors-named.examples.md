{{clauses "named-result" "named-check"}} - the named object, narrowed by field name.

Bad:

```ts
type Loaded = readonly [User, null] | readonly [null, DomainError];

function describe(result: Loaded): string {
  const [user, error] = result;
  return error !== null ? error.code : user.name;
}
```

Good:

```ts
type Loaded = { value: User; error: null } | { value: null; error: DomainError };

function describe(result: Loaded): string {
  if (result.error !== null) {
    return result.error.code;
  }
  return result.value.name;
}
```
