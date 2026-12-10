package gate

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestRunnerStep(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		runner   string
		targets  map[string]string
		declared []string
		hasTool  bool
		kind     Kind
		want     []string
		wantOK   bool
		status   Status
	}{
		{"no runner never sniffs", "", nil, []string{"test"}, true, KindTest, nil, false, ""},
		{"undeclared target is skipped", "task", nil, nil, true, KindTest, nil, false, ""},
		{
			"declared target of the same name",
			"task",
			nil,
			[]string{"test"},
			true,
			KindTest,
			[]string{"task", "test"},
			true,
			StatusReady,
		},
		{
			"mapped target",
			"make",
			map[string]string{"test": "check"},
			nil,
			true,
			KindTest,
			[]string{"make", "check"},
			true,
			StatusReady,
		},
		{
			"missing runner binary",
			"just",
			nil,
			[]string{"build"},
			false,
			KindBuild,
			[]string{"just", "build"},
			true,
			StatusUnavailable,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := baseInput()
			input.Settings.Runner = testCase.runner
			input.Targets, input.Declared = testCase.targets, testCase.declared
			input.HasTool = func(string) bool { return testCase.hasTool }
			step, ok := runnerStep(input, testCase.kind)
			if ok != testCase.wantOK || !slices.Equal(step.Run, testCase.want) ||
				step.Status != testCase.status {
				t.Fatalf(
					"step = %+v ok=%v, want %q ok=%v %q",
					step,
					ok,
					testCase.want,
					testCase.wantOK,
					testCase.status,
				)
			}
		})
	}
}

func TestBuild_RunnerBeatsDefault(t *testing.T) {
	t.Parallel()
	input := baseInput()
	input.Settings.Runner = "task"
	input.Declared = []string{"test"}
	input.Roots = map[language.ID][]string{language.Go: {"."}}
	got := summary(Build(input))[:2]
	want := []string{"build/go-build/default/ready", "test/test/runner/ready"}
	if !slices.Equal(got, want) {
		t.Fatalf("plan = %q, want %q", got, want)
	}
}
