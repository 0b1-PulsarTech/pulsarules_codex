package steerrows

import (
	"strings"
	"testing"
)

type testPayload struct{}

func (testPayload) Agent() string { return "" }

func TestCheckRows_CapabilityMatcherIsNotFixedToTheInstallName(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		tool      string
		wantMatch bool
	}{
		{"the standard server name", "mcp__agent-lsp__get_diagnostics", true},
		{"a hand-renamed server", "mcp__acme-lsp__get_diagnostics", true},
		{"a built-in tool", "Edit", false},
	}
	rows := Spec[testPayload]{Server: "agent-lsp"}.checkRows()
	var matcher string
	for _, row := range rows {
		if row.ID == "capability-deny" {
			matcher = row.Tools.Claude
		}
	}
	prefix, isPrefixMatcher := strings.CutSuffix(matcher, ".*")
	if !isPrefixMatcher {
		t.Fatalf("capability-deny matcher = %q, want a prefix pattern ending in .*", matcher)
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := strings.HasPrefix(testCase.tool, prefix); got != testCase.wantMatch {
				t.Errorf(
					"matcher %q on %q = %v, want %v",
					matcher,
					testCase.tool,
					got,
					testCase.wantMatch,
				)
			}
		})
	}
}
