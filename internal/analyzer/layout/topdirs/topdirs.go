package topdirs

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	ID           = "top-level-dirs"
	ParamAllowed = "allowed"
)

type Analyzer struct {
	schema   pass.Schema[settings]
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		schema:   schema(),
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := analyzer.schema.Decode(ctx.Params(ID))
	allowed := cfg.allowed
	// Idle until a layout or the project file names the allowed set.
	if len(allowed) == 0 {
		return nil
	}
	return append(analyzer.invalid(allowed), analyzer.disallowed(ctx, allowed)...)
}

func (analyzer *Analyzer) invalid(allowed []string) []finding.Finding {
	var findings []finding.Finding
	for _, entry := range allowed {
		if strings.Contains(entry, "/") {
			findings = append(findings, analyzer.reporter.At(
				"", 0,
				fmt.Sprintf("allowed entry %q is not a top-level directory name", entry),
				"list directory basenames only",
			))
		}
	}
	return findings
}

func (analyzer *Analyzer) disallowed(ctx *pass.Context, allowed []string) []finding.Finding {
	paths := make([]string, 0, len(ctx.ChangedFiles))
	for _, changed := range ctx.ChangedFiles {
		paths = append(paths, changed.Path)
	}
	slices.Sort(paths)
	var findings []finding.Finding
	seen := map[string]bool{}
	for _, path := range paths {
		dir, _, nested := strings.Cut(path, "/")
		if !nested || strings.HasPrefix(dir, ".") || seen[dir] || slices.Contains(allowed, dir) {
			continue
		}
		if ctx.Skips.SkipsPath(path) || isGone(ctx, path) {
			continue
		}
		seen[dir] = true
		findings = append(findings, analyzer.reporter.At(
			path, 0,
			fmt.Sprintf("top-level directory %q is not in the allowed set", dir),
			"move the files under an allowed directory or select a layout that allows it",
		))
	}
	return findings
}

func isGone(ctx *pass.Context, path string) bool {
	if ctx.Sources == nil {
		return false
	}
	_, ok := ctx.Sources.Read(path)
	return !ok
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "code-placement-go",
		Summary:  "a changed file whose top-level directory is not in allowed",
		Severity: "warning",
		Schema:   schema(),
	}
}
