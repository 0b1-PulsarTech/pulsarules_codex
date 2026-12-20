package governance

import (
	"reflect"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestModuleProviderScopesReadAndWalk(t *testing.T) {
	t.Parallel()

	files := map[string]string{"a/x.go": "a", "b/y.go": "b", "b/nested/z.go": "z"}
	provider := moduleProvider{modules: []string{"b"}, next: moduleTestProvider{files: files}}
	if _, ok := provider.Read("a/x.go"); ok {
		t.Fatal("Read outside selected module succeeded")
	}
	if got, ok := provider.Read("b/y.go"); !ok || string(got) != "b" {
		t.Fatalf("Read selected module = %q, %v", got, ok)
	}
	var walked []string
	provider.Walk(func(path, _ string) bool {
		walked = append(walked, path)
		return true
	})
	slices.Sort(walked)
	if want := []string{"b/nested/z.go", "b/y.go"}; !reflect.DeepEqual(walked, want) {
		t.Errorf("Walk = %v, want %v", walked, want)
	}
}

type moduleTestProvider struct{ files map[string]string }

func (provider moduleTestProvider) Read(path string) ([]byte, bool) {
	content, ok := provider.files[path]
	return []byte(content), ok
}

func (provider moduleTestProvider) Walk(fn func(path string, ext string) bool) {
	for path := range provider.files {
		if !fn(path, ".go") {
			return
		}
	}
}

var _ source.Provider = moduleTestProvider{}
