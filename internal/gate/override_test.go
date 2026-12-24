package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func shown(plan Plan, ids ...string) []string {
	lines := make([]string, 0, len(ids))
	for _, id := range ids {
		for _, step := range plan {
			if step.ID == id {
				lines = append(lines, fmt.Sprintf(
					"%s %s %q %q %v %q",
					step.ID, step.Status, step.Run, step.Env, step.Origin, step.Reason,
				))
			}
		}
	}
	return lines
}

func layerEnv(layer gatecfg.Layer, pairs ...string) gatecfg.LayerEnv {
	return gatecfg.LayerEnv{Layer: layer, Env: pairs}
}

func TestBuild_GateEnv(t *testing.T) {
	t.Parallel()
	pycache := "PYTHONPYCACHEPREFIX=" + filepath.Join(os.TempDir(), "pulsarules-pycache")
	testCases := []struct {
		name   string
		mutate func(*Input)
		ids    []string
		want   []string
	}{
		{
			name: "it reaches a profile step and wins over the profile's own",
			mutate: func(in *Input) {
				in.Roots = map[language.ID][]string{language.Python: {"."}}
				in.Env = []gatecfg.LayerEnv{
					layerEnv(gatecfg.LayerPrivate, "PYTHONDONTWRITEBYTECODE=0", "A=1"),
				}
			},
			ids: []string{"python-build"},
			want: []string{
				`python-build ready ["python3" "-B" "-m" "compileall" "-q" "."] ` +
					`["` + pycache + `" "PYTHONDONTWRITEBYTECODE=0" "A=1"] ` +
					`[{profile } {private gate.env}] ""`,
			},
		},
		{
			name: "a declared step's own value wins and goflags join",
			mutate: func(in *Input) {
				in.Steps = gatecfg.Steps{{
					ID: "check", Kind: "lint", Run: []string{"lint"}, Layer: gatecfg.LayerPrivate,
					Env: []string{"A=step", "GOFLAGS=-race"}, Trust: pass.TrustImplicit,
				}}
				in.Env = []gatecfg.LayerEnv{
					layerEnv(gatecfg.LayerUser, "A=user", "B=user", "GOFLAGS=-tags=a"),
					layerEnv(gatecfg.LayerPrivate, "B=private"),
				}
			},
			ids: []string{"check"},
			want: []string{
				`check ready ["lint"] ["A=step" "B=private" "GOFLAGS=-tags=a -race"] ` +
					`[{private } {user gate.env} {private gate.env}] ""`,
			},
		},
		{
			name: "a built-in and a step with no command take none",
			mutate: func(in *Input) {
				in.Roots = map[language.ID][]string{language.Go: {"."}}
				in.GoLint = GoLint{CoveredBy: "governance", Covered: []string{"."}}
				in.Env = []gatecfg.LayerEnv{layerEnv(gatecfg.LayerPrivate, "A=1")}
			},
			ids: []string{"go-lint", "governance"},
			want: []string{
				`go-lint skipped [] [] [{profile }] "covered by governance"`,
				`governance ready [] [] [{profile }] ""`,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := baseInput()
			testCase.mutate(&input)
			got := shown(Build(input), testCase.ids...)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Build() =\n%s\nwant\n%s",
					strings.Join(got, "\n"), strings.Join(testCase.want, "\n"))
			}
		})
	}
}
