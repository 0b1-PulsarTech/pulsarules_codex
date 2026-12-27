package loopexit

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/concurrency/loopexit/cancelroots"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/concurrency/loopexit/unawaited"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/lexcomments"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

const ID = "context-discipline"

type Analyzer struct {
	reporter finding.Reporter
	roots    cancelroots.Checker
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
		roots:    cancelroots.New(ID),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	findings := analyzer.analyzeLifetimes(ctx)
	findings = append(findings, analyzer.analyzeDart(ctx)...)
	findings = append(findings, analyzer.analyzeScript(ctx)...)
	findings = append(findings, analyzer.analyzeContextRoots(ctx)...)
	findings = append(findings, unawaited.New(ID).Check(ctx)...)
	return append(findings, analyzer.analyzePython(ctx)...)
}

func (analyzer *Analyzer) analyzeContextRoots(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(cancelroots.Needs,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if fc.Generated {
				return nil
			}
			return analyzer.roots.Check(fc.Path, file)
		})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "concurrency", Needs: dartNeeds | unawaited.Caps,
		Schema: pass.TestSupportSchema(),
		Summary: "a loop or goroutine no one can stop, an unreleased handle, or an async call " +
			"nothing awaits",
		Severity:  "warning",
		ReadsRepo: true,
		Languages: []language.ID{
			language.TypeScript, language.JavaScript, language.Svelte, language.Dart,
			language.Python,
		},
	}
}

func (analyzer *Analyzer) analyzeLifetimes(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(syntax.CapLifetimes|syntax.CapComments,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			spec := language.ForExtension(fc.Extension).Comments
			var findings []finding.Finding
			for _, life := range file.Lifetimes {
				switch {
				case life.Kind == syntax.LifetimeDoneGoroutine:
					findings = append(findings, analyzer.fireAndForget(fc, life))
				case life.Kind == syntax.LifetimeTickerLoop && !life.Bounded:
					findings = append(findings, analyzer.tickerLoop(fc, file, spec, life)...)
				}
			}
			return findings
		})
}

func (analyzer *Analyzer) fireAndForget(fc pass.FileChange, life syntax.Lifetime) finding.Finding {
	return analyzer.reporter.At(
		fc.Path,
		life.Line,
		"goroutine whose body starts by waiting on <-ctx.Done() is the "+
			"fire-and-forget shape concurrency.md #1 forbids; use "+
			"context.AfterFunc(ctx, cleanup), which returns a stop function",
		"replace the goroutine with context.AfterFunc",
	)
}

func (analyzer *Analyzer) tickerLoop(
	fc pass.FileChange, file *syntax.File, spec lexer.CommentSyntax, life syntax.Lifetime,
) []finding.Finding {
	marker, isMarked := lexcomments.MarkerAt(
		file.Comments, spec, lexer.MarkerProcessLifetime, life.Line,
	)
	if isMarked && marker.Reason != "" {
		return nil
	}
	if isMarked {
		return []finding.Finding{analyzer.reporter.At(
			fc.Path,
			life.Line,
			"pulsarules:process-lifetime marker has no stated reason; explain "+
				"why this loop is deliberately process-scoped",
			"add a reason after the marker, e.g. //pulsarules:process-lifetime <reason>",
		)}
	}
	return []finding.Finding{analyzer.reporter.At(
		fc.Path,
		life.Line,
		"ticker-paced loop has no <-ctx.Done() arm and no "+
			"//pulsarules:process-lifetime marker; this leaks the goroutine on "+
			"shutdown per concurrency.md #5",
		"add a case <-ctx.Done(): return arm, or mark the loop "+
			"//pulsarules:process-lifetime <reason> if it truly lives for the process",
	)}
}
