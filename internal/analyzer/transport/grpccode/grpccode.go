package grpccode

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "grpc-unknown-code"

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(
		syntax.CapRefs,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if fc.IsTest {
				return nil
			}
			unknown, ok := vocabulary(file.Language)
			if !ok {
				return nil
			}
			var findings []finding.Finding
			for _, ref := range file.Refs {
				if ref.Produced && ref.Package == unknown.pkg && ref.Name == unknown.name {
					findings = append(findings, analyzer.reporter.At(
						fc.Path,
						ref.Line,
						"codes.Unknown tells the caller nothing about the failure",
						"map the domain error to a specific code such as InvalidArgument, NotFound or Internal",
					))
				}
			}
			return findings
		},
	)
}

type unknownCode struct{ pkg, name string }

func vocabulary(lang language.ID) (unknownCode, bool) {
	if lang == language.Go {
		return unknownCode{pkg: "google.golang.org/grpc/codes", name: "Unknown"}, true
	}
	return unknownCode{}, false
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "grpc", Needs: syntax.CapRefs, Languages: []language.ID{language.Go},
	}
}
