package gate

import (
	"maps"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestBuild_Origin(t *testing.T) {
	t.Parallel()
	profile := Origin{Layer: gatecfg.LayerProfile}
	from := func(layer gatecfg.Layer, key gatecfg.Key) Origin {
		return Origin{Layer: layer, Key: key}
	}
	testCases := []struct {
		name   string
		mutate func(*Input)
		want   map[string][]Origin
	}{
		{
			name:   "untouched steps come from the profile",
			mutate: func(*Input) {},
			want: map[string][]Origin{
				"go-build": {profile}, "go-test": {profile}, "go-lint": {profile},
				"governance": {profile}, "history": {profile}, "leak": {profile},
			},
		},
		{
			name: "a setting adds its layer to the steps that show it",
			mutate: func(in *Input) {
				in.Layers = map[gatecfg.Key]gatecfg.Layer{
					gatecfg.KeyParallel:     gatecfg.LayerPrivate,
					gatecfg.KeyFailOn:       gatecfg.LayerUser,
					gatecfg.KeyRequireTools: gatecfg.LayerUser,
					gatecfg.KeyLeak:         gatecfg.LayerPrivate,
					gatecfg.KeyTarget:       gatecfg.LayerProject,
				}
			},
			want: map[string][]Origin{
				"go-build": {profile},
				"go-test":  {profile, from(gatecfg.LayerPrivate, gatecfg.KeyParallel)},
				"go-lint":  {profile},
				"governance": {
					profile, from(gatecfg.LayerUser, gatecfg.KeyFailOn),
					from(gatecfg.LayerUser, gatecfg.KeyRequireTools),
				},
				"history": {
					profile, from(gatecfg.LayerUser, gatecfg.KeyFailOn),
					from(gatecfg.LayerUser, gatecfg.KeyRequireTools),
					from(gatecfg.LayerProject, gatecfg.KeyTarget),
				},
				"leak": {
					profile, from(gatecfg.LayerPrivate, gatecfg.KeyLeak),
					from(gatecfg.LayerProject, gatecfg.KeyTarget),
				},
			},
		},
		{
			name: "a range hides the layer of the target",
			mutate: func(in *Input) {
				in.Layers = map[gatecfg.Key]gatecfg.Layer{
					gatecfg.KeyTarget: gatecfg.LayerProject,
					gatecfg.KeyRange:  gatecfg.LayerFlag,
				}
			},
			want: map[string][]Origin{
				"go-build": {profile}, "go-test": {profile}, "go-lint": {profile},
				"governance": {profile},
				"history":    {profile, from(gatecfg.LayerFlag, gatecfg.KeyRange)},
				"leak":       {profile, from(gatecfg.LayerFlag, gatecfg.KeyRange)},
			},
		},
		{
			name: "a configured step comes from its file alone",
			mutate: func(in *Input) {
				in.Steps = gatecfg.Steps{
					{
						ID: "extra", Kind: "lint", Run: []string{"lint"},
						Layer: gatecfg.LayerPrivate,
					},
					{
						ID: "validate", Kind: "validate", Run: []string{"check"},
						Layer: gatecfg.LayerUser,
					},
				}
			},
			want: map[string][]Origin{
				"go-build": {profile}, "go-test": {profile},
				"extra":      {{Layer: gatecfg.LayerPrivate}},
				"governance": {profile}, "history": {profile}, "leak": {profile},
				"validate": {{Layer: gatecfg.LayerUser}},
			},
		},
		{
			name: "a runner target comes from the files that set it",
			mutate: func(in *Input) {
				in.Settings.Runner = "task"
				in.Targets = map[string]string{"test": "test"}
				in.Layers = map[gatecfg.Key]gatecfg.Layer{
					gatecfg.KeyRunner:         gatecfg.LayerProject,
					gatecfg.TargetKey("test"): gatecfg.LayerPrivate,
				}
			},
			want: map[string][]Origin{
				"go-build": {profile},
				"test": {
					from(gatecfg.LayerProject, gatecfg.KeyRunner),
					from(gatecfg.LayerPrivate, "targets.test"),
				},
				"go-lint": {profile}, "governance": {profile}, "history": {profile},
				"leak": {profile},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := baseInput()
			input.Roots = map[language.ID][]string{language.Go: {"."}}
			input.GoLint = GoLint{CoveredBy: "governance", Covered: []string{"."}}
			testCase.mutate(&input)
			assertOrigins(t, Build(input), testCase.want)
		})
	}
}

func assertOrigins(tb testing.TB, plan Plan, want map[string][]Origin) {
	tb.Helper()
	got := map[string][]Origin{}
	for _, step := range plan {
		got[step.ID] = step.Origin
	}
	if !maps.EqualFunc(got, want, slices.Equal) {
		tb.Errorf("origins = %v, want %v", got, want)
	}
}
