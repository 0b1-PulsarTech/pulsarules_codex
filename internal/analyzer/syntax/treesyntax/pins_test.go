package treesyntax

import (
	"runtime/debug"
	"testing"

	"github.com/odvcencio/gotreesitter/grammars/python"
	"github.com/odvcencio/gotreesitter/grammars/rust"
)

func TestGrammarPins(t *testing.T) {
	t.Parallel()

	const (
		wantModule = "github.com/odvcencio/gotreesitter"
		pythonSHA  = "cde4a67dc6af6e1232dbbd1eab8618478d1d73727020e8a8002542390a452d37"
		rustSHA    = "1f00617f5a6cb9106bb3739d6ab8c592772b87b20d232adff9faf1552fa396fd"
		wantTag    = "v0.59.0"
	)
	got := [2]string{python.BlobSHA256, rust.BlobSHA256}
	if want := [2]string{pythonSHA, rustSHA}; got != want {
		t.Fatalf("grammar blob sha256 (python, rust) = %v, want %v", got, want)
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
