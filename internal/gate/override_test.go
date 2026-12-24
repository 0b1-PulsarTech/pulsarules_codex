package gate

import (
	"errors"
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

func disabled(layer gatecfg.Layer, id, reason string) gatecfg.Disabled {
	return gatecfg.Disabled{ID: id, Reason: reason, Layer: layer}
}

func TestBuild_Disable(t *testing.T) {
	t.Parallel()
	private := gatecfg.LayerPrivate
	testCases := []struct {
		name   string
		mutate func(*Input)
		ids    []string
		want   []string
	}{
		{
			name: "a profile step is skipped with its reason",
			mutate: func(in *Input) {
				in.Roots = map[language.ID][]string{language.Rust: {"."}}
				in.Disable = []gatecfg.Disabled{disabled(private, "rust-build", "tests build it")}
			},
			ids: []string{"rust-build"},
			want: []string{
				`rust-build skipped ["cargo" "check" "--locked" "--all-targets"] [] ` +
					`[{profile } {private disable}] "disabled: tests build it"`,
			},
		},
		{
			name: "a bare id reaches every root and a rooted one only its own",
			mutate: func(in *Input) {
				in.Roots = map[language.ID][]string{language.Dart: {"a", "b"}}
				in.Disable = []gatecfg.Disabled{
					disabled(private, "dart-build", "all"),
					disabled(private, "dart-test@b", "one"),
				}
			},
			ids: []string{"dart-build@a", "dart-build@b", "dart-test@a", "dart-test@b"},
			want: []string{
				`dart-build@a skipped ["dart" "analyze"] [] [{profile } {private disable}] "disabled: all"`,
				`dart-build@b skipped ["dart" "analyze"] [] [{profile } {private disable}] "disabled: all"`,
				`dart-test@a ready ["dart" "test"] [] [{profile }] ""`,
				`dart-test@b skipped ["dart" "test"] [] [{profile } {private disable}] "disabled: one"`,
			},
		},
		{
			name: "the higher layer's reason wins and both are credited",
			mutate: func(in *Input) {
				in.Disable = []gatecfg.Disabled{
					disabled(gatecfg.LayerUser, "history", "user"),
					disabled(private, "history", "private"),
				}
			},
			ids: []string{"history"},
			want: []string{
				`history skipped [] [] [{profile } {user disable} {private disable}] ` +
					`"disabled: private"`,
			},
		},
		{
			name: "a step pending trust is skipped too",
			mutate: func(in *Input) {
				in.Steps = gatecfg.Steps{{
					ID: "check", Kind: "lint", Run: []string{"lint"}, Trust: pass.TrustPending,
				}}
				in.Disable = []gatecfg.Disabled{disabled(private, "check", "off here")}
			},
			ids: []string{"check"},
			want: []string{
				`check skipped ["lint"] [] [{private disable}] "disabled: off here"`,
			},
		},
		{
			name: "without governance the go lint is no longer covered",
			mutate: func(in *Input) {
				in.Roots = map[language.ID][]string{language.Go: {"."}}
				in.GoLint = GoLint{
					CoveredBy: "governance", Covered: []string{"."}, Run: []string{"vxc", "lint"},
				}
				in.Disable = []gatecfg.Disabled{disabled(private, "governance", "too slow")}
			},
			ids: []string{"go-lint"},
			want: []string{
				`go-lint ready ["vxc" "lint"] [] [{profile } {private disable}] ""`,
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

func TestCheckOverrides(t *testing.T) {
	t.Parallel()
	const known = "(steps: rust-build, rust-test, rust-lint, governance, history, leak)"
	testCases := []struct {
		name    string
		disable gatecfg.Disabled
		want    string
	}{
		{
			name:    "a planned step is known",
			disable: disabled(gatecfg.LayerPrivate, "rust-test", "x"),
		},
		{
			name:    "a built-in left out of this plan is known",
			disable: disabled(gatecfg.LayerPrivate, "validate", "x"),
		},
		{
			name:    "the user file may name a profile step this repository lacks",
			disable: disabled(gatecfg.LayerUser, "dart-test", "x"),
		},
		{
			name:    "the private file may not",
			disable: disabled(gatecfg.LayerPrivate, "dart-test", "x"),
			want: `unconfigured: gate.disable in the private file names no step "dart-test" ` +
				known,
		},
		{
			name:    "a misspelt id is refused from the user file too",
			disable: disabled(gatecfg.LayerUser, "rust-tset", "x"),
			want:    `unconfigured: gate.disable in the user file names no step "rust-tset" ` + known,
		},
		{
			name:    "a root the repository lacks is refused",
			disable: disabled(gatecfg.LayerPrivate, "rust-test@nowhere", "x"),
			want: `unconfigured: gate.disable in the private file names no step ` +
				`"rust-test@nowhere" ` + known,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := baseInput()
			input.Roots = map[language.ID][]string{language.Rust: {"."}}
			input.Disable = []gatecfg.Disabled{testCase.disable}
			var got string
			err := CheckOverrides(input, Build(input))
			if err != nil {
				got = err.Error()
			}
			if got != testCase.want || (err != nil) != errors.Is(err, ErrUnconfigured) {
				t.Errorf("CheckOverrides() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestCheckOverrides_Adjustments(t *testing.T) {
	t.Parallel()
	const known = "(steps: rust-build, rust-test, rust-lint, governance, history, leak)"
	testCases := []struct {
		name  string
		layer gatecfg.Layer
		step  gatecfg.Step
		want  string
	}{
		{
			name: "a planned step", layer: gatecfg.LayerPrivate,
			step: gatecfg.Step{ID: "rust-test", Args: []string{"-v"}},
		},
		{
			name: "the user file may adjust a step this repository lacks", layer: gatecfg.LayerUser,
			step: gatecfg.Step{ID: "go-test", Args: []string{"-race"}},
		},
		{
			name: "an unknown id lists the valid ones", layer: gatecfg.LayerPrivate,
			step: gatecfg.Step{ID: "rust-tset", Args: []string{"-v"}},
			want: `unconfigured: gate.steps in the private file names no step "rust-tset" ` +
				known + ": a new step needs a kind",
		},
		{
			name: "a built-in takes no command", layer: gatecfg.LayerPrivate,
			step: gatecfg.Step{ID: "governance", Run: []string{"true"}},
			want: `unconfigured: gate.steps in the private file: built-in step "governance" ` +
				`takes only env and timeout`,
		},
		{
			name: "a built-in takes a timeout", layer: gatecfg.LayerPrivate,
			step: gatecfg.Step{ID: "governance", Timeout: "1h"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := baseInput()
			input.Roots = map[language.ID][]string{language.Rust: {"."}}
			adjusting(testCase.layer, testCase.step)(&input)
			var got string
			err := CheckOverrides(input, Build(input))
			if err != nil {
				got = err.Error()
			}
			if got != testCase.want || (err != nil) != errors.Is(err, ErrUnconfigured) {
				t.Errorf("CheckOverrides() = %q, want %q", got, testCase.want)
			}
		})
	}
}
