package pass

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"

type (
	Descriptor struct {
		ID     string
		Rule   string
		Params []string
		// PerPath lists the Params an override may set for one path; an analyzer that
		// reads them through Context.ParamsAt declares them here.
		PerPath []string
	}

	Analyzer interface {
		Analyze(ctx *Context) []finding.Finding
	}
)
