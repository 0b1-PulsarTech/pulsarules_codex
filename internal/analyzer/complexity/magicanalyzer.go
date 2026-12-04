package complexity

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const MagicID = "magic-number"

const paramAllowedNumbers = "allowed_numbers"

type MagicNumberAnalyzer struct {
	reporter finding.Reporter
}

func NewMagicNumberAnalyzer() *MagicNumberAnalyzer {
	return &MagicNumberAnalyzer{
		reporter: finding.NewReporter(MagicID, finding.SeverityInfo, finding.CatAST),
	}
}

func (analyzer *MagicNumberAnalyzer) Analyze(ctx *pass.Context) []finding.Finding {
	allowed := ctx.Params(MagicID).Strings(paramAllowedNumbers, defaultAllowedNumbers())
	scope := newSyntaxScope(ctx, allowed)
	return ctx.EachUnit(
		syntax.CapNumbers,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if !scope.checks(fc, file) {
				return nil
			}
			var findings []finding.Finding
			for _, number := range file.Numbers {
				if scope.flags(number) {
					findings = append(findings, analyzer.report(fc, number))
				}
			}
			return findings
		},
	)
}

func (analyzer *MagicNumberAnalyzer) report(
	fc pass.FileChange, number syntax.Number,
) finding.Finding {
	if number.Func == "" {
		return analyzer.reporter.At(
			fc.Path,
			number.Line,
			fmt.Sprintf("magic number %s", number.Value),
			"name it with a const declaration",
		)
	}
	return analyzer.reporter.At(
		fc.Path,
		number.Line,
		fmt.Sprintf("magic number %s in %s", number.Value, number.Func),
		"assign to a named constant",
	)
}

func DescribeMagicNumber() pass.Descriptor {
	// Read by nothing; declared so a config written before the default flipped still loads.
	const paramExtraLanguages = "extra_languages"
	return pass.Descriptor{
		ID:     MagicID,
		Rule:   "code-smells",
		Params: []string{paramAllowedNumbers, paramExtraLanguages, paramExemptAttributes},
		Needs:  syntax.CapNumbers,
	}
}
