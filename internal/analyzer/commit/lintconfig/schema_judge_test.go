package lintconfig

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type fakeSchema []pass.ParamSpec

func (schema fakeSchema) Specs() []pass.ParamSpec { return schema }

func (schema fakeSchema) Check(pass.ParamSet) []string { return nil }

func acmeJudge() paramJudge {
	acme := fakeSchema{
		{Name: "max_depth", Kind: pass.KindInt, Default: "5", Loosens: pass.LoosensUp},
		{Name: "min_words", Kind: pass.KindCount, Default: "3", Loosens: pass.LoosensDown},
		{Name: "page_size", Kind: pass.KindCount, Default: "50"},
		{Name: "opaque_cap", Kind: pass.KindOpaque},
		{
			Name: "hard_cap", Kind: pass.KindCount, Default: "0",
			Loosens: pass.LoosensUp, ZeroDisables: true,
		},
		{
			Name: "soft_cap", Kind: pass.KindInt, Default: "180",
			Loosens: pass.LoosensUp, ZeroDisables: true,
		},
	}
	return paramJudge{schemas: func(id string) (pass.ParamSchema, bool) {
		return acme, id == "acme-limits"
	}}
}

func limitsOf(params string) string {
	return "analyzers:\n  acme-limits:\n    params: {" + params + "}\n"
}

func TestSchemaJudge(t *testing.T) {
	t.Parallel()

	const key = "analyzers.acme-limits: "
	testCases := []paramCase{
		{
			name:     "a global value above the schema default is a weakening",
			staged:   limitsOf("max_depth: 9"),
			wantWeak: []string{key + "raises max_depth to 9 above the schema default 5"},
		},
		{
			name:       "a global value below the schema default stays info",
			staged:     limitsOf("max_depth: 4"),
			wantNarrow: []string{key + "sets max_depth to 4"},
		},
		{
			name:     "a minimum below the schema default is a weakening",
			staged:   limitsOf("min_words: 1"),
			wantWeak: []string{key + "lowers min_words to 1 below the schema default 3"},
		},
		{
			name:       "a minimum above the schema default stays info",
			staged:     limitsOf("min_words: 6"),
			wantNarrow: []string{key + "sets min_words to 6"},
		},
		{
			name:   "raising an existing minimum is not a weakening",
			base:   limitsOf("min_words: 3"),
			staged: limitsOf("min_words: 6"),
		},
		{
			name:     "lowering an existing minimum is a weakening",
			base:     limitsOf("min_words: 3"),
			staged:   limitsOf("min_words: 2"),
			wantWeak: []string{key + "lowers min_words to 2"},
		},
		{
			name:     "raising an existing maximum is a weakening",
			base:     limitsOf("max_depth: 5"),
			staged:   limitsOf("max_depth: 6"),
			wantWeak: []string{key + "raises max_depth to 6"},
		},
		{
			name:   "a number with no direction is not judged",
			base:   limitsOf("page_size: 50"),
			staged: limitsOf("page_size: 500"),
		},
		{
			name:     "an opaque param keeps the raise judgement",
			base:     limitsOf("opaque_cap: 1"),
			staged:   limitsOf("opaque_cap: 2"),
			wantWeak: []string{key + "raises opaque_cap to 2"},
		},
		{
			name: "a narrow minimum below the default is info",
			staged: "overrides:\n  - files: [internal/acme/api.go]\n    analyzers:\n" +
				"      acme-limits:\n        params: {min_words: 1}\n",
			wantNarrow: []string{
				"overrides[internal/acme/api.go].acme-limits: lowers min_words to 1 for internal/acme/api.go",
			},
		},
		{
			name: "a narrow minimum above the default is not reported",
			staged: "overrides:\n  - files: [internal/acme/api.go]\n    analyzers:\n" +
				"      acme-limits:\n        params: {min_words: 6}\n",
		},
	}
	runParamCasesWith(t, acmeJudge(), testCases)
}

func TestSchemaJudge_ZeroDisables(t *testing.T) {
	t.Parallel()

	const key = "analyzers.acme-limits: "
	testCases := []paramCase{
		{
			name:       "turning a disabled cap on is not a weakening",
			staged:     limitsOf("hard_cap: 1"),
			wantNarrow: []string{key + "sets hard_cap to 1"},
		},
		{
			name:   "tightening an existing disabled cap is not a weakening",
			base:   limitsOf("hard_cap: 0"),
			staged: limitsOf("hard_cap: 5"),
		},
		{
			name:     "disabling an existing cap is a weakening",
			base:     limitsOf("soft_cap: 180"),
			staged:   limitsOf("soft_cap: 0"),
			wantWeak: []string{key + "raises soft_cap to 0"},
		},
		{
			name:     "disabling a cap that defaults on is a weakening",
			staged:   limitsOf("soft_cap: 0"),
			wantWeak: []string{key + "raises soft_cap to 0 above the schema default 180"},
		},
		{
			name:       "a cap that defaults off, set to the default, stays info",
			staged:     limitsOf("hard_cap: 0"),
			wantNarrow: []string{key + "sets hard_cap to 0"},
		},
	}
	runParamCasesWith(t, acmeJudge(), testCases)
}
