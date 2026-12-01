package hook

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type skillCountingFacts struct {
	lookups map[string]int
}

func (facts skillCountingFacts) HasLanguage(language.ID) bool { return true }

func (facts skillCountingFacts) MCPName(string) (string, bool) { return "", false }

func (facts skillCountingFacts) HasMCP(string) bool { return false }

func (facts skillCountingFacts) Hooks() hookcfg.Entry { return hookcfg.Entry{} }

func (facts skillCountingFacts) SkillInstalled(id string) bool {
	facts.lookups[id]++
	return true
}

func TestDispatchPostEdit_LooksEachSkillUpOnce(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	disp, _ := dispatchCapture(Deps{Index: idx, SkillsDir: t.TempDir()})
	facts := skillCountingFacts{lookups: map[string]int{}}
	disp.facts = facts
	const filePath = "pkg/foo.go"
	wantSkills := disp.router.SkillsForFile(filePath)
	if len(wantSkills) == 0 {
		t.Fatal("the fixture file routes to no skill")
	}

	_ = disp.Dispatch("post-edit", postEditPayload(t, filePath, uniqueSessionID(t)))

	for _, id := range wantSkills {
		if facts.lookups[id] != 1 {
			t.Errorf("lookups of %q = %d, want 1", id, facts.lookups[id])
		}
	}
}
