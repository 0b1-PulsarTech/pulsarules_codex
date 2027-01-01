package unclosed

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "unclosed-resource"
	needs = syntax.CapHolds | syntax.CapNames | syntax.CapImports | syntax.CapCalls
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
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.WithTestSupport(cfg.testSupport).IsTest {
			return nil
		}
		vocab, known := vocabulary(file.Language)
		if !known {
			return nil
		}
		var findings []finding.Finding
		for _, hold := range file.Holds {
			if !vocab.leaks(hold) || !vocab.isOpening(file, hold) {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				hold.Line,
				fmt.Sprintf("file is opened by %s and never closed", opener(hold)),
				vocab.suggestion,
			))
		}
		return findings
	})
}

func opener(hold syntax.Hold) string {
	return syntax.Call{
		Package: hold.Package, Name: hold.Name, Receiver: hold.Receiver, Via: hold.Via,
	}.CalleePath()
}

func (vocab words) leaks(hold syntax.Hold) bool {
	// A close is never a listed use: one unknown use or receiver is enough to stay quiet.
	isHarmless := func(use string) bool { return slices.Contains(vocab.uses, use) }
	isBorrower := func(path string) bool { return slices.Contains(vocab.borrowers, path) }
	return !vocab.keepsLock(hold) &&
		!slices.ContainsFunc(hold.Uses, func(use string) bool { return !isHarmless(use) }) &&
		!slices.ContainsFunc(hold.Given, func(path string) bool { return !isBorrower(path) })
}

func (vocab words) keepsLock(hold syntax.Hold) bool {
	isUsed := func(words []string) bool {
		return slices.ContainsFunc(hold.Uses, func(use string) bool {
			return slices.Contains(words, use)
		})
	}
	return isUsed(vocab.locks) && !isUsed(vocab.unlocks)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "safety", Needs: needs, Schema: schema(),
		Summary:  "a file opened in a function and never closed",
		Severity: "warning",
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript,
			language.JavaScript, language.Svelte, language.Dart,
		},
	}
}
