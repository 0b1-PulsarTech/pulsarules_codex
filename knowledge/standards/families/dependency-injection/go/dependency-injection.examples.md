{{clauses "register-constructors-only" "repository-di-bindings" "constructors-take-dependencies"}} - constructors take every dependency as a parameter; the repository `di.go`
registers the concrete and the interface the use case consumes.

Bad:

```go
type UseCase struct{ repo Repository }

func NewUseCase(inj remy.Injector) *UseCase {
	repo, _ := remy.Get[Repository](inj)
	return &UseCase{repo: repo}
}
```

Good:

```go
type UseCase struct{ repo Repository }

func NewUseCase(repo Repository) *UseCase { return &UseCase{repo: repo} }

func Register(inj remy.Injector) {
	remy.RegisterConstructorArgs1(inj, remy.Factory[*UseCase], NewUseCase)
}

// Repository di.go: the concrete binding and the interface binding the use case consumes.
func RegisterRepo(inj remy.Injector) {
	remy.RegisterConstructorArgs1(inj, remy.Singleton[*Repo], NewRepo)
	remy.RegisterConstructorArgs1(inj, remy.Singleton[Repository], func(repo *Repo) Repository { return repo })
}
```

{{clauses "inject-at-resolve-time"}} - typed pairs over a callback that hides what is injected.

```go
func resolveWithPrincipal(inj remy.Injector, principal Principal) (*UseCase, error) {
	return remy.GetWithPairs[*UseCase](inj, []remy.BindEntry{remy.NewBindEntry(principal)})
}
```
