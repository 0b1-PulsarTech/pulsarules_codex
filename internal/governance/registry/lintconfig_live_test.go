package registry

import (
	"errors"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type stagedConfigRepo struct {
	Repository
	head, staged string
}

func (repo stagedConfigRepo) StagedNumstat() ([]vcs.NumstatEntry, error) {
	return []vcs.NumstatEntry{{Path: ".pulsarules.yaml", Added: 1}}, nil
}

func (repo stagedConfigRepo) IsMerging() (bool, error) { return false, nil }

func (repo stagedConfigRepo) Blob(side vcs.Side, _ string) (string, error) {
	if side == vcs.Staged {
		return repo.staged, nil
	}
	if repo.head == "" {
		return "", errors.New("missing blob")
	}
	return repo.head, nil
}

func paramConfig(id, params string) string {
	return "analyzers:\n  " + id + ":\n    params: {" + params + "}\n"
}

func TestLintConfigChange_JudgesAgainstTheSchema(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		head     string
		staged   string
		wantSev  finding.Severity
		wantText string
	}{
		{
			name:     "a cap raised past its default is a weakening",
			staged:   paramConfig("file-size", "max_lines: 181"),
			wantSev:  finding.SeverityWarning,
			wantText: "raises max_lines to 181 above the schema default 180",
		},
		{
			name:     "a similarity lowered below its default is a weakening",
			staged:   paramConfig("commit-move-purity", "min_similarity: 80"),
			wantSev:  finding.SeverityWarning,
			wantText: "lowers min_similarity to 80 below the schema default 90",
		},
		{
			name:     "turning the hard cap on is only info",
			staged:   paramConfig("file-size", "error_lines: 300"),
			wantSev:  finding.SeverityInfo,
			wantText: "sets error_lines to 300",
		},
		{
			name:     "turning the hard cap off is a weakening",
			head:     paramConfig("file-size", "error_lines: 300"),
			staged:   paramConfig("file-size", "error_lines: 0"),
			wantSev:  finding.SeverityWarning,
			wantText: "raises error_lines to 0",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			deps := Deps{Repo: stagedConfigRepo{head: testCase.head, staged: testCase.staged}}
			var findings []finding.Finding
			for _, built := range Analyzers(deps, GateStatic) {
				if built.ID == "lint-config-change" {
					findings = built.Analyzer.Analyze(nil)
				}
			}
			if len(findings) != 1 {
				t.Fatalf("got %d findings %v, want 1", len(findings), findings)
			}
			if findings[0].Severity != testCase.wantSev ||
				!strings.Contains(findings[0].Message, testCase.wantText) {
				t.Fatalf("finding = %v, want %v containing %q",
					findings[0], testCase.wantSev, testCase.wantText)
			}
		})
	}
}
