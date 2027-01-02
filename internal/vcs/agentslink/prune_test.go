package agentslink

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk/disktest"
)

func TestPrune(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		target     string
		hasMain    bool
		wantRemove bool
	}{
		{name: "our link to a removed file goes", wantRemove: true},
		{name: "a link to a file that stays is kept", hasMain: true},
		{name: "a broken link of the owner's is kept", target: "/nowhere/AGENTS.md"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo := newFixture(t)
			source, path := filepath.Join(
				repo.main,
				"AGENTS.md",
			), filepath.Join(
				repo.tree,
				"AGENTS.md",
			)
			target := testCase.target
			if target == "" {
				target = source
			}
			symlink(t, target, path)
			if !testCase.hasMain {
				if err := os.Remove(source); err != nil {
					t.Fatalf("remove: %v", err)
				}
			}
			removed, err := Prune(t.Context(), repo.main)
			if err != nil {
				t.Fatalf("Prune: %v", err)
			}
			_, statErr := os.Lstat(path)
			if isRemoved := os.IsNotExist(statErr); isRemoved != testCase.wantRemove ||
				(removed == 1) != testCase.wantRemove {
				t.Fatalf("removed = %d, gone %v, want %v", removed, isRemoved, testCase.wantRemove)
			}
			if testCase.hasMain {
				disktest.AssertContent(t, path, "the owner's text\n")
			}
		})
	}
}
