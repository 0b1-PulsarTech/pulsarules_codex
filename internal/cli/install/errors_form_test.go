package install

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestNewTargetContext_ProjectFileResultForm(t *testing.T) {
	testCases := []struct {
		name      string
		content   string
		wantNamed bool
	}{
		{"named with a version", "version: 1\nerrors:\n  result_form: named\n", true},
		{"positional", "version: 1\nerrors:\n  result_form: positional\n", false},
		{"named without a version is ignored", "errors:\n  result_form: named\n", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			wired := testWiring(t)
			base := t.TempDir()
			path := filepath.Join(base, ".pulsarules.yaml")
			if err := os.WriteFile(path, []byte(testCase.content), 0o600); err != nil {
				t.Fatalf("write project file: %v", err)
			}
			cmd := &Command{all: true, languages: []string{"dart"}, noMCP: true}
			console := newPrompter(strings.NewReader(""), &strings.Builder{})

			var err error
			stdout, _ := captureStreams(t, func() {
				_, err = newTargetContext(cmd, installConfig{absBase: base}, wired.shared, console)
			})
			if err != nil {
				t.Fatalf("newTargetContext: %v", err)
			}
			skill, ok := wired.shared.Index.Skill("dart-errors")
			if !ok {
				t.Fatal("missing dart-errors skill")
			}
			gotNamed := slices.Contains(skill.ComposeRules, "dart-errors-named")
			if gotNamed != testCase.wantNamed ||
				strings.Contains(stdout, "errors-named") != testCase.wantNamed {
				t.Errorf("named = %v, stdout = %q, want named %v",
					gotNamed, stdout, testCase.wantNamed)
			}
		})
	}
}
