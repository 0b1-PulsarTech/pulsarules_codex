package gitexclude

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInWorkTree(t *testing.T) {
	t.Parallel()

	repo, _ := initRepo(t)
	sub := filepath.Join(repo, "svc")
	if err := os.Mkdir(sub, 0o750); err != nil {
		t.Fatal(err)
	}
	testCases := []struct {
		name string
		base string
		want bool
	}{
		{"repo root", repo, true},
		{"subdirectory", sub, true},
		{"outside git", t.TempDir(), false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := InWorkTree(testCase.base); got != testCase.want {
				t.Errorf("InWorkTree(%q) = %v, want %v", testCase.base, got, testCase.want)
			}
		})
	}
}
