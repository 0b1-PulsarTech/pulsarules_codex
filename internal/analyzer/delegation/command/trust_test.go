//go:build unix

package command

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type trustRun struct {
	ids       string
	severity  finding.Severity
	isSpawned bool
}

func runWithTrust(t *testing.T, trust pass.CommandTrust) trustRun {
	t.Helper()
	root := t.TempDir()
	marker := filepath.Join(t.TempDir(), "spawned")
	writeTree(t, root, map[string]string{"main.dart": "void main() {}\n"})
	body := "touch '" + marker + "'\necho '{\"version\":1,\"diagnostics\":[]}'\n"
	entry := pass.DelegatedCommand{
		ID: entryID, Format: "dart-analyze-json", Run: writeScript(t, body), Trust: trust,
	}
	ctx := &pass.Context{
		ProjectDir: root,
		Config:     &pass.AnalysisConfig{Delegated: []pass.DelegatedCommand{entry, entry}},
		Sources:    listedProvider(t, []string{"main.dart"}),
	}
	var run trustRun
	for _, hit := range NewAnalyzer(nil).Analyze(ctx) {
		run.ids += hit.AnalyzerID
		run.severity = hit.Severity
		if !strings.Contains(hit.Message, "pulsarules_cli trust --apply") {
			t.Errorf("message = %q, want the trust command", hit.Message)
		}
	}
	_, err := os.Stat(marker)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("stat marker: %v", err)
	}
	run.isSpawned = err == nil
	return run
}

func TestAnalyze_TrustDecidesWhetherACommandSpawns(t *testing.T) {
	t.Parallel()

	held := ID + "/untrusted"
	testCases := []struct {
		name  string
		trust pass.CommandTrust
		want  trustRun
	}{
		{
			name:  "a pending command spawns nothing and is reported once",
			trust: pass.TrustPending,
			want:  trustRun{ids: held, severity: finding.SeverityWarning},
		},
		{
			name:  "a granted command runs",
			trust: pass.TrustGranted,
			want:  trustRun{isSpawned: true},
		},
		{
			name:  "an implicit command runs",
			trust: pass.TrustImplicit,
			want:  trustRun{isSpawned: true},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := runWithTrust(t, testCase.trust)
			if got != testCase.want {
				t.Fatalf("run = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
