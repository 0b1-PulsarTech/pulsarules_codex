Register the principal as a factory:

```go
// bootstrap
remy.RegisterConstructorArgs2Err(inj, remy.Factory[entities.Principal], NewPrincipalFromContext)
```

The factory reads claims from context (the only place JWT appears outside middleware), in
`internal/domain/usecases/auth/user_from_context.go`:

```go
func NewPrincipalFromContext(
    ctx context.Context, registry *permits.Registry,
) (entities.Principal, error) {
    claims, ok := jwt.ClaimsFromContext(ctx)
    if !ok {
        return entities.Principal{}, apperr.Unauthenticated()
    }
    perms, err := registry.Unmarshal(claims.Permissions)
    if err != nil {
        return entities.Principal{}, fmt.Errorf("unmarshal permissions: %w", err)
    }
    return entities.Principal{
        ID:          claims.Subject,
        TenantID:    claims.TenantID,
        Username:    claims.Username,
        Permissions: perms,
    }, nil
}
```

The use case takes the principal as a constructor arg:

```go
type UseCase struct {
    repo            Repository
    associatedUser  entities.Principal // request-scoped
}

func New(associatedUser entities.Principal, repo Repository) UseCase {
    return UseCase{repo: repo, associatedUser: associatedUser}
}
```

Register as a factory (it carries the request-scoped principal):

```go
remy.RegisterConstructorArgs2(inj, remy.Factory[UseCase], New)
```
