package install

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
)

func TestSubagentModels(t *testing.T) {
	t.Parallel()

	const userFile = "version: 1\nsubagents:\n  models:\n    claude: {fast: acme-small}\n"
	testCases := []struct {
		name     string
		global   bool
		user     string
		project  *projectfile.File
		want     subagent.Models
		wantWarn bool
	}{
		{"project install without a file", false, "", nil, nil, false},
		{
			"global install reads the user file", true, userFile, nil,
			subagent.Models{"claude": {"fast": "acme-small"}},
			false,
		},
		{"global install without a user file", true, "", nil, nil, false},
		{
			"global install with a broken user file",
			true,
			"version: 1\nsubagents: 3\n",
			nil,
			nil,
			true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if testCase.user != "" {
				path := loader.UserFile(dir)
				if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
				if err := os.WriteFile(path, []byte(testCase.user), 0o600); err != nil {
					t.Fatalf("write: %v", err)
				}
			}
			var warn bytes.Buffer
			got := subagentModels(
				installConfig{global: testCase.global}, installFacts{file: testCase.project},
				dir, &warn,
			)
			if !reflect.DeepEqual(got, testCase.want) {
				t.Errorf("subagentModels() = %v, want %v", got, testCase.want)
			}
			if (warn.Len() > 0) != testCase.wantWarn {
				t.Errorf("warning = %q, want warning %v", warn.String(), testCase.wantWarn)
			}
		})
	}
}
