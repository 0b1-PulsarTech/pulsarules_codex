package agentcheck

import (
	"bytes"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestRenderedAgents_KeepHeadroomAndStayHostNeutral(t *testing.T) {
	t.Parallel()

	const headroom = 400
	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatal(err)
	}
	rnd := fixtureRenderer(t)
	for _, agent := range idx.Subagents {
		body, renderErr := rnd.RenderSubagent(idx, agent)
		if renderErr != nil {
			continue
		}
		for _, host := range subagent.Hosts() {
			file, hostErr := subagent.Render(host, agent, body)
			if hostErr != nil {
				t.Fatalf("%s for %s: %v", agent.ID, host, hostErr)
			}
			if len(file.Body) > 24*kib-headroom {
				t.Errorf("%s for %s renders %d bytes, under %d bytes of headroom",
					agent.ID, host, len(file.Body), headroom)
			}
			if host != subagent.HostClaude && bytes.Contains(file.Body, []byte("ToolSearch")) {
				t.Errorf("%s for %s names ToolSearch, which that host lacks", agent.ID, host)
			}
		}
	}
}
