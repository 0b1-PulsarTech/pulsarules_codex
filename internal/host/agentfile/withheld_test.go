package agentfile

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
)

func TestResolved_Withheld(t *testing.T) {
	t.Parallel()

	const navigation = "agent-lsp-navigation"
	req := request(t)
	req.Languages = []string{"python"}
	reviewer, ok := req.Index.Subagent("reviewer")
	if !ok {
		t.Fatal("reviewer subagent missing from the embedded knowledge")
	}
	testCases := []struct {
		name     string
		host     subagent.Host
		withheld []string
		wantNav  bool
	}{
		{"claude preloads it when not withheld", subagent.HostClaude, nil, true},
		{"claude drops it when withheld", subagent.HostClaude, []string{navigation}, false},
		{"codex names it when not withheld", subagent.HostCodex, nil, true},
		{"codex drops it when withheld", subagent.HostCodex, []string{navigation}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			current := req
			current.Withheld = testCase.withheld
			got := resolved(current, testCase.host, reviewer)
			named := slices.Concat(got.PreloadSkills, got.LoadSkills)
			if slices.Contains(named, navigation) != testCase.wantNav {
				t.Errorf(
					"%s in %v = %v, want %v",
					navigation,
					named,
					!testCase.wantNav,
					testCase.wantNav,
				)
			}
		})
	}
}
