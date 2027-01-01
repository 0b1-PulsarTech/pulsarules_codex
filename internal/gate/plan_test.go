package gate

import (
	"slices"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func allTools(string) bool { return true }

func baseInput() Input {
	return Input{
		Settings: (&gatecfg.Entry{}).Settings(),
		Range:    "main..HEAD",
		HasTool:  allTools,
	}
}

func summary(plan Plan) []string {
	lines := make([]string, 0, len(plan))
	for _, step := range plan {
		lines = append(
			lines,
			string(step.Kind)+"/"+step.ID+"/"+string(step.Source)+"/"+string(step.Status),
		)
	}
	return lines
}

func TestBuild_Order(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name   string
		mutate func(*Input)
		want   []string
	}{
		{
			name:   "no language runs only the built-ins",
			mutate: func(*Input) {},
			want: []string{
				"governance/governance/builtin/ready",
				"history/history/builtin/ready",
				"leak/leak/builtin/ready",
			},
		},
		{
			name: "go repo builds, tests, then built-ins",
			mutate: func(in *Input) {
				in.Roots = map[language.ID][]string{language.Go: {"."}}
				in.GoLint = GoLint{CoveredBy: "governance", Covered: []string{"."}}
			},
			want: []string{
				"build/go-build/default/ready",
				"test/go-test/default/ready",
				"lint/go-lint/default/skipped",
				"governance/governance/builtin/ready",
				"history/history/builtin/ready",
				"leak/leak/builtin/ready",
			},
		},
		{
			name: "validate joins when an overlay is present",
			mutate: func(in *Input) {
				in.HasOverlay = true
			},
			want: []string{
				"governance/governance/builtin/ready",
				"history/history/builtin/ready",
				"validate/validate/builtin/ready",
				"leak/leak/builtin/ready",
			},
		},
		{
			name: "validate off and leak off drop their steps",
			mutate: func(in *Input) {
				in.HasOverlay = true
				in.Settings.Validate = "off"
				in.Settings.Leak = "off"
			},
			want: []string{
				"governance/governance/builtin/ready",
				"history/history/builtin/ready",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := baseInput()
			testCase.mutate(&input)
			got := summary(Build(input))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("plan = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestBuild_ConfigStepReplacesDefaults(t *testing.T) {
	t.Parallel()
	input := baseInput()
	input.Roots = map[language.ID][]string{language.Go: {"."}}
	input.Steps = gatecfg.Steps{{
		ID: "go-test", Kind: "test", Run: []string{"go", "test", "-race", "./..."},
		Env: []string{"A=1"}, Dir: "sub", Decoder: "go-test-json", Timeout: "5m", Optional: true,
	}}
	var found Step
	for _, step := range Build(input) {
		if step.Kind == KindTest {
			found = step
		}
	}
	want := Step{
		ID: "go-test", Kind: KindTest, Source: SourceConfig, Dir: "sub",
		Run: []string{"go", "test", "-race", "./..."}, Env: []string{"A=1"},
		Decoder: "go-test-json", Timeout: 5 * time.Minute, Optional: true, Status: StatusReady,
	}
	if keyOf(found) != keyOf(want) || !slices.Equal(found.Run, want.Run) ||
		!slices.Equal(found.Env, want.Env) {
		t.Fatalf("step = %+v, want %+v", found, want)
	}
	if got := summary(Build(input)); slices.Contains(got, "test/go-test/default/ready") {
		t.Fatalf("default test step still planned: %q", got)
	}
}

func TestBuild_MissingTool(t *testing.T) {
	t.Parallel()
	input := baseInput()
	input.Roots = map[language.ID][]string{language.Dart: {"."}}
	input.HasTool = func(name string) bool { return name != "dart" }
	plan := Build(input)
	got := summary(plan)[:2]
	want := []string{"build/dart-build/default/unavailable", "test/dart-test/default/unavailable"}
	if !slices.Equal(got, want) {
		t.Fatalf("plan = %q, want %q", got, want)
	}
	if plan[0].Reason != "tool missing: dart" {
		t.Fatalf("reason = %q", plan[0].Reason)
	}
}

type stepKey struct {
	id, dir, decoder string
	kind             Kind
	source           Source
	status           Status
	timeout          time.Duration
	isOptional       bool
}

func keyOf(step Step) stepKey {
	return stepKey{
		id: step.ID, dir: step.Dir, decoder: step.Decoder, kind: step.Kind, source: step.Source,
		status: step.Status, timeout: step.Timeout, isOptional: step.Optional,
	}
}

func TestBuild_PendingStepIsNeverRunnable(t *testing.T) {
	t.Parallel()
	input := baseInput()
	input.Steps = gatecfg.Steps{{ID: "x", Kind: "test", Run: []string{"go", "test"}}}
	input.Steps.MarkTrust(pass.TrustPending)
	var found Step
	for _, step := range Build(input) {
		if step.ID == "x" {
			found = step
		}
	}
	if found.Status != StatusUntrusted || found.IsRunnable() || found.Trust != pass.TrustPending {
		t.Fatalf("step = %+v", found)
	}
}

func TestBuild_DeclaredKindsReplaceBuiltins(t *testing.T) {
	t.Parallel()
	input := baseInput()
	input.Steps = gatecfg.Steps{
		{ID: "check", Kind: "validate", Run: []string{"echo"}},
		{ID: "gov", Kind: "governance", Run: []string{"echo"}},
	}
	want := []string{
		"history/history/builtin/ready",
		"leak/leak/builtin/ready",
		"validate/check/config/ready",
		"governance/gov/config/ready",
	}
	if got := summary(Build(input)); !slices.Equal(got, want) {
		t.Fatalf("plan = %q, want %q", got, want)
	}
}

func TestBuild_ConfigReplacesByID(t *testing.T) {
	t.Parallel()
	input := baseInput()
	input.Roots = map[language.ID][]string{language.Go: {"."}, language.Dart: {"."}}
	input.Steps = gatecfg.Steps{{ID: "go-test", Kind: "test", Run: []string{"go", "test"}}}
	got := summary(Build(input))
	for _, want := range []string{"test/go-test/config/ready", "test/dart-test/default/ready"} {
		if !slices.Contains(got, want) {
			t.Fatalf("plan %q lacks %q", got, want)
		}
	}
	if slices.Contains(got, "test/go-test/default/ready") {
		t.Fatalf("default go-test kept: %q", got)
	}
}

func TestBuild_ClonesAndDefaultsHasTool(t *testing.T) {
	t.Parallel()
	input := baseInput()
	input.HasTool = nil
	run := []string{"definitely-missing-tool-xyz"}
	input.Steps = gatecfg.Steps{{ID: "a", Kind: "lint", Run: run, Env: []string{"A=1"}}}
	var found Step
	for _, step := range Build(input) {
		if step.ID == "a" {
			found = step
		}
	}
	run[0] = "changed"
	if found.Status != StatusUnavailable || found.Run[0] != "definitely-missing-tool-xyz" {
		t.Fatalf("step = %+v", found)
	}
}
