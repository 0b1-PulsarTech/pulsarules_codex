{{clauses "apply-listed-remedy" "no-package-level-var"}} - a package-level var becomes a constructor-built field, and
primitive obsession becomes a domain type.

Bad:

```go
var cache = map[string]string{}

func lookup(userID string) string { return cache[userID] }
```

Good:

```go
type UserID string

type Directory struct{ names map[UserID]string }

func NewDirectory() *Directory { return &Directory{names: map[UserID]string{}} }

func (directory *Directory) Lookup(id UserID) string { return directory.names[id] }
```
