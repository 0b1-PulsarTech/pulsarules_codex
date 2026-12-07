{{clauses "named-structs" "consumer-ports"}} - a named struct at the boundary, a small consumer-declared port, accept interfaces and return concrete types.

Bad:

```go
type Port interface {
	Get(id string) (map[string]any, error)
	Put(id string, data map[string]any) error
	Delete(id string) error
	List() ([]map[string]any, error)
}

func NewStore() Port { return nil }
```

Good:

```go
type ThingID string

type Thing struct {
	ID   ThingID
	Name string
}

type Store interface {
	Get(id ThingID) (Thing, error)
}

type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }
```

{{clauses "whole-compare"}} - compare a comparable struct whole.

Bad:

```go
type Event struct {
	ID       string
	Kind     string
	Operator string
	StartsAt time.Time
}

func sameEvent(left, right Event) bool {
	return left.ID == right.ID && left.Kind == right.Kind && left.StartsAt.Equal(right.StartsAt)
}
```

Good:

```go
type Event struct {
	ID       string
	Kind     string
	Operator string
	StartsAt time.Time
}

func inUTC(event Event) Event {
	event.StartsAt = event.StartsAt.UTC()
	return event
}

func sameEvent(left, right Event) bool {
	return inUTC(left) == inUTC(right)
}
```

{{clauses "field-groups"}}

Bad:

```go
type Invoice struct{ BillName, BillCity, BillPostal string }
```

Good:

```go
type Address struct{ Name, City, Postal string }

type Invoice struct{ Bill Address }
```
