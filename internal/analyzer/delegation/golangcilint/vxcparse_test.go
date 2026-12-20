package golangcilint

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func TestVXCDecoderMatchesGolangciFixture(t *testing.T) {
	t.Parallel()

	fixture := filepath.Join("testdata", "vxcfixture")
	vxcOutput, err := os.ReadFile(filepath.Join(fixture, "vxc.json"))
	if err != nil {
		t.Fatal(err)
	}
	golangciOutput, err := os.ReadFile(filepath.Join(fixture, "golangci.json"))
	if err != nil {
		t.Fatal(err)
	}
	roots := lintRoots{project: filepath.Clean("."), anchor: filepath.Clean(".")}
	vxcFindings := (&Analyzer{runner: "vxc", failure: finding.NewReporter(ID, finding.SeverityError, finding.CatSyntax)}).
		parseOutput(
			process.Result{Stdout: string(vxcOutput)},
			nil,
			roots,
		)
	golangciFindings := (&Analyzer{failure: finding.NewReporter(ID, finding.SeverityError, finding.CatSyntax)}).
		parseOutput(
			process.Result{Stdout: string(golangciOutput)},
			nil,
			roots,
		)
	if !slices.Equal(findingKeys(vxcFindings), findingKeys(golangciFindings)) {
		t.Fatalf(
			"vxc findings = %v, golangci findings = %v",
			findingKeys(vxcFindings),
			findingKeys(golangciFindings),
		)
	}
}

func findingKeys(findings []finding.Finding) []string {
	keys := make([]string, 0, len(findings))
	for _, hit := range findings {
		keys = append(keys, hit.AnalyzerID+"|"+hit.File+"|"+strconv.Itoa(hit.Line)+"|"+hit.Message)
	}
	slices.Sort(keys)
	return keys
}
