{{clauses "result-form" "wrap-with-cause" "match-by-kind"}} - `(T, error)` last, a verb-led wrap, a sentinel check.

Bad:

```go
func Get(id string) (*Thing, error) {
	thing, err := load(id)
	if err != nil && err.Error() == "not found" {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error while loading: %v", err)
	}
	return thing, nil
}
```

Good:

```go
var ErrNotFound = errors.New("not found")

func Get(id string) (Thing, error) {
	thing, err := load(id)
	if errors.Is(err, ErrNotFound) {
		return Thing{}, apperr.NotFound("thing", id)
	}
	if err != nil {
		return Thing{}, fmt.Errorf("get thing: %w", err)
	}
	return thing, nil
}
```

{{clauses "wrap-adds-context"}} - a wrap that says what failed, a constructor returned directly instead of a bare `%w`.

Bad:

```go
func Save(thing Thing) error {
	if err := store.Put(thing); err != nil {
		return fmt.Errorf("%w", err)
	}
	return nil
}
```

Good:

```go
func Save(thing Thing) error {
	if err := store.Put(thing); err != nil {
		return fmt.Errorf("save thing: %w", err)
	}
	return nil
}

func Find(id string) (Thing, error) {
	return Thing{}, apperr.NotFound("thing", id)
}
```
