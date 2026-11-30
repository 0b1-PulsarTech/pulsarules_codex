package projectfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestSkipNames_SortedAndUnioned(t *testing.T) {
	t.Parallel()

	res := New(Inputs{Config: &projectfile.File{SkipDirs: []string{"scratch", "vendor"}}})
	for label, got := range map[string][]string{"walk": res.WalkSkipNames(), "git": res.GitSkipNames()} {
		if !slices.IsSorted(got) || !slices.Contains(got, "scratch") ||
			!slices.Contains(got, "node_modules") {
			t.Errorf("%s names = %v, want sorted defaults plus scratch", label, got)
		}
		if count := len(got) - len(slices.Compact(slices.Clone(got))); count != 0 {
			t.Errorf("%s names repeat %d names: %v", label, count, got)
		}
	}
}

func TestSkips_BothListsAreAlwaysAvailable(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		inputs   Inputs
		pick     func(*Resolver) source.SkipSet
		skipped  []string
		walkable []string
	}{
		{
			name:     "walk defaults",
			pick:     (*Resolver).WalkSkips,
			skipped:  []string{"node_modules", "build"},
			walkable: []string{"src"},
		},
		{
			name:     "git list keeps generic build dirs",
			pick:     (*Resolver).GitSkips,
			skipped:  []string{"node_modules"},
			walkable: []string{"build", "generated"},
		},
		{
			name:    "config unions into the walk list",
			inputs:  Inputs{Config: &projectfile.File{SkipDirs: []string{"scratch"}}},
			pick:    (*Resolver).WalkSkips,
			skipped: []string{"scratch", "build"},
		},
		{
			name:     "config unions into the git list",
			inputs:   Inputs{Config: &projectfile.File{SkipDirs: []string{"scratch"}}},
			pick:     (*Resolver).GitSkips,
			skipped:  []string{"scratch"},
			walkable: []string{"build"},
		},
		{
			name:     "a lister does not change the walk list",
			inputs:   Inputs{Lister: fakeLister{}},
			pick:     (*Resolver).WalkSkips,
			skipped:  []string{"build"},
			walkable: []string{"src"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			skips := testCase.pick(New(testCase.inputs))
			for _, name := range testCase.skipped {
				if !skips.SkipsDir(name) {
					t.Errorf("SkipsDir(%q) = false", name)
				}
			}
			for _, name := range testCase.walkable {
				if skips.SkipsDir(name) {
					t.Errorf("SkipsDir(%q) = true", name)
				}
			}
		})
	}
}

func TestSkipSets_MatchTheResolverForTheSameExtras(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		extra []string
	}{
		{name: "defaults only"},
		{name: "one extra", extra: []string{"scratch"}},
		{name: "repeated extras", extra: []string{"scratch", "scratch", "vendor"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := New(Inputs{Config: &projectfile.File{SkipDirs: testCase.extra}})
			walk, git := SkipSets(testCase.extra)
			for _, name := range append(res.WalkSkipNames(), "build", "src", "scratch") {
				if walk.SkipsDir(name) != res.WalkSkips().SkipsDir(name) {
					t.Errorf("walk SkipsDir(%q) differs from the resolver", name)
				}
				if git.SkipsDir(name) != res.GitSkips().SkipsDir(name) {
					t.Errorf("git SkipsDir(%q) differs from the resolver", name)
				}
			}
		})
	}
}
