Clause 10.

```go
// bad: hack for now
func load(id string) {}
// good
func load(id ID) {}
```

Clauses 10 and 11 - a workaround that stays says why in words, and no comment cites a card.

```go
// bad
func retry(send func() error) error {
	// Workaround, see ACME-42.
	return errors.Join(send(), send())
}
```

```go
// good
func retry(send func() error) error {
	// Workaround because the gateway drops the first call after a deploy.
	return errors.Join(send(), send())
}
```
