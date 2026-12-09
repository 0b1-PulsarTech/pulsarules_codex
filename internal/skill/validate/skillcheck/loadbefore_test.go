package skillcheck

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/loadbefore"
)

func TestLoadBefore(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		spec loadbefore.Spec
		want string
	}{
		{name: "no gate"},
		{name: "valid gate", spec: loadbefore.Spec{
			Paths: []string{"**/*_test.go"}, Commands: []string{"git commit"},
		}},
		{
			name: "bad glob",
			spec: loadbefore.Spec{Paths: []string{"**/[x"}},
			want: `skill "integration-tests" load_before: bad load_before path glob`,
		},
		{
			name: "blank command",
			spec: loadbefore.Spec{Commands: []string{" "}},
			want: `skill "integration-tests" load_before: empty load_before command`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			idx := &knowledge.Index{Skills: []knowledge.Skill{
				{ID: "integration-tests", LoadBefore: testCase.spec},
			}}
			assertProblem(t, LoadBefore(idx), testCase.want)
		})
	}
}

func TestLoadBefore_EmbeddedTableIsValid(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load embedded knowledge: %v", err)
	}
	assertProblem(t, LoadBefore(idx), "")
}
