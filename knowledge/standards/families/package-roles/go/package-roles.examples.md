{{clauses "role-suffix" "test-package-names"}} - a role suffix; a `fake` prefix.

Bad:

```go
package helpers

func Do() {}
```

Good:

```go
package authserv

type Service struct{}
```

```go
package fakemeta

type Meta struct{}
```
