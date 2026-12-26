package disk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMakePrivateDir(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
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
		{"keeps existing directory", root, false},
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
			if !testCase.wantErr && !IsDir(testCase.dir) {
				t.Fatalf("MakePrivateDir(%q) did not create a directory", testCase.dir)
			}
		})
	}
}
