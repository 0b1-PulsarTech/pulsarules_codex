package golangcilint

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestForcedVXCConfig(t *testing.T) {
	t.Parallel()

	forced := ForcedLinters()
	testCases := []struct {
		name          string
		content       string
		fileName      string
		isMissing     bool
		wantEnabled   []string
		wantUnhonored []string
		wantErr       error
	}{
		{
			name:        "adds the forced linters after the configured ones",
			content:     "linters:\n  enable: [errcheck]\n",
			wantEnabled: append([]string{"errcheck"}, forced...),
		},
		{
			name:        "keeps a forced linter the config already enables once",
			content:     "linters:\n  enable: [paralleltest]\n",
			wantEnabled: forced,
		},
		{
			name:        "creates linters and enable when absent",
			content:     "version: \"2\"\n",
			wantEnabled: forced,
		},
		{
			name:        "empty document",
			content:     "",
			wantEnabled: forced,
		},
		{
			name:        "null enable becomes a list",
			content:     "linters:\n  enable:\n",
			wantEnabled: forced,
		},
		{
			name:          "a severity section is reported as unhonored",
			content:       "linters:\n  enable: [errcheck]\nseverity:\n  default: error\n",
			wantEnabled:   append([]string{"errcheck"}, forced...),
			wantUnhonored: []string{"severity"},
		},
		{
			name:          "a rule that raises to error is reported as unhonored",
			content:       "severity:\n  rules:\n    - linters: [errcheck]\n      severity: error\n",
			wantEnabled:   forced,
			wantUnhonored: []string{"severity"},
		},
		{
			name:        "a severity section that raises nothing is not reported",
			content:     "severity:\n  default: warning\n",
			wantEnabled: forced,
		},
		{
			name:     "toml config",
			content:  "version = \"2\"\n",
			fileName: ".golangci.toml",
			wantErr:  errConfigTOML,
		},
		{name: "missing config", isMissing: true, wantErr: fs.ErrNotExist},
		{name: "invalid yaml", content: "linters: [\n", wantErr: errConfigDecode},
		{name: "scalar enable", content: "linters:\n  enable: errcheck\n", wantErr: errConfigShape},
		{name: "scalar linters", content: "linters: all\n", wantErr: errConfigShape},
		{name: "top level list", content: "- errcheck\n", wantErr: errConfigShape},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			source := filepath.Join(dir, cmp.Or(testCase.fileName, ".golangci.yml"))
			if !testCase.isMissing {
				if err := os.WriteFile(source, []byte(testCase.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			prepared, err := forcedVXCConfig(source)
			if testCase.wantErr != nil {
				assertConfigError(t, err, testCase.wantErr)
				assertOnlyFile(t, dir, testCase.isMissing)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if filepath.Dir(prepared.path) != dir ||
				!strings.HasPrefix(filepath.Base(prepared.path), ".pulsarules-vxc-") {
				t.Fatalf("copy at %s, want a .pulsarules-vxc-* file in %s", prepared.path, dir)
			}
			if got := enabledLinters(t, prepared.path); !slices.Equal(got, testCase.wantEnabled) {
				t.Errorf("enabled = %v, want %v", got, testCase.wantEnabled)
			}
			if !slices.Equal(prepared.unhonored, testCase.wantUnhonored) {
				t.Errorf("unhonored = %v, want %v", prepared.unhonored, testCase.wantUnhonored)
			}
			prepared.remove()
			assertOnlyFile(t, dir, testCase.isMissing)
		})
	}
}

func TestForcedVXCConfig_NoConfig(t *testing.T) {
	t.Parallel()

	prepared, err := forcedVXCConfig("")
	if err != nil {
		t.Fatal(err)
	}
	if got := enabledLinters(t, prepared.path); !slices.Equal(got, ForcedLinters()) {
		t.Errorf("enabled = %v, want %v", got, ForcedLinters())
	}
	prepared.remove()
	if _, err = os.Stat(prepared.path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("copy %s still exists: %v", prepared.path, err)
	}
}

func assertConfigError(t *testing.T, err, want error) {
	t.Helper()

	if !errors.Is(err, want) {
		t.Fatalf("err = %v, want %v", err, want)
	}
}

func assertOnlyFile(t *testing.T, dir string, isMissing bool) {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := 1
	if isMissing {
		want = 0
	}
	if len(entries) != want {
		t.Fatalf("dir holds %d entries, want %d: the copy must be gone", len(entries), want)
	}
}

func enabledLinters(t *testing.T, path string) []string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var root yaml.Node
	if err = yaml.Unmarshal(content, &root); err != nil {
		t.Fatal(err)
	}
	enabled := mappingValue(mappingValue(root.Content[0], "linters"), "enable")
	names := make([]string, 0, len(enabled.Content))
	for _, node := range enabled.Content {
		names = append(names, node.Value)
	}
	return names
}

func TestWatchCopy(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		isSignaled bool
		want       []string
	}{
		{
			name:       "a signal removes the copy before raising it again",
			isSignaled: true,
			want:       []string{"remove", "raise interrupt", "remove"},
		},
		{name: "release removes the copy", want: []string{"remove"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			signals := make(chan os.Signal, 1)
			raised := make(chan struct{})
			var got []string
			release := watchCopy(
				signals,
				func() { got = append(got, "remove") },
				func(received os.Signal) {
					got = append(got, "raise "+received.String())
					close(raised)
				},
			)
			if testCase.isSignaled {
				signals <- os.Interrupt
				<-raised
			}
			release()
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("calls = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestSweepDeadCopies(t *testing.T) {
	t.Parallel()

	finished := exec.CommandContext(t.Context(), "true")
	if err := finished.Run(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	names := map[string]string{
		"dead":   fmt.Sprintf("%s%d-1.yml", copyPrefix, finished.Process.Pid),
		"live":   fmt.Sprintf("%s%d-2.yml", copyPrefix, os.Getpid()),
		"no pid": copyPrefix + "3.yml",
		"config": ".golangci.yml",
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	sweepDeadCopies(dir)

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(entries))
	for _, entry := range entries {
		got = append(got, entry.Name())
	}
	want := []string{names["live"], names["no pid"], names["config"]}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("left %v, want %v", got, want)
	}
}
