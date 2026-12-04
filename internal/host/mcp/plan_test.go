package mcp

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

//nolint:paralleltest // fakeOnPath needs t.Setenv, which bars t.Parallel.
func TestResolve_GivesGoplsEveryModule(t *testing.T) {
	isolatedCache(t)
	fakeOnPath(t, "gopls", "dart")
	repoDir := t.TempDir()
	writeModule(t, repoDir, "a", "1.22")
	writeModule(t, repoDir, "b", "1.22")
	testCases := []struct {
		name     string
		modules  []string
		wantWork bool
	}{
		{name: "two modules", modules: []string{"a", "b"}, wantWork: true},
		{name: "one module", modules: []string{"a"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			plan := Resolve(Request{
				Repo:      repoDir,
				Languages: []language.ID{language.Go, language.Dart},
				GoModules: testCase.modules,
			})
			for _, srv := range plan.Servers {
				hasWork := srv.Env["GOWORK"] != ""
				if want := testCase.wantWork && srv.Name == "gopls"; hasWork != want {
					t.Errorf("%s GOWORK set = %v, want %v", srv.Name, hasWork, want)
				}
			}
		})
	}
}
