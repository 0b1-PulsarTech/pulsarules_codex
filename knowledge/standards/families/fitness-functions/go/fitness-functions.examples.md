Clause 2 - an import-graph check as a plain `go test`, so the boundary fails CI instead of review.

```go
package arch_test

import (
	"go/build"
	"strings"
	"testing"
)

func TestDomainImportsNoInfra(t *testing.T) {
	pkg, err := build.Import("example.test/acme/internal/domain/usecases", ".", 0)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	for _, path := range pkg.Imports {
		infra := "example.test/acme/internal/infra"
		if path == infra || strings.HasPrefix(path, infra+"/") {
			t.Errorf("domain imports %s", path)
		}
	}
}
```
