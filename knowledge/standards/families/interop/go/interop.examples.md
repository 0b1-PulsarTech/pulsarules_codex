Clauses 1 and 2 - the consumer declares the smallest facade port; the facade struct wraps the
provider's use case.

Bad:

```go
package billing

import (
	"context"

	"example.test/acme/internal/domain/usecases/customer"
)

func Charge(ctx context.Context, lookup *customer.GetCustomer, id string) error {
	_, err := lookup.Execute(ctx, id)
	return err
}
```

Good:

```go
// billing/ports.go
package billing

import "context"

type CustomerFacade interface {
	Exists(ctx context.Context, id string) (bool, error)
}
```

```go
// interop/facades/customerfacade/facade.go
package customerfacade

import "context"

type Lookup interface {
	Execute(ctx context.Context, id string) (bool, error)
}

type Facade struct{ lookup Lookup }

func New(lookup Lookup) Facade { return Facade{lookup: lookup} }

func (facade Facade) Exists(ctx context.Context, id string) (bool, error) {
	return facade.lookup.Execute(ctx, id)
}
```
