{{clauses "module-marker-type" "append-only-schema" "mint-typed-handles" "enforce-at-call-site"}} - a phantom marker, an append-only schema, a handle minted once, and the gate at the
call site.

Bad:

```go
func (usecase Send) Execute(ctx context.Context, input Input) error {
	if !isAdmin(ctx) {
		return errors.New("no")
	}
	return usecase.repo.Send(ctx, input)
}
```

Good:

```go
type Thing struct{}

func (Thing) ID() permission.ModuleID { return permission.ModuleIDFromName("thing") }

func Schema() permission.Schema[Thing] {
	return permission.DefineModule[Thing]("view", "send", "manage")
}

type Perms struct{ Send permission.Permission[Thing] }

func NewPerms(schema permission.Schema[Thing]) Perms {
	return Perms{Send: schema.Perm("send")}
}

func (usecase Send) Execute(ctx context.Context, input Input) error {
	return usecase.repo.Send(ctx, input) // pure: no permission check here
}
```

At the call site, `perms` is injected:

```go
send := access.Guard(perms.Send, usecase.Execute)
```

{{clauses "session-access-only-narrows"}} - a session grant only narrows.

```go
// bad: the session adds bits the principal never held
func effective(principal, session Bits) Bits { return principal | session }
```

```go
// good: the intersection, so the strictest set wins
func effective(principal, session Bits) Bits { return principal & session }
```
