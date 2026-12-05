package registry

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
)

func ConfigRules() projectfile.Rules {
	return projectfile.Rules{
		AnalyzerIDs:      append(configurableIDs(), command.DefaultIDs()...),
		ReservedIDs:      append(specIDs(), config.AnalyzerID),
		Params:           paramSchemas(),
		DelegatedFormats: command.Formats(),
	}
}

func paramSchemas() map[string]pass.ParamSchema {
	schemas := make(map[string]pass.ParamSchema)
	perPath := specPerPath()
	for _, spec := range specs() {
		switch {
		case spec.Schema != nil:
			schemas[spec.ID] = spec.Schema
		case len(spec.Params) > 0:
			schemas[spec.ID] = namedParams{names: spec.Params, perPath: perPath[spec.ID]}
		}
	}
	return schemas
}

type namedParams struct {
	names, perPath []string
}

var _ pass.ParamSchema = namedParams{}

func (named namedParams) Specs() []pass.ParamSpec {
	specs := make([]pass.ParamSpec, len(named.names))
	for idx, name := range named.names {
		specs[idx] = pass.ParamSpec{
			Name: name, Kind: pass.KindOpaque, PerPath: slices.Contains(named.perPath, name),
		}
	}
	return specs
}

func (named namedParams) Check(pass.ParamSet) []string { return nil }

func Rules() map[string]string {
	rules := make(map[string]string)
	for _, spec := range specs() {
		if spec.Rule != "" {
			rules[spec.ID] = spec.Rule
		}
	}
	return rules
}
