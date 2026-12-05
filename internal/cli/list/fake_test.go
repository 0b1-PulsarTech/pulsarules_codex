package list

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func fakeSources() Sources {
	listings := []registry.Listing{
		{
			ID: "file-size", Group: "Layout analyzers", Scope: "commit", Severity: "error",
			Rule: "source-files", Summary: "Caps the lines of a file.",
			Languages: []language.ID{language.Go, language.Dart},
			Params: []pass.ParamSpec{
				{
					Name: "max_lines", Kind: pass.KindInt, Default: "300",
					Doc: "line cap", PerPath: true,
				},
				{Name: "ignore", Kind: pass.KindGlobs, Doc: "skipped paths"},
			},
		},
		{
			ID: "branch-name", Group: "History analyzers", Scope: "full",
			Severity: "warning", Summary: "Checks the branch name.",
		},
	}
	presets := map[string]string{"strict/file-size/max_lines": "180"}
	return Sources{
		Catalog: func() []registry.Listing { return listings },
		Presets: func() []string { return []string{"recommended", "strict"} },
		Formats: func() []string { return []string{"dart-analyze-json", "tsc-text"} },
		PresetParam: func(preset, id, param string) (any, bool) {
			value, found := presets[preset+"/"+id+"/"+param]
			return value, found
		},
	}
}
