package pass

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type (
	Descriptor struct {
		ID   string
		Rule string
		// Needs is the set of IR facts the analyzer reads; a front end that lacks one is
		// reported as not covering the analyzer instead of showing 0 findings.
		Needs syntax.Caps
		// Languages scopes Needs to the languages the analyzer applies to; empty means all.
		Languages []language.ID
		// Summary and Severity feed the generated listings.
		Summary  string
		Severity string
		Schema   ParamSchema
		// ReadsRepo reads units outside what changed, so the edit check skips it.
		ReadsRepo bool
	}

	Analyzer interface {
		Analyze(ctx *Context) []finding.Finding
	}
)

func (desc Descriptor) ParamNames() []string {
	if desc.Schema == nil {
		return nil
	}
	return specNames(desc.Schema.Specs(), func(ParamSpec) bool { return true })
}

func (desc Descriptor) PerPathNames() []string {
	if desc.Schema == nil {
		return nil
	}
	return specNames(desc.Schema.Specs(), func(spec ParamSpec) bool { return spec.PerPath })
}

func specNames(specs []ParamSpec, keep func(ParamSpec) bool) []string {
	var names []string
	for _, spec := range specs {
		if keep(spec) {
			names = append(names, spec.Name)
		}
	}
	return names
}

type CommandTrust string

const (
	TrustImplicit CommandTrust = ""
	TrustPending  CommandTrust = "pending"
	TrustGranted  CommandTrust = "granted"
)

func (trust CommandTrust) IsRunnable() bool {
	return trust != TrustPending
}
