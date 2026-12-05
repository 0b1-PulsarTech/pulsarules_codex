package registry

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Listing struct {
	ID        string
	Group     string
	Scope     string
	Rule      string
	Severity  string
	Summary   string
	Params    []pass.ParamSpec
	Needs     syntax.Caps
	Languages []language.ID
	Internal  bool
}

func Catalog() []Listing {
	table := specs()
	listings := make([]Listing, len(table))
	for idx, spec := range table {
		listings[idx] = Listing{
			ID:        spec.ID,
			Group:     spec.group,
			Scope:     spec.gate.Scope(),
			Rule:      spec.Rule,
			Severity:  spec.Severity,
			Summary:   spec.Summary,
			Params:    paramSpecs(spec.Descriptor),
			Needs:     spec.Needs,
			Languages: spec.Languages,
			Internal:  spec.internal,
		}
	}
	return listings
}

func paramSpecs(desc pass.Descriptor) []pass.ParamSpec {
	if desc.Schema == nil {
		return nil
	}
	return desc.Schema.Specs()
}
