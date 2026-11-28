package buildtag

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	ID          = "build-tag-coverage"
	paramTags   = "tags"
	paramExempt = "exempt"
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatProject)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	// No gate tags configured means nothing to compare the tree against.
	set := gate{
		tags:   ctx.Params(ID).Strings(paramTags, nil),
		exempt: ctx.Params(ID).Strings(paramExempt, []string{"tools"}),
	}
	if len(set.tags) == 0 || ctx.Sources == nil {
		return nil
	}
	var findings []finding.Finding
	for _, tag := range treeTags(ctx, set) {
		findings = append(findings, analyzer.reporter.At(
			tag.file,
			tag.line,
			fmt.Sprintf("build tag %q is not compiled by the gate", tag.name),
			fmt.Sprintf(
				"compile it in the gate and list it in tags (now %s)",
				strings.Join(set.tags, ","),
			),
		))
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{ID: ID, Rule: "build", Params: []string{paramTags, paramExempt}}
}
