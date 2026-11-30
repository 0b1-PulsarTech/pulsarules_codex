package governance

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
)

func TestNewSession_SkipListsComeFromProjectFacts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		extra []string
	}{
		{name: "defaults only"},
		{name: "config skip dirs", extra: []string{"thirdparty", "scratch"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cfg := config.Defaults()
			cfg.SkipDirs = testCase.extra
			sess := NewSession(&goldenRepo{root: t.TempDir()}, nil, testCatalog(t), cfg)
			walk, git := projectfacts.SkipSets(testCase.extra)
			for _, name := range []string{"build", "generated", "node_modules", "thirdparty", "scratch", "src"} {
				if sess.skips.SkipsDir(name) != walk.SkipsDir(name) {
					t.Errorf("walk SkipsDir(%q) differs from projectfacts", name)
				}
				if sess.gitSkips.SkipsDir(name) != git.SkipsDir(name) {
					t.Errorf("git SkipsDir(%q) differs from projectfacts", name)
				}
			}
		})
	}
}
