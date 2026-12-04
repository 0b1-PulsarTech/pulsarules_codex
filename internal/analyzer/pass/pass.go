package pass

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type (
	Descriptor struct {
		ID     string
		Rule   string
		Params []string
		// PerPath lists the Params an override may set for one path; an analyzer that
		// reads them through Context.ParamsAt declares them here.
		PerPath []string
		// Needs is the set of IR facts the analyzer reads; a front end that lacks one is
		// reported as not covering the analyzer instead of showing 0 findings.
		Needs syntax.Caps
		// Languages scopes Needs to the languages the analyzer applies to; empty means all.
		Languages []language.ID
	}

	Analyzer interface {
		Analyze(ctx *Context) []finding.Finding
	}
)
