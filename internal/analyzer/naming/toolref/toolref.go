package toolref

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	ID          = "tool-reference"
	paramTerms  = "terms"
	paramExempt = "exempt"
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	const configFile = ".pulsarules.yaml"

	params := ctx.Params(ID)
	terms := params.Strings(paramTerms, nil)
	if len(terms) == 0 || ctx.Sources == nil {
		return nil
	}
	exempt, problems := params.Globs(paramExempt)
	var findings []finding.Finding
	for _, problem := range problems {
		findings = append(
			findings,
			analyzer.reporter.At(configFile, 0, problem, "fix the exempt param"),
		)
	}
	quoted := make([]string, 0, len(terms))
	for _, term := range terms {
		quoted = append(quoted, regexp.QuoteMeta(term))
	}
	pattern := regexp.MustCompile(`(?i)\b(?:` + strings.Join(quoted, "|") + `)\b`)
	for _, fc := range ctx.ChangedFiles {
		if fc.Path == configFile || ctx.Skips.SkipsPath(fc.Path) || exempt.Match(fc.Path) {
			continue
		}
		content, ok := ctx.Sources.Read(fc.Path)
		if !ok || bytes.IndexByte(content, 0) >= 0 {
			continue
		}
		for number, line := range strings.Split(string(content), "\n") {
			if match := pattern.FindString(line); match != "" {
				findings = append(findings, analyzer.reporter.At(
					fc.Path, number+1,
					fmt.Sprintf("references %q", match),
					"remove the reference to the tool",
				))
			}
		}
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:     ID,
		Rule:   "source-files",
		Params: []string{paramTerms, paramExempt},
	}
}
