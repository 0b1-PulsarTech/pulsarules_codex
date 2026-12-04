package singleuse

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const needs = syntax.CapDeclarations

type dartProvider struct{}

var _ declarationSource = dartProvider{}

func (dartProvider) Declarations(ctx *pass.Context) []declaration {
	var out []declaration
	ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		for _, decl := range file.Declarations {
			// A named const or final is the Dart idiom magic-number asks for.
			if decl.Kind != "var" {
				continue
			}
			out = append(out, declaration{
				Name:     decl.Name,
				Kind:     declKind(decl.Kind),
				Exported: !decl.Private,
				TypeName: decl.Type,
				Init:     initKind(decl.Init),
				File:     fc.Path,
				Line:     decl.Line,
			})
		}
		return nil
	})
	return out
}

func (dartProvider) SoleUser(ctx *pass.Context, decl declaration) (string, bool) {
	file, ok := ctx.Syntax.Get(decl.File)
	if !ok {
		return "", false
	}
	for _, fact := range file.Declarations {
		if fact.Name != decl.Name || fact.Line != decl.Line {
			continue
		}
		// An empty owner is a use outside any function, such as another initializer.
		if len(fact.Owners) != 1 || fact.Owners[0] == "" {
			return "", false
		}
		return fact.Owners[0], true
	}
	return "", false
}
