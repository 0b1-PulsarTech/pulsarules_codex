package lintconfig

import "testing"

func TestPulsarulesWeakened_PresetDefault(t *testing.T) {
	t.Parallel()

	const strict = "preset: strict\n"
	global := func(limit string) string {
		return "analyzers:\n  complexity:\n    params: {max_params: " + limit + "}\n"
	}
	testCases := []paramCase{
		{
			name:   "a global value above the preset default is a weakening",
			staged: strict + global("6"),
			wantWeak: []string{
				"analyzers.complexity: raises max_params to 6 above the strict default 4",
			},
		},
		{
			name:       "a global value at the preset default stays info",
			staged:     strict + global("4"),
			wantNarrow: []string{"analyzers.complexity: sets max_params to 4"},
		},
		{
			name:       "a global value below the preset default stays info",
			staged:     strict + global("3"),
			wantNarrow: []string{"analyzers.complexity: sets max_params to 3"},
		},
		{
			name: "a narrow single file value stays tight",
			staged: strict + overrideOf(
				"[internal/acme/api.go]",
				"        params: {max_params: 5}\n",
			),
			wantNarrow: []string{
				"overrides[internal/acme/api.go].complexity: raises max_params to 5 for internal/acme/api.go",
			},
		},
		{
			name:       "no preset keeps the info",
			staged:     global("6"),
			wantNarrow: []string{"analyzers.complexity: sets max_params to 6"},
		},
		{
			name:       "a preset without that value keeps the info",
			staged:     "preset: recommended\n" + global("6"),
			wantNarrow: []string{"analyzers.complexity: sets max_params to 6"},
		},
	}
	runParamCases(t, testCases)
}

func TestPulsarulesWeakened_PresetChange(t *testing.T) {
	t.Parallel()

	const strict = "preset: strict\n"
	global := "analyzers:\n  complexity:\n    params: {max_params: 6}\n"
	testCases := []paramCase{
		{
			name:   "keeping strict and adding a raise is a weakening",
			base:   strict,
			staged: strict + global,
			wantWeak: []string{
				"analyzers.complexity: raises max_params to 6 above the strict default 4",
			},
		},
		{
			name:   "dropping the preset while adding a raise is a weakening",
			base:   strict,
			staged: global,
			wantWeak: []string{
				"analyzers.complexity: raises max_params to 6 above the strict default 4",
				"preset: changes the preset from strict to none",
			},
		},
		{
			name:   "switching strict to recommended is a weakening",
			base:   strict,
			staged: "preset: recommended\n" + global,
			wantWeak: []string{
				"analyzers.complexity: raises max_params to 6 above the strict default 4",
				"preset: changes the preset from strict to recommended",
			},
		},
		{
			name:     "dropping strict alone is a weakening",
			base:     strict,
			staged:   "analyzers: {}\n",
			wantWeak: []string{"preset: changes the preset from strict to none"},
		},
		{
			name:       "no preset on either side stays info",
			staged:     global,
			wantNarrow: []string{"analyzers.complexity: sets max_params to 6"},
		},
		{
			name:   "raising the preset is not a weakening",
			base:   "preset: recommended\n",
			staged: strict,
		},
	}
	runParamCases(t, testCases)
}
