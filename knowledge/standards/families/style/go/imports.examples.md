{{clauses "three-blocks" "proto-alias" "import-hygiene"}} - three blocks, a `<service>v<n>` alias only for proto packages, no standard-library alias and no dot import.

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
