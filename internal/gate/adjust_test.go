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

func adjusting(layer gatecfg.Layer, steps ...gatecfg.Step) func(*Input) {
	return func(in *Input) {
		for _, step := range steps {
			step.Layer, step.Trust = layer, pass.TrustImplicit
			in.Steps = append(in.Steps, step)
		}
	}
}

func builtRows(mutations []func(*Input), ids []string) []string {
	input := baseInput()
	for _, mutate := range mutations {
		mutate(&input)
	}
	return shown(Build(input), ids...)
}

func TestBuild_AddedArgs(t *testing.T) {
	t.Parallel()
	private := gatecfg.LayerPrivate
	testCases := []struct {
		name   string
		mutate []func(*Input)
		ids    []string
		want   []string
	}{
		{
			name: "args go before the Go packages",
			mutate: []func(*Input){
				func(in *Input) {
					in.Roots = map[language.ID][]string{language.Go: {"."}}
					in.GoLint = GoLint{CoveredBy: "governance", Covered: []string{"."}}
				},
				adjusting(private,
					gatecfg.Step{ID: "go-build", Args: []string{"-tags=x"}},
					gatecfg.Step{ID: "go-test", Args: []string{"-race", "-count=1"}},
					gatecfg.Step{ID: "go-lint", Args: []string{"--fast"}},
				),
			},
			ids: []string{"go-build", "go-test", "go-lint"},
			want: []string{
				`go-build ready ["go" "build" "-o" "` + os.DevNull + `" "-tags=x" "./..."] [] ` +
					`[{profile } {private args}] ""`,
				`go-test ready ["go" "test" "-p" "4" "-json" "-race" "-count=1" "./..."] [] ` +
					`[{profile } {private args}] ""`,
				`go-lint skipped [] [] [{profile }] "covered by governance"`,
			},
		},
		{
			name: "args go before the modules of a workspace",
			mutate: []func(*Input){
				func(in *Input) {
					in.Roots = map[language.ID][]string{language.Go: {"a"}}
					in.GoWork = []string{"a"}
					in.GoLint = GoLint{Run: []string{"vxc", "lint"}}
				},
				adjusting(private, gatecfg.Step{ID: "go-test", Args: []string{"-race"}}),
			},
			ids: []string{"go-test"},
			want: []string{
				`go-test ready ["go" "test" "-p" "4" "-json" "-race" "./a/..."] [] ` +
					`[{profile } {private args}] ""`,
			},
		},
		{
			name: "a declared step takes both layers in order",
			mutate: []func(*Input){
				func(in *Input) {
					in.Steps = gatecfg.Steps{{
						ID: "check", Kind: "lint", Run: []string{"lint"}, Env: []string{"A=0"},
						Trust: pass.TrustImplicit, Layer: gatecfg.LayerProject,
					}}
				},
				adjusting(gatecfg.LayerUser, gatecfg.Step{
					ID: "check", Args: []string{"-u"}, Env: []string{"A=1", "B=1"},
				}),
				adjusting(private, gatecfg.Step{
					ID: "check", Args: []string{"-p"}, Env: []string{"A=2"},
				}),
			},
			ids: []string{"check"},
			want: []string{
				`check ready ["lint" "-u" "-p"] ["A=2" "B=1"] ` +
					`[{project } {user args} {user env} {private args} {private env}] ""`,
			},
		},
		{
			name: "a run adjustment replaces the command and keeps later args",
			mutate: []func(*Input){
				func(in *Input) { in.Roots = map[language.ID][]string{language.Rust: {"."}} },
				adjusting(gatecfg.LayerUser, gatecfg.Step{ID: "rust-build", Args: []string{"-u"}}),
				adjusting(private, gatecfg.Step{
					ID: "rust-build", Run: []string{"cargo", "build"}, Args: []string{"-p"},
				}),
			},
			ids: []string{"rust-build"},
			want: []string{
				`rust-build ready ["cargo" "build" "-p"] [] ` +
					`[{profile } {private run} {private args}] ""`,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := builtRows(testCase.mutate, testCase.ids)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Build() =\n%s\nwant\n%s",
					strings.Join(got, "\n"), strings.Join(testCase.want, "\n"))
			}
		})
	}
}

func TestBuild_ReplacedRun(t *testing.T) {
	t.Parallel()
	private := gatecfg.LayerPrivate
	testCases := []struct {
		name   string
		mutate []func(*Input)
		ids    []string
		want   []string
	}{
		{
			name: "a command makes an unconfigured step runnable",
			mutate: []func(*Input){
				func(in *Input) {
					in.Roots = map[language.ID][]string{language.JavaScript: {"."}}
				},
				adjusting(private, gatecfg.Step{ID: "javascript-build", Run: []string{"tsc"}}),
			},
			ids: []string{"javascript-build"},
			want: []string{
				`javascript-build ready ["tsc"] [] [{profile } {private run}] ""`,
			},
		},
		{
			name: "a command given to an empty step takes the gate env",
			mutate: []func(*Input){
				func(in *Input) {
					in.Roots = map[language.ID][]string{language.JavaScript: {"."}}
					in.Env = []gatecfg.LayerEnv{layerEnv(private, "A=1")}
				},
				adjusting(private, gatecfg.Step{ID: "javascript-build", Run: []string{"tsc"}}),
			},
			ids: []string{"javascript-build"},
			want: []string{
				`javascript-build ready ["tsc"] ["A=1"] ` +
					`[{profile } {private gate.env} {private run}] ""`,
			},
		},
		{
			name: "a missing tool is reported for the new command",
			mutate: []func(*Input){
				func(in *Input) {
					in.Roots = map[language.ID][]string{language.Rust: {"."}}
					in.HasTool = func(name string) bool { return name == "cargo" }
				},
				adjusting(private, gatecfg.Step{ID: "rust-build", Run: []string{"nosuch"}}),
			},
			ids: []string{"rust-build"},
			want: []string{
				`rust-build unavailable ["nosuch"] [] [{profile } {private run}] ` +
					`"tool missing: nosuch"`,
			},
		},
		{
			name: "a step pending trust stays untrusted",
			mutate: []func(*Input){
				func(in *Input) {
					in.Steps = gatecfg.Steps{{
						ID: "check", Kind: "lint", Run: []string{"lint"}, Trust: pass.TrustPending,
					}}
				},
				adjusting(private, gatecfg.Step{ID: "check", Run: []string{"other"}}),
			},
			ids: []string{"check"},
			want: []string{
				`check untrusted ["other"] [] [{private run}] "command is pending trust"`,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := builtRows(testCase.mutate, testCase.ids)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Build() =\n%s\nwant\n%s",
					strings.Join(got, "\n"), strings.Join(testCase.want, "\n"))
			}
		})
	}
}

func TestBuild_Adjust(t *testing.T) {
	t.Parallel()
	private := gatecfg.LayerPrivate
	pycache := "PYTHONPYCACHEPREFIX=" + filepath.Join(os.TempDir(), "pulsarules-pycache")
	testCases := []struct {
		name   string
		mutate []func(*Input)
		ids    []string
		want   []string
	}{
		{
			name: "an env adjustment inherits the rest of the profile step",
			mutate: []func(*Input){
				func(in *Input) { in.Roots = map[language.ID][]string{language.Python: {"."}} },
				adjusting(private, gatecfg.Step{
					ID: "python-test", Env: []string{"DATABASE_PORT=1"},
				}),
			},
			ids: []string{"python-test"},
			want: []string{
				`python-test ready ["python3" "-B" "-m" "pytest" "-q" "-p" "no:cacheprovider"] ` +
					`["` + pycache + `" "PYTHONDONTWRITEBYTECODE=1" "DATABASE_PORT=1"] ` +
					`[{profile } {private env}] ""`,
			},
		},
		{
			name: "a rooted id adjusts only its own root",
			mutate: []func(*Input){
				func(in *Input) {
					in.Roots = map[language.ID][]string{language.Dart: {"a", "b"}}
				},
				adjusting(private, gatecfg.Step{ID: "dart-test@b", Args: []string{"-j1"}}),
			},
			ids: []string{"dart-test@a", "dart-test@b"},
			want: []string{
				`dart-test@a ready ["dart" "test"] [] [{profile }] ""`,
				`dart-test@b ready ["dart" "test" "-j1"] [] [{profile } {private args}] ""`,
			},
		},
		{
			name: "a built-in takes an env and nothing else",
			mutate: []func(*Input){
				adjusting(private, gatecfg.Step{
					ID: "governance", Env: []string{"A=1"}, Run: []string{"true"},
				}),
			},
			ids: []string{"governance"},
			want: []string{
				`governance ready [] ["A=1"] [{profile } {private env}] ""`,
			},
		},
		{
			name: "a disabled step keeps its adjustment",
			mutate: []func(*Input){
				func(in *Input) { in.Roots = map[language.ID][]string{language.Rust: {"."}} },
				adjusting(private, gatecfg.Step{ID: "rust-build", Args: []string{"-v"}}),
				func(in *Input) {
					in.Disable = []gatecfg.Disabled{disabled(private, "rust-build", "slow")}
				},
			},
			ids: []string{"rust-build"},
			want: []string{
				`rust-build skipped ["cargo" "check" "--locked" "--all-targets" "-v"] [] ` +
					`[{profile } {private args} {private disable}] "disabled: slow"`,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := builtRows(testCase.mutate, testCase.ids)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Build() =\n%s\nwant\n%s",
					strings.Join(got, "\n"), strings.Join(testCase.want, "\n"))
			}
		})
	}
}

func TestBuild_AdjustSkipExits(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name   string
		lang   language.ID
		change gatecfg.Step
		want   []int
	}{
		{
			name:   "a new pytest command fails on any exit",
			lang:   language.Python,
			change: gatecfg.Step{ID: "python-test", Run: []string{"./checks.sh"}},
		},
		{
			name:   "a new dart command fails on any exit",
			lang:   language.Dart,
			change: gatecfg.Step{ID: "dart-test", Run: []string{"./checks.sh"}},
		},
		{
			name:   "a new lint command fails on any exit",
			lang:   language.Go,
			change: gatecfg.Step{ID: "go-lint", Run: []string{"./checks.sh"}},
		},
		{
			name:   "added arguments keep the exits of the profile command",
			lang:   language.Python,
			change: gatecfg.Step{ID: "python-test", Args: []string{"-x"}},
			want:   []int{5},
		},
		{
			name:   "an added env keeps the exits of the profile command",
			lang:   language.Dart,
			change: gatecfg.Step{ID: "dart-test", Env: []string{"A=1"}},
			want:   []int{65, 79},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := baseInput()
			input.Roots = map[language.ID][]string{testCase.lang: {"."}}
			input.GoLint = GoLint{Run: []string{"vxc", "lint"}}
			adjusting(gatecfg.LayerPrivate, testCase.change)(&input)

			plan := Build(input)

			at := slices.IndexFunc(plan, func(step Step) bool {
				return step.ID == testCase.change.ID
			})
			if got := plan[at].SkipExits; !slices.Equal(got, testCase.want) {
				t.Errorf("SkipExits = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestBuild_AdjustOtherFields(t *testing.T) {
	t.Parallel()
	input := baseInput()
	input.Roots = map[language.ID][]string{language.Go: {"."}}
	adjusting(gatecfg.LayerPrivate, gatecfg.Step{
		ID: "go-test", Dir: "sub", Decoder: "go-test-json", Timeout: "90s", Optional: true,
	})(&input)

	plan := Build(input)

	at := slices.IndexFunc(plan, func(step Step) bool { return step.ID == "go-test" })
	step := plan[at]
	got := fmt.Sprintf("%s %s %s %v %v %v",
		step.Kind, step.Dir, step.Decoder, step.Timeout, step.Optional, step.Origin)
	want := "test sub go-test-json 1m30s true [{profile } {private dir} {private decoder} " +
		"{private timeout} {private optional}]"
	if got != want {
		t.Errorf("Build() = %q, want %q", got, want)
	}
}
