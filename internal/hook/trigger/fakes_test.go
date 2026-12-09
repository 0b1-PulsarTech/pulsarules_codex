package trigger

import (
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type fakePayload struct {
	tool  string
	agent string
	file  string
	text  string
}

func (in fakePayload) Agent() string { return in.agent }

type fakeMarkers struct {
	once     map[string]bool
	content  map[string]string
	session  map[string]bool
	turn     map[string]bool
	spans    map[string]time.Duration
	calls    map[string]int
	stamped  map[string]int
	denied   map[string]int
	cleanups int
	compacts int
	resets   int
}

func newFakeMarkers() *fakeMarkers {
	return &fakeMarkers{
		once: map[string]bool{}, content: map[string]string{},
		session: map[string]bool{}, turn: map[string]bool{},
		spans: map[string]time.Duration{}, calls: map[string]int{}, stamped: map[string]int{},
		denied: map[string]int{},
	}
}

func (marks *fakeMarkers) BumpCalls(agent string) { marks.calls[agent]++ }

func (marks *fakeMarkers) BlockOrRemind(
	agent, key string, span time.Duration, calls int,
) marker.Verdict {
	marks.spans[key] = span
	seen, claimed := marks.stamped[key]
	if !claimed {
		marks.stamped[key] = marks.calls[agent]
		return marker.VerdictBlock
	}
	if marks.calls[agent]-seen >= calls {
		marks.stamped[key] = marks.calls[agent]
		return marker.VerdictRemind
	}
	return marker.VerdictQuiet
}

func (marks *fakeMarkers) TakeDeny(key string, limit int) int {
	denied := marks.denied[key]
	if denied >= limit {
		return 0
	}
	marks.denied[key]++
	return limit - denied
}

func (marks *fakeMarkers) SettleDenies(key string, limit int) { marks.denied[key] = limit }

func (marks *fakeMarkers) claimOnce(scope, key string) bool {
	full := scope + ":" + key
	if marks.once[full] {
		return false
	}
	marks.once[full] = true
	return true
}

func (marks *fakeMarkers) OncePerSession(key string) bool { return marks.claimOnce("session", key) }

func (marks *fakeMarkers) OncePerTurn(key string) bool { return marks.claimOnce("turn", key) }

func (marks *fakeMarkers) FirstEmission(key, content string) bool {
	if prev, seen := marks.content[key]; seen && prev == content {
		return false
	}
	marks.content[key] = content
	return true
}

func (marks *fakeMarkers) SessionHas(name string) bool { return marks.session[name] }

func (marks *fakeMarkers) TurnHas(name string) bool { return marks.turn[name] }

func (marks *fakeMarkers) MarkSession(name string) { marks.session[name] = true }

func (marks *fakeMarkers) MarkTurn(name string) { marks.turn[name] = true }

func (marks *fakeMarkers) Cleanup() { marks.cleanups++ }

func (marks *fakeMarkers) Compact() { marks.compacts++ }

func (marks *fakeMarkers) ResetTurn() { marks.resets++ }

func (marks *fakeMarkers) SessionClaimed(key string) bool { return marks.once["session:"+key] }

func (marks *fakeMarkers) TurnClaimed(key string) bool { return marks.once["turn:"+key] }

func (marks *fakeMarkers) EmissionSeen(key, content string) bool {
	prev, seen := marks.content[key]
	return seen && prev == content
}

type countingFacts struct {
	calls *int
}

func (facts countingFacts) HasLanguage(language.ID) bool {
	*facts.calls++
	return true
}

func (facts countingFacts) MCPName(string) (string, bool) {
	*facts.calls++
	return "", true
}

func (facts countingFacts) HasMCP(string) bool {
	*facts.calls++
	return true
}

func (facts countingFacts) SkillInstalled(string) bool {
	*facts.calls++
	return true
}

func (facts countingFacts) Hooks() hookcfg.Entry {
	*facts.calls++
	return hookcfg.Entry{}
}

func (marks *fakeMarkers) OncePerWindow(key string, span time.Duration) bool {
	marks.spans[key] = span
	return marks.claimOnce("window", key)
}

func (marks *fakeMarkers) WindowClaimed(key string, _ time.Duration) bool {
	return marks.once["window:"+key]
}
