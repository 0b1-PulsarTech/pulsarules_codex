{{clauses "named-result" "named-check"}} - the named result, checked by field name.

Bad:

```python
def describe(result: tuple[User, None] | tuple[None, DomainError]) -> str:
    user, error = result
    return error.code if error is not None else user.name
```

Good:

```python
@dataclass(frozen=True)
class Loaded:
    value: User | None
    error: DomainError | None


def describe(result: Loaded) -> str:
    if result.error is not None:
        return result.error.code
    return result.value.name
```
