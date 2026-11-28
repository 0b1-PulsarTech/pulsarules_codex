---
id: imports
name: Imports
description: Three-group import layout, std lib unaliased, proto aliased <service>v<n>.
tags:
    - go
    - style
linters:
    - goimports
    - gci
    - importas
    - depguard
analyzers:
    - import-groups
---

# Imports

> Three-group import layout, std lib unaliased, proto aliased `<service>v<n>`.

Applies to: every Go file's import block.

{{define "when"}}
- Writing or editing an import block.
- Aliasing a proto/external package.
- Reviewing import hygiene.
{{end}}

{{define "must"}}
1. Three blocks separated by blank lines, in order: standard library, external (third-party),
   this module's own packages.
2. Alias proto packages `<service>v<n>` (e.g. `foov1`, `foov1grpc`) so generated stubs are
   visually distinct; enforce with `importas`.
3. Otherwise avoid aliases; never alias the standard library.
4. No unused imports; no dot imports in production code.
5. Keep the import list deterministic (goimports orders within blocks).
{{end}}

{{define "examples"}}
Clauses 1 to 4 - three blocks, a `<service>v<n>` alias only for proto packages, no standard-library
alias and no dot import.

Bad:

```go
package thing

import (
	"example.test/acme/internal/entities"
	str "strings"
	. "fmt"
	"github.com/google/uuid"
	"context"
	foo "example.test/protos/foo/v1"
)

func run(ctx context.Context) {
	Println(str.ToUpper("x"), uuid.New(), entities.Thing{}, foo.Request{})
}
```

Good:

```go
package thing

import (
	"context"
	"fmt"
	"strings"

	foov1 "example.test/protos/foo/v1"
	"github.com/google/uuid"

	"example.test/acme/internal/entities"
)

func run(ctx context.Context) {
	fmt.Println(strings.ToUpper("x"), uuid.New(), entities.Thing{}, foov1.Request{})
}
```
{{end}}

{{define "forbidden"}}
- Aliasing the standard library.
- Unaliased proto imports that collide or read as generic names.
- Dot imports in non-test code; unused imports.
- Mixing the three groups or ordering them inconsistently.
{{end}}

{{define "validation"}}
- [ ] Three grouped blocks (std, external, this module).
- [ ] Proto aliased `<service>v<n>`; std lib unaliased.
- [ ] No unused imports; no dot imports in production code.
{{end}}
