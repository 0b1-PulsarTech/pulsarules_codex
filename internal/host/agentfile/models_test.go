package agentfile

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk/disktest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestInstall_TierModels(t *testing.T) {
	t.Parallel()

	allTiers := subagent.TierModels{
		knowledge.TierFast:     "acme-x",
		knowledge.TierStandard: "acme-x",
		knowledge.TierDeep:     "acme-x",
	}
	testCases := []struct {
		name      string
		host      subagent.Host
		file      string
		models    subagent.Models
		wantModel bool
	}{
		{"claude default", subagent.HostClaude, "scout.md", nil, false},
		{
			"claude configured", subagent.HostClaude, "scout.md",
			subagent.Models{subagent.HostClaude: allTiers},
			true,
		},
		{
			"claude ignores another host", subagent.HostClaude, "scout.md",
			subagent.Models{subagent.HostAntigravity: allTiers},
			false,
		},
		{
			"antigravity configured", subagent.HostAntigravity, "scout.md",
			subagent.Models{subagent.HostAntigravity: allTiers},
			true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			req := request(t, "scout")
			req.Models = testCase.models
			dir := filepath.Join(t.TempDir(), "agents")
			var rep report.Report
			if err := Install(req, Dest{testCase.host, dir}, &rep); err != nil {
				t.Fatalf("Install: %v", err)
			}
			body := disktest.ReadFile(t, filepath.Join(dir, testCase.file))
			got := strings.Contains(body, "model: acme-x")
			if got != testCase.wantModel {
				t.Errorf("model: acme-x present = %v, want %v", got, testCase.wantModel)
			}
		})
	}
}
