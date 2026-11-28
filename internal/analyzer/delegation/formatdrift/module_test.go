package formatdrift

import (
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestFindModule(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		files   []string
		path    string
		wantRel string
		wantMod bool
	}{
		{
			name:    "root module",
			files:   []string{"go.mod"},
			path:    "cmd/a.go",
			wantRel: "cmd/a.go",
			wantMod: true,
		},
		{
			name:    "root file",
			files:   []string{"go.mod"},
			path:    "a.go",
			wantRel: "a.go",
			wantMod: true,
		},
		{
			name:    "nearest wins",
			files:   []string{"go.mod", "svc/go.mod"},
			path:    "svc/x/a.go",
			wantRel: "x/a.go",
			wantMod: true,
		},
		{name: "none", path: "svc/a.go", wantRel: "svc/a.go"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			system := fstest.MapFS{}
			for _, name := range testCase.files {
				system[name] = &fstest.MapFile{Data: []byte("module acme\n")}
			}
			provider := source.NewFSProvider(system, "", source.SkipSet{})
			rel, mod := findModule(provider, testCase.path)
			if rel != testCase.wantRel || (mod != nil) != testCase.wantMod {
				t.Fatalf(
					"got %q mod=%v, want %q mod=%v",
					rel,
					mod != nil,
					testCase.wantRel,
					testCase.wantMod,
				)
			}
		})
	}
}
