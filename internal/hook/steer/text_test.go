package steer

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/searchintent"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

func textSteerer(t *testing.T, id language.ID, server string) *Steerer {
	t.Helper()
	_, assets, err := knowledge.Load("")
	if err != nil {
		t.Fatal(err)
	}
	env := insideEnv{fakeEnv{
		languages: map[language.ID]bool{id: true},
		servers:   map[string]string{server: server},
		cfg:       hookcfg.PreSearch{Mode: hookcfg.ModeDeny},
	}}
	return New(Deps{Env: env, Templates: templates.New(assets)})
}

func TestText_EveryKindLeadsWithTheLoadLine(t *testing.T) {
	t.Parallel()

	steerer := textSteerer(t, language.Go, "gopls")
	request := searchintent.Request{Tool: "Grep", Pattern: "HandlerSet", Type: "go"}
	dec, ok := steerer.Decide(request, "")
	if !ok {
		t.Fatal("Decide found no steering")
	}
	deny, denyErr := steerer.Deny(dec, 1)
	remind, remindErr := steerer.Remind(dec)
	nudge, nudgeErr := steerer.Nudge(dec)
	if denyErr != nil || remindErr != nil || nudgeErr != nil {
		t.Fatalf("render errors: %v %v %v", denyErr, remindErr, nudgeErr)
	}
	const load = "First run ToolSearch `select:mcp__gopls__go_search,mcp__gopls__go_symbol_references`."
	for name, text := range map[string]string{"deny": deny, "remind": remind, "nudge": nudge} {
		if !strings.HasPrefix(text, load) {
			t.Errorf("%s does not lead with the load line: %s", name, text)
		}
	}
	assertText(t, deny, []string{`{"query":"pkg.HandlerSet"}`}, nil)
}

func TestText_DartLoadsTheRootsToolAndSaysWhy(t *testing.T) {
	t.Parallel()

	steerer := textSteerer(t, language.Dart, "dart")
	request := searchintent.Request{Tool: "Grep", Pattern: "HandlerSet", Type: "dart"}
	dec, ok := steerer.Decide(request, "")
	if !ok {
		t.Fatal("Decide found no steering")
	}
	text, err := steerer.Nudge(dec)
	if err != nil {
		t.Fatal(err)
	}
	assertText(t, text, []string{
		"mcp__dart__analyze_files,mcp__dart__roots`",
		"answer 'No roots set' until a root is registered",
		"mcp__dart__roots {command: add, uris: [file:///abs/project]}",
	}, nil)
}
