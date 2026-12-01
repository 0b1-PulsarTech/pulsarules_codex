package agentfile

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
)

func TestResolved(t *testing.T) {
	t.Parallel()

	req := request(t)
	implementer, ok := req.Index.Subagent("implementer")
	if !ok {
		t.Fatal("implementer subagent missing from the embedded knowledge")
	}
	reviewer, ok := req.Index.Subagent("reviewer")
	if !ok {
		t.Fatal("reviewer subagent missing from the embedded knowledge")
	}
	notGopls := func(id string) bool { return id != "gopls-navigation" }
	testCases := []struct {
		name          string
		host          subagent.Host
		id            string
		languages     []string
		installed     func(string) bool
		wantPreload   []string
		wantLoadExtra []string
	}{
		{
			name: "go writer on claude", host: subagent.HostClaude, id: "implementer",
			languages:   []string{"go"},
			wantPreload: []string{"verification-before-done", "gopls-navigation", "go-style"},
		},
		{
			name: "dart writer on claude", host: subagent.HostClaude, id: "implementer",
			languages:   []string{"dart"},
			wantPreload: []string{"verification-before-done", "dart-navigation", "dart-style"},
		},
		{
			name: "go reader on claude", host: subagent.HostClaude, id: "reviewer",
			languages: []string{"go"}, wantPreload: []string{"gopls-navigation"},
		},
		{
			name: "missing navigation skill is not preloaded", host: subagent.HostClaude,
			id: "implementer", languages: []string{"go"}, installed: notGopls,
			wantPreload: []string{"verification-before-done", "go-style"},
		},
		{
			name: "codex names the extras in the load line", host: subagent.HostCodex,
			id: "implementer", languages: []string{"go"},
			wantPreload:   []string{"verification-before-done"},
			wantLoadExtra: []string{"gopls-navigation", "go-style"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			agent := implementer
			if testCase.id == "reviewer" {
				agent = reviewer
			}
			current := req
			current.Languages = testCase.languages
			current.Installed = testCase.installed
			got := resolved(current, testCase.host, agent)
			if !slices.Equal(got.PreloadSkills, testCase.wantPreload) {
				t.Errorf("PreloadSkills = %v, want %v", got.PreloadSkills, testCase.wantPreload)
			}
			for _, id := range testCase.wantLoadExtra {
				if !slices.Contains(got.LoadSkills, id) {
					t.Errorf("LoadSkills = %v, want it to hold %q", got.LoadSkills, id)
				}
			}
		})
	}
}
