package disk

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMakePrivateDir(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	existing := filepath.Join(root, "existing")
	if err := os.Mkdir(existing, ModeDirPrivate); err != nil {
		t.Fatalf("mkdir existing: %v", err)
	}
	blocked := filepath.Join(root, "blocked")
	if err := os.WriteFile(blocked, nil, ModeFilePrivate); err != nil {
		t.Fatalf("write file: %v", err)
	}
	testCases := []struct {
		name    string
		dir     string
		wantErr bool
	}{
		{"creates nested directories", filepath.Join(root, "a", "b"), false},
		{"keeps existing directory", existing, false},
		{"fails on a file path", blocked, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := MakePrivateDir(testCase.dir)
			if (err != nil) != testCase.wantErr {
				t.Fatalf(
					"MakePrivateDir(%q) err = %v, wantErr %v",
					testCase.dir, err, testCase.wantErr,
				)
			}
			if testCase.wantErr {
				wantPrefix := fmt.Sprintf("mkdir %q: ", testCase.dir)
				if !strings.HasPrefix(err.Error(), wantPrefix) {
					t.Fatalf(
						"MakePrivateDir(%q) err = %q, want prefix %q",
						testCase.dir, err, wantPrefix,
					)
				}
				return
			}
			if !IsDir(testCase.dir) {
				t.Fatalf("MakePrivateDir(%q) did not create a directory", testCase.dir)
			}
			stat, statErr := os.Stat(testCase.dir)
			if statErr != nil {
				t.Fatalf("stat %q: %v", testCase.dir, statErr)
			}
			if stat.Mode().Perm() != ModeDirPrivate {
				t.Fatalf(
					"MakePrivateDir(%q) mode = %v, want %v",
					testCase.dir, stat.Mode().Perm(), ModeDirPrivate,
				)
			}
		})
	}
}
