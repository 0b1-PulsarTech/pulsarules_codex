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
	codes    map[language.ID]unknownCode
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatAST),
		codes:    vocabularies(),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(
		syntax.CapRefs,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if fc.IsTest {
				return nil
			}
			unknown, ok := analyzer.codes[file.Language]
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

func vocabularies() map[language.ID]unknownCode {
	nodeCode := unknownCode{pkg: "@grpc/grpc-js", name: "status.UNKNOWN"}

	return map[language.ID]unknownCode{
		language.Go:         {pkg: "google.golang.org/grpc/codes", name: "Unknown"},
		language.Python:     {pkg: "grpc", name: "StatusCode.UNKNOWN"},
		language.TypeScript: nodeCode,
		language.JavaScript: nodeCode,
		language.Svelte:     nodeCode,
		language.Dart:       {pkg: "package:grpc/grpc.dart", name: "StatusCode.unknown"},
	}
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "grpc", Needs: syntax.CapRefs,
		Summary:  "a codes.Unknown reference that produces a gRPC status code",
		Severity: "error",
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript, language.Svelte,
			language.Dart,
		},
	}
}
