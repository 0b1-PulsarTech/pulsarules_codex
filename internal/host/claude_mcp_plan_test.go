package host

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
)

func TestWarnMCPPlan_BelowFloorHasItsOwnWording(t *testing.T) {
	t.Parallel()

	plan := mcpserver.Plan{
		Skipped: []string{"agent-lsp"},
		Findings: []mcpserver.Finding{
			{
				Name:    "agent-lsp",
				Status:  mcpserver.StatusBelowFloor,
				Have:    "v0.17.0",
				Version: "v0.24.7",
				Pin: mcpserver.Pinned{
					Floor:   "v0.24.0",
					Install: "go install example.test/agent-lsp",
				},
			},
		},
	}
	var report Report
	warnMCPPlan(plan, &report)

	if len(report.Warnings) != 1 {
		t.Fatalf("warnings = %q, want exactly one", report.Warnings)
	}
	if !strings.Contains(report.Warnings[0], "is below v0.24.0") ||
		strings.Contains(report.Warnings[0], "not on PATH") {
		t.Errorf("warning = %q, want the below-floor wording", report.Warnings[0])
	}
}
