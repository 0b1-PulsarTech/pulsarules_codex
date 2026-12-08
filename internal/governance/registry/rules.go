package registry

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/lintconfig"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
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

func schemaLookup(schemas map[string]pass.ParamSchema) lintconfig.SchemaLookup {
	return func(analyzerID string) (pass.ParamSchema, bool) {
		schema, found := schemas[analyzerID]
		return schema, found
	}
}

func defaultSeverity(analyzerID string) (finding.Severity, bool) {
	for _, spec := range specs() {
		if spec.ID == analyzerID {
			return finding.ParseSeverity(spec.Severity)
		}
	}
	return finding.SeverityInfo, false
}

func paramSchemas() map[string]pass.ParamSchema {
	schemas := make(map[string]pass.ParamSchema)
	for _, spec := range specs() {
		if spec.Schema != nil {
			schemas[spec.ID] = spec.Schema
		}
	}
	return schemas
}

func Rules() map[string]string {
	rules := make(map[string]string)
	for _, spec := range specs() {
		if spec.Rule != "" {
			rules[spec.ID] = spec.Rule
		}
	}
	return rules
}
