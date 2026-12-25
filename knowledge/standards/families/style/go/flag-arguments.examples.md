{{clauses "no-flag-param" "no-output-arg" "no-variadic-index"}} - two named functions or a named enum instead of a bool, a returned value instead of an output argument, and no positional variadic index.

Bad:

```go
func Send(message Message, urgent bool) error { return nil }

func load(id string, out *Thing) error { return nil }

func first(names ...string) string { return names[0] }

func notify(message Message) error { return Send(message, true) }
```

Good:

```go
type Priority string

const (
	PriorityNormal Priority = "normal"
	PriorityUrgent Priority = "urgent"
)

func Send(message Message, priority Priority) error { return nil }

func load(id string) (Thing, error) { return Thing{}, nil }

func join(names ...string) string { return strings.Join(names, ",") }

func notify(message Message) error { return Send(message, PriorityUrgent) }
```

{{clauses "small-arity"}} - past the limit, a named parameter struct.

Bad:

```go
func Ship(name, street, city, postal, country, carrier string) error { return nil }
```

Good:

```go
type Shipment struct {
	Name, Street, City, Postal, Country, Carrier string
}

func Ship(shipment Shipment) error { return nil }
```
