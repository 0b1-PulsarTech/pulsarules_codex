package treesyntax

import (
	"runtime/debug"
	"testing"

	"github.com/odvcencio/gotreesitter/grammars/python"
)

func TestGrammarPins(t *testing.T) {
	t.Parallel()

	const (
		wantModule = "github.com/odvcencio/gotreesitter"
		wantSHA    = "cde4a67dc6af6e1232dbbd1eab8618478d1d73727020e8a8002542390a452d37"
		wantTag    = "v0.59.0"
	)
	if python.BlobSHA256 != wantSHA {
		t.Fatalf("python grammar blob sha256 = %s, want %s", python.BlobSHA256, wantSHA)
	}
	build, ok := debug.ReadBuildInfo()
	if !ok {
		t.Fatal("no build info")
	}
	for _, dep := range build.Deps {
		if dep.Path == wantModule && dep.Version != wantTag {
			t.Fatalf("%s is %s, want %s", wantModule, dep.Version, wantTag)
		}
		if dep.Path == wantModule {
			return
		}
	}
	t.Fatalf("%s is not linked", wantModule)
}
