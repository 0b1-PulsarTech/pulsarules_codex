{{clauses "consumer-port" "adapter-shape" "map-errors-to-codes"}} - a domain-typed port, an adapter that maps in and out, and a specific code per
error.

Bad:

```go
type Lookup interface {
	Find(ctx context.Context, req *foov1.FindRequest) (*foov1.FindResponse, error)
}
```

Good:

```go
type Lookup interface {
	Find(ctx context.Context, id string) (entities.Foo, error)
}

func (adapter Adapter) Find(ctx context.Context, id string) (entities.Foo, error) {
	callCtx, cancel := context.WithTimeout(ctx, adapter.timeout)
	defer cancel()
	reply, err := adapter.client.Find(callCtx, &foov1.FindRequest{Id: id})
	if err != nil {
		return entities.Foo{}, fmt.Errorf("find foo: %w", err)
	}
	return toEntity(reply), nil
}

func toStatus(err error) error {
	if errors.Is(err, ErrNotFound) {
		return status.Error(codes.NotFound, "foo not found")
	}
	return status.Error(codes.Internal, "internal error")
}
```
