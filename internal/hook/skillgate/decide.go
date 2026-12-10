package skillgate

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/asynccheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
)

func (gate Gate) events() eventlog.Log {
	return eventlog.Log{Dir: gate.Store.Dir}
}

func (gate Gate) Denied(call Call, need Need) error {
	return gate.events().Append(call.Session, call.AgentID, eventlog.Event{
		Kind: eventlog.KindDeny, Language: need.Language, Skill: need.Skill,
		Reason: string(need.Cause),
	})
}

func heldNeeds(state State, paths []string) []Need {
	const gateLabel = "pulsarules skill gate: "
	var needs []Need
	for _, rel := range paths {
		lang := languageOf(rel)
		if held, ok := state.Pending[lang]; ok {
			needs = append(needs, Need{
				Skill: held.Skill, Cause: CauseEscalation, Language: lang,
				Reason: fmt.Sprintf(
					"%sgovernance found this in your %s changes: %q. Load the %s skill with "+
						"the Skill tool before the next %s write; it goes through once it is "+
						"loaded.", gateLabel, lang, held.Quote, held.Skill, lang),
			})
		}
	}
	return needs
}

func (gate Gate) refresh(call Call) State {
	state := gate.Store.Load(call.Session, call.AgentID)
	changed := false
	for _, rel := range writtenPaths(call) {
		lang := languageOf(rel)
		if lang == "" {
			continue
		}
		before := len(state.Pending)
		state = gate.escalate(call, state, lang, review.Findings{})
		changed = changed || len(state.Pending) != before
	}
	if changed {
		_ = gate.Store.Save(call.Session, call.AgentID, state)
	}
	return state
}

func (gate Gate) escalate(call Call, state State, lang string, found review.Findings) State {
	if _, held := state.Pending[lang]; held {
		return state
	}
	skill := gate.findingSkill(found.Text, lang)
	if skill == "" || slices.Contains(state.Loaded, skill) || gate.preloaded(call, skill) {
		return state
	}
	history := gate.events().Read(call.Session, call.AgentID)
	counts := eventlog.Count(history, lang)
	why := gate.trigger(counts)
	switch {
	case why == "":
	case counts.Findings > 0:
		if state.Pending == nil {
			state.Pending = map[string]Escalation{}
		}
		state.Pending[lang] = Escalation{Skill: skill, Quote: quote(found.Text, history, lang, why)}
	case found.TimedOut:
		state = gate.startCheck(call, state, lang, skill, counts.Edits)
	}
	return state
}

func (gate Gate) preloaded(call Call, skill string) bool {
	for _, name := range gate.Agents.Preloaded(call.AgentID, call.AgentType) {
		if bareSkill(name) == skill {
			return true
		}
	}
	return false
}

func (gate Gate) trigger(counts eventlog.Counts) string {
	if rule, times := counts.Repeated(); rule != "" {
		return fmt.Sprintf("%d findings of the same rule, %s", times, rule)
	}
	if counts.Edits >= gate.Config.EditsOrDefault() {
		return fmt.Sprintf("%d edits", counts.Edits)
	}
	if counts.Lines >= gate.Config.LinesOrDefault() {
		return fmt.Sprintf("%d changed lines", counts.Lines)
	}
	return ""
}

func quote(text string, history []eventlog.Event, lang, why string) string {
	if first := firstFinding(text); first != "" {
		return first
	}
	for _, event := range slices.Backward(history) {
		if event.Kind == eventlog.KindFinding && event.Language == lang {
			return event.Rule + ": " + why
		}
	}
	return why
}

func (gate Gate) startCheck(call Call, state State, lang, skill string, edits int) State {
	checked, done := state.Checked[lang]
	if gate.Spawn == nil || done && edits-checked < gate.Config.EditsOrDefault() {
		return state
	}
	job := asynccheck.Job{
		Session: call.Session, Agent: call.AgentID, Language: lang, Skill: skill,
		ProjectDir: call.ProjectDir, Files: state.Touched[lang],
	}
	if gate.Spawn(job) != nil {
		return state
	}
	if state.Checked == nil {
		state.Checked = map[string]int{}
	}
	state.Checked[lang] = edits
	return state
}
