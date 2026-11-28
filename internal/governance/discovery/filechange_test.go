package discovery

import (
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

func TestWalkSetsIsTest(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		want bool
	}{
		{"go test suffix", "a_test.go", true},
		{"go source", "a.go", false},
		{"go helper under tests dir", "tests/internal/boot.go", false},
		{"mjs under test dir", "web/test/ajustes.mjs", true},
		{"dart helper under test dir", "packages/x/test/helper.dart", true},
		{"ts name with test prefix only", "src/test_utils.ts", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := fstest.MapFS{testCase.path: &fstest.MapFile{}}
			provider := source.NewFSProvider(files, "", source.SkipSet{})
			got := Walk(provider, testfile.Defaults())
			if len(got) != 1 || got[0].Path != testCase.path || got[0].IsTest != testCase.want {
				t.Fatalf("walked %+v, want %q with IsTest %v", got, testCase.path, testCase.want)
			}
		})
	}
}

func TestFromChangesSetsIsTest(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		change vcs.Change
		want   pass.FileChange
	}{
		{
			name:   "go test suffix",
			change: vcs.Change{Path: "a_test.go", Extension: ".go", Staged: true},
			want: pass.FileChange{
				Path: "a_test.go", Extension: ".go", IsTest: true, Staged: true,
			},
		},
		{
			name:   "mjs under test dir",
			change: vcs.Change{Path: "web/test/a.mjs", Extension: ".mjs"},
			want:   pass.FileChange{Path: "web/test/a.mjs", Extension: ".mjs", IsTest: true},
		},
		{
			name:   "go helper under tests dir",
			change: vcs.Change{Path: "tests/boot.go", Extension: ".go"},
			want:   pass.FileChange{Path: "tests/boot.go", Extension: ".go"},
		},
		{
			name:   "staged deletion",
			change: vcs.Change{Path: "a.go", Extension: ".go", Staged: true, Staging: 'D'},
			want:   pass.FileChange{Path: "a.go", Extension: ".go", Staged: true, Deleted: true},
		},
		{
			name:   "staged modification",
			change: vcs.Change{Path: "a.go", Extension: ".go", Staged: true, Staging: 'M'},
			want:   pass.FileChange{Path: "a.go", Extension: ".go", Staged: true},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := FromChanges([]vcs.Change{testCase.change}, testfile.Defaults())
			if len(got) != 1 || got[0] != testCase.want {
				t.Fatalf("got %+v, want %+v", got, testCase.want)
			}
		})
	}
}
