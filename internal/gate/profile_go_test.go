package gate

import (
	"fmt"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func goPlanLines(plan Plan) []string {
	var lines []string
	for _, step := range plan {
		if step.Source == SourceBuiltin {
			continue
		}
		lines = append(lines, fmt.Sprintf(
			"%s|%s|%s|%s|%q|%s|%s|%q|%q", step.ID, step.Kind, step.Source, step.Status,
			step.Reason, step.Dir, step.Decoder, step.Run, step.Env,
		))
	}
	return lines
}

func TestGoProfile_Plan(t *testing.T) {
	t.Parallel()
	const (
		build = `go-build|build|default|ready|""|.||["go" "build" "-o" "/dev/null" "./..."]|[]`
		test  = `go-test|test|default|ready|""|.|go-test-json|` +
			`["go" "test" "-p" "4" "-json" "./..."]|[]`
	)
	testCases := []struct {
		name string
		lint GoLint
		tool func(string) bool
		want []string
	}{
		{
			name: "lint covered by governance is skipped",
			lint: GoLint{CoveredBy: "governance (golangci-lint)", Covered: []string{"."}},
			want: []string{
				build, test,
				`go-lint|lint|default|skipped|"covered by governance (golangci-lint)"|.||[]|[]`,
			},
		},
		{
			name: "uncovered lint runs the chosen linter",
			lint: GoLint{Run: []string{"/opt/vxc", "lint", "-delegate=false", "./..."}},
			want: []string{
				build, test,
				`go-lint|lint|default|ready|""|.||["/opt/vxc" "lint" "-delegate=false" "./..."]|[]`,
			},
		},
		{
			name: "no linter to choose is unavailable",
			lint: GoLint{Fault: "no linter binary found"},
			want: []string{
				build, test,
				`go-lint|lint|default|unavailable|"no linter binary found"|.||[]|[]`,
			},
		},
		{
			name: "missing lint binary is unavailable",
			lint: GoLint{Run: []string{"golangci-lint", "run"}},
			tool: func(name string) bool { return name == "go" },
			want: []string{
				build, test,
				`go-lint|lint|default|unavailable|"tool missing: golangci-lint"|.||` +
					`["golangci-lint" "run"]|[]`,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := baseInput()
			input.Roots = map[language.ID][]string{language.Go: {"."}}
			input.GoLint = testCase.lint
			if testCase.tool != nil {
				input.HasTool = testCase.tool
			}
			if got := goPlanLines(Build(input)); !slices.Equal(got, testCase.want) {
				t.Fatalf("plan = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestGoProfile_OwnGateSteps(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name  string
		steps gatecfg.Steps
		want  []string
	}{
		{
			name: "own test and lint steps replace the defaults they name",
			steps: gatecfg.Steps{
				{ID: "go-test", Kind: "test", Run: []string{"go", "test", "-race", "./..."}},
				{ID: "golangci-lint", Kind: "lint", Run: []string{"golangci-lint", "run"}},
			},
			want: []string{
				"build/go-build/default/ready",
				"test/go-test/config/ready",
				"lint/golangci-lint/config/ready",
			},
		},
		{
			name:  "a config go-lint replaces the profile lint",
			steps: gatecfg.Steps{{ID: "go-lint", Kind: "lint", Run: []string{"make", "lint"}}},
			want: []string{
				"build/go-build/default/ready",
				"test/go-test/default/ready",
				"lint/go-lint/config/ready",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := baseInput()
			input.Roots = map[language.ID][]string{language.Go: {"."}}
			input.GoLint = GoLint{CoveredBy: "governance", Covered: []string{"."}}
			input.Steps = testCase.steps
			got := summary(Build(input))[:len(testCase.want)]
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("plan = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestGoProfile_Workspace(t *testing.T) {
	t.Parallel()
	const covered = `go-lint|lint|default|skipped|"covered by governance"|.||[]|[]`
	testCases := []struct {
		name   string
		dirs   []string
		goWork []string
		lint   GoLint
		want   []string
	}{
		{
			name:   "used modules share one root step naming each of them",
			dirs:   []string{"a", "b", "c/d"},
			goWork: []string{"a", "b", "c/d"},
			lint:   GoLint{CoveredBy: "governance", Covered: []string{"a", "b", "c/d"}},
			want: []string{
				`go-build|build|default|ready|""|.||` +
					`["go" "build" "-o" "/dev/null" "./a/..." "./b/..." "./c/d/..."]|[]`,
				`go-test|test|default|ready|""|.|go-test-json|` +
					`["go" "test" "-p" "4" "-json" "./a/..." "./b/..." "./c/d/..."]|[]`,
				covered,
			},
		},
		{
			name:   "a root module and a sibling checkout stay covered",
			dirs:   []string{".", "../lib", "tools"},
			goWork: []string{".", "../lib"},
			lint: GoLint{
				CoveredBy: "governance",
				Covered:   []string{".", "../lib"},
				Run:       []string{"vxc"},
			},
			want: []string{
				`go-build|build|default|ready|""|.||` +
					`["go" "build" "-o" "/dev/null" "./..." "../lib/..."]|[]`,
				`go-build@tools|build|default|ready|""|tools||` +
					`["go" "build" "-o" "/dev/null" "./..."]|[]`,
				`go-test|test|default|ready|""|.|go-test-json|` +
					`["go" "test" "-p" "4" "-json" "./..." "../lib/..."]|[]`,
				`go-test@tools|test|default|ready|""|tools|go-test-json|` +
					`["go" "test" "-p" "4" "-json" "./..."]|[]`,
				`go-lint@tools|lint|default|ready|""|tools||["vxc"]|[]`,
			},
		},
		{
			name:   "an uncovered linter runs inside each module",
			dirs:   []string{"a", "b"},
			goWork: []string{"a", "b"},
			lint:   GoLint{Run: []string{"vxc", "lint"}},
			want: []string{
				`go-build|build|default|ready|""|.||` +
					`["go" "build" "-o" "/dev/null" "./a/..." "./b/..."]|[]`,
				`go-test|test|default|ready|""|.|go-test-json|` +
					`["go" "test" "-p" "4" "-json" "./a/..." "./b/..."]|[]`,
				`go-lint@a|lint|default|ready|""|a||["vxc" "lint"]|[]`,
				`go-lint@b|lint|default|ready|""|b||["vxc" "lint"]|[]`,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := baseInput()
			input.Roots = map[language.ID][]string{language.Go: testCase.dirs}
			input.GoWork, input.GoLint = testCase.goWork, testCase.lint
			if got := goPlanLines(Build(input)); !slices.Equal(got, testCase.want) {
				t.Fatalf("plan = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestGoProfile_LintSkipExits(t *testing.T) {
	t.Parallel()
	input := baseInput()
	input.Roots = map[language.ID][]string{language.Go: {"."}}
	input.GoLint = GoLint{Run: []string{"vxc", "lint"}}
	plan := Build(input)
	idx := slices.IndexFunc(plan, func(step Step) bool { return step.Kind == KindLint })
	if got, want := plan[idx].SkipExits, []int{5}; !slices.Equal(got, want) {
		t.Fatalf("skip exits = %v, want %v", got, want)
	}
}

func stageLines(plan Plan) []string {
	var lines []string
	for _, step := range plan {
		if step.Source == SourceBuiltin && step.Kind != KindGovernance {
			continue
		}
		lines = append(lines, fmt.Sprintf(
			"%s|%q|%q|%s|%s", step.ID, step.Run, step.StageArgs, step.Options["scope"],
			keysFrom(step.Origin, gatecfg.LayerFlag),
		))
	}
	return lines
}

func keysFrom(origins []Origin, layer gatecfg.Layer) (keys string) {
	for _, origin := range origins {
		if origin.Layer == layer {
			keys += string(origin.Key) + ";"
		}
	}
	return keys
}

func TestGoProfile_Stage(t *testing.T) {
	t.Parallel()
	const (
		build      = `go-build|["go" "build" "-o" "/dev/null" "./..."]|[]||`
		lint       = `go-lint|[]|[]||`
		changed    = `governance|[]|[]|changed|`
		full       = `governance|[]|[]|full|stage;`
		mergeTest  = `go-test|["go" "test" "-p" "4" "-json" "./..."]|[]||`
		releasedAt = `go-test|["go" "test" "-p" "4" "-json" "-race" "-count=1" "./..."]|` +
			`["-race" "-count=1"]||stage;`
	)
	adjusted := func(change gatecfg.Step) gatecfg.Steps {
		change.ID, change.Layer = "go-test", gatecfg.LayerPrivate
		return gatecfg.Steps{change}
	}
	testCases := []struct {
		name  string
		stage Stage
		steps gatecfg.Steps
		want  []string
	}{
		{name: "no stage plans the merge run", want: []string{build, mergeTest, lint, changed}},
		{
			name: "the merge stage plans the same", stage: StageMerge,
			want: []string{build, mergeTest, lint, changed},
		},
		{
			name: "release races uncached and judges everything", stage: StageRelease,
			want: []string{build, releasedAt, lint, full},
		},
		{
			name: "a race flag the repository adds is not doubled", stage: StageRelease,
			steps: adjusted(gatecfg.Step{Args: []string{"-race"}}),
			want: []string{
				build,
				`go-test|["go" "test" "-p" "4" "-json" "-race" "-count=1" "./..."]|` +
					`["-count=1"]||stage;`,
				lint, full,
			},
		},
		{
			name: "a count the repository sets already skips the cache", stage: StageRelease,
			steps: adjusted(gatecfg.Step{Args: []string{"-count", "3"}}),
			want: []string{
				build,
				`go-test|["go" "test" "-p" "4" "-json" "-count" "3" "-race" "./..."]|` +
					`["-race"]||stage;`,
				lint, full,
			},
		},
		{
			name: "a switched off race is switched on", stage: StageRelease,
			steps: adjusted(gatecfg.Step{Args: []string{"-race=false"}}),
			want: []string{
				build,
				`go-test|["go" "test" "-p" "4" "-json" "-race=false" "-race" "-count=1" "./..."]|` +
					`["-race" "-count=1"]||stage;`,
				lint, full,
			},
		},
		{
			name: "a value spelled like a flag name is no flag", stage: StageRelease,
			steps: adjusted(gatecfg.Step{Args: []string{"-run", "race"}}),
			want: []string{
				build,
				`go-test|["go" "test" "-p" "4" "-json" "-run" "race" "-race" "-count=1" "./..."]|` +
					`["-race" "-count=1"]||stage;`,
				lint, full,
			},
		},
		{
			name: "a race flag in GOFLAGS is not doubled", stage: StageRelease,
			steps: adjusted(gatecfg.Step{Env: []string{"GOFLAGS=-trimpath -race"}}),
			want: []string{
				build,
				`go-test|["go" "test" "-p" "4" "-json" "-count=1" "./..."]|["-count=1"]||stage;`,
				lint, full,
			},
		},
		{
			name: "a command the repository rewrites takes no stage args", stage: StageRelease,
			steps: adjusted(gatecfg.Step{Run: []string{"make", "test"}}),
			want:  []string{build, `go-test|["make" "test"]|[]||`, lint, full},
		},
		{
			name: "a replaced test step runs as written", stage: StageRelease,
			steps: adjusted(gatecfg.Step{Kind: "test", Run: []string{"go", "test", "./..."}}),
			want:  []string{build, `go-test|["go" "test" "./..."]|[]||`, lint, full},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := baseInput()
			input.Roots = map[language.ID][]string{language.Go: {"."}}
			input.GoLint = GoLint{CoveredBy: "governance", Covered: []string{"."}}
			input.Scope, input.Stage, input.Steps = ScopeChanged, testCase.stage, testCase.steps
			input.Layers = map[gatecfg.Key]gatecfg.Layer{gatecfg.KeyStage: gatecfg.LayerFlag}
			if got := stageLines(Build(input)); !slices.Equal(got, testCase.want) {
				t.Fatalf("plan = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestGoProfile_ReleaseLeavesOtherStacksAlone(t *testing.T) {
	t.Parallel()
	input := baseInput()
	input.Roots = map[language.ID][]string{
		language.Dart: {"."}, language.Python: {"."}, language.Rust: {"."},
	}
	merged := stageLines(Build(input))
	input.Stage = StageRelease
	if got := stageLines(Build(input)); !slices.Equal(got, merged) {
		t.Fatalf("plan = %q, want the merge plan %q", got, merged)
	}
}
