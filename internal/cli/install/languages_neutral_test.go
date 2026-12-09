package install

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestIsNeutralOnly(t *testing.T) {
	testCases := []struct {
		name     string
		files    []string
		override []string
		isAll    bool
		want     bool
		wantWarn string
	}{
		{
			name:     "terraform only",
			files:    []string{"main.tf"},
			isAll:    true,
			want:     true,
			wantWarn: "language-neutral",
		},
		{
			name:     "markdown only",
			files:    []string{"README.md"},
			isAll:    true,
			want:     true,
			wantWarn: "language-neutral",
		},
		{
			name:     "nix and terraform",
			files:    []string{"flake.nix", "infra/main.tf", "run.sh", "ci.yaml"},
			isAll:    true,
			want:     true,
			wantWarn: "language-neutral",
		},
		{
			name:  "explicit skills print no neutral note",
			files: []string{"main.tf"},
			want:  true,
		},
		{name: "empty repo installs everything", wantWarn: "installing every skill"},
		{
			name:     "a language flag is not neutral only",
			files:    []string{"main.tf"},
			override: []string{"go"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, name := range testCase.files {
				path := filepath.Join(dir, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte("x\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cmd := &Command{languages: testCase.override}
			cfg := installConfig{absBase: dir, isAll: testCase.isAll}
			facts := loadFacts(cmd, cfg, io.Discard)
			var err error
			_, stderr := captureStreams(t, func() { _, _, err = resolveLanguages(cfg, facts) })
			if err != nil {
				t.Fatalf("resolveLanguages: %v", err)
			}
			if got := isNeutralOnly(cfg, facts); got != testCase.want {
				t.Errorf("isNeutralOnly = %v, want %v", got, testCase.want)
			}
			assertFragment(t, "stderr", stderr, testCase.wantWarn)
		})
	}
}
