```
internal/domain/usecases/<feature>/
├── <feature>.go            # UseCase struct + Repository port + New()
├── create_<thing>.go       # one action per file
├── list_<thing>.go
├── <feature>_mock_test.go  # mockgen-generated
└── usecase_test.go
```

```go
// internal/domain/usecases/thing/thing.go
package thing

type Repository interface { // consumer-declared, smallest method set
    Insert(ctx context.Context, thing entities.Thing) (entities.Thing, error)
    Get(ctx context.Context, id entities.ID) (entities.Thing, error)
}

type UseCase struct {
    repo           Repository
    associatedUser entities.Principal
}

func New(associatedUser entities.Principal, repo Repository) UseCase {
    return UseCase{repo: repo, associatedUser: associatedUser}
}
```

One action per file, typed `Input`:

```go
// internal/domain/usecases/thing/create_thing.go
type CreateInput struct {
    Name    string
    Contact string
}

func (uc UseCase) Create(ctx context.Context, in CreateInput) (entities.Thing, error) {
    // The use case is pure: authorization is enforced at the call site (see authorization).
    created, err := uc.repo.Insert(ctx, entities.Thing{
        Name:      in.Name,
        Contact:   in.Contact,
        CreatedBy: uc.associatedUser.ID, // identity/audit, not authorization
    })
    if err != nil {
        return entities.Thing{}, fmt.Errorf("insert thing: %w", err)
    }
    return created, nil
}
```

Register as a factory; generate the mock:

```go
// di.go
remy.RegisterConstructorArgs2(inj, remy.Factory[UseCase], New)
```

```go
//go:generate mockgen -source=thing.go -destination=thing_mock_test.go -package=thing
type Repository interface {
    Insert(ctx context.Context, thing entities.Thing) (entities.Thing, error)
}
```
