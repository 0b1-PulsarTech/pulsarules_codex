package registry

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestRules_TargetsExist(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	for analyzerID, ruleID := range Rules() {
		if !idx.RuleExists(ruleID) {
			t.Errorf("rule %q of %q is not in the knowledge index", ruleID, analyzerID)
		}
	}
	pinned := []string{"commits", "named-returns", "source-files", "flag-arguments"}
	for _, ruleID := range pinned {
		if !idx.RuleExists(ruleID) {
			t.Errorf("pinned rule %q is not in the knowledge index", ruleID)
		}
	}
}

func TestConfigRules(t *testing.T) {
	t.Parallel()

	rules := ConfigRules()
	if !slices.Contains(rules.ReservedIDs, config.AnalyzerID) {
		t.Errorf("ReservedIDs = %v, want the %q finding id", rules.ReservedIDs, config.AnalyzerID)
	}
	for _, id := range specIDs() {
		if !slices.Contains(rules.ReservedIDs, id) {
			t.Errorf("registered analyzer %q is not reserved against a delegated id", id)
		}
	}
	want := append(configurableIDs(), command.DefaultIDs()...)
	if !slices.Equal(rules.AnalyzerIDs, want) {
		t.Errorf(
			"AnalyzerIDs = %v, want the configurable and default ids %v",
			rules.AnalyzerIDs,
			want,
		)
	}
	if slices.Contains(rules.AnalyzerIDs, config.AnalyzerID) {
		t.Errorf("AnalyzerIDs = %v, want %q not configurable", rules.AnalyzerIDs, config.AnalyzerID)
	}
	if len(rules.DelegatedFormats) == 0 || len(rules.Params) == 0 {
		t.Errorf("ConfigRules() = %+v, want formats and params", rules)
	}
	wantKeys := []string{"max_complexity", "max_func_lines", "max_params"}
	got := specByID(t, "complexity").PerPathNames()
	if !slices.Equal(got, wantKeys) {
		t.Errorf("PerPathNames(complexity) = %v, want %v", got, wantKeys)
	}
}

func TestConfigRulesCoverEveryDeclaredParam(t *testing.T) {
	t.Parallel()

	rules := ConfigRules()
	for _, spec := range specs() {
		if len(spec.ParamNames()) > 0 && rules.Params[spec.ID] == nil {
			t.Errorf("analyzer %q declares params but has no schema in the config rules", spec.ID)
		}
	}
}

func specNames(params []pass.ParamSpec) []string {
	names := make([]string, len(params))
	for idx, param := range params {
		names[idx] = param.Name
	}
	return names
}

func TestPresetsNameRegisteredAnalyzers(t *testing.T) {
	t.Parallel()

	rules := ConfigRules()
	for _, name := range config.Presets() {
		cfg := config.Defaults()
		cfg.Preset = name
		cfg.ApplyPreset()
		for id, analyzer := range cfg.Analyzers {
			if !slices.Contains(rules.AnalyzerIDs, id) {
				t.Errorf("preset %q names %q, which is not a configurable analyzer", name, id)
			}
			if len(analyzer.Params) == 0 {
				continue
			}
			schema := rules.Params[id]
			if schema == nil {
				t.Errorf("preset %q sets params on %q, which declares none", name, id)
				continue
			}
			names := specNames(schema.Specs())
			for key := range analyzer.Params {
				if !slices.Contains(names, key) {
					t.Errorf("preset %q sets %s param %q, which the analyzer lacks", name, id, key)
				}
			}
			for _, problem := range schema.Check(analyzer.Params) {
				t.Errorf("preset %q sets %s params the schema rejects: %s", name, id, problem)
			}
		}
	}
}

func TestConfigRulesAcceptSubIDsAsDelegatedIDs(t *testing.T) {
	t.Parallel()

	rules := ConfigRules()
	for _, id := range []string{"ai-frontmatter", "short-decl-reuse"} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()

			content := "version: 1\ndelegated:\n  - id: " + id +
				"\n    format: " + rules.DelegatedFormats[0] + "\n    run: [tool]\n"
			if _, err := projectfile.Parse("probe.yaml", []byte(content), rules); err != nil {
				t.Fatalf("Parse() error = %v, want a delegated id equal to a sub-id accepted", err)
			}
		})
	}
}
