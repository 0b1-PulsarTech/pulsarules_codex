package trackerrows

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/tracker"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
)

type Family struct {
	Server  string
	Project string
}

type CoordinatorSpec[Input trigger.Payload] struct {
	Spec[Input]
	Servers []string
	Command func(Input) string
	Input   func(Input) []byte
}

func FindFamily(base string, servers []string) (Family, bool) {
	var members []Family
	for _, name := range slices.Sorted(slices.Values(servers)) {
		key, isMember := strings.CutPrefix(name, base+"-")
		if isMember && hookcfg.ValidProject(key) && trackername.ValidServer(name) {
			members = append(members, Family{Server: name, Project: key})
		}
	}
	switch {
	case len(members) == 1:
		return members[0], true
	case slices.Contains(servers, base):
		return Family{Server: base}, true
	case len(members) > 1:
		return Family{Server: members[0].Server}, true
	default:
		return Family{}, false
	}
}

func Coordinator[Input trigger.Payload](
	bookkeeping []trigger.Row[Input],
	spec CoordinatorSpec[Input],
) []trigger.Row[Input] {
	family, found := FindFamily(spec.Server, spec.Servers)
	if !found {
		return bookkeeping
	}
	spec.Server = family.Server
	spec.Dir = "" // a coordinator directory is named after the bot, never the tracker project
	spec.Sync.Project = cmp.Or(spec.Sync.Project, family.Project)
	tracked := slices.DeleteFunc(Rows(spec.Spec), func(row trigger.Row[Input]) bool {
		return row.ID == "tracker-stop"
	})
	return slices.Concat(bookkeeping, tracked, spec.coordinatorRows())
}

func (spec CoordinatorSpec[Input]) coordinatorRows() []trigger.Row[Input] {
	const touched, recorded = "tracker-touched", "decision-recorded"
	requires := trigger.Requires{MCPName: spec.Server}
	return []trigger.Row[Input]{
		{
			ID: "tracker-start", Event: "SessionStart", Mode: "session-start",
			Requires: requires, Frequency: trigger.OncePerSession,
			Produce: spec.asset("hooks/tracker-start.txt"),
		},
		{
			ID: "tracker-ask-bash", Event: "PreToolUse", Mode: "pre-search", Group: "tracker-ask",
			Requires: requires, Frequency: trigger.OncePerSession,
			Produce: spec.asset("hooks/tracker-ask.txt"),
			Match:   func(in Input) bool { return tracker.IsOwnerAsk(spec.Command(in)) },
		},
		{
			ID: "owner-write", Event: "PreToolUse", Mode: "pre-search", Requires: requires,
			Action: trigger.Mark, Mark: trigger.Marker{Name: touched},
			Match: func(in Input) bool { return tracker.IsOwnerWrite(spec.Command(in)) },
		},
		{
			ID: "tracker-touched", Event: "PostToolUse", Mode: "post-tracker", Requires: requires,
			Action: trigger.Mark, Mark: trigger.Marker{Name: touched},
		},
		{
			ID: "decision-recorded", Event: "PostToolUse", Mode: "post-tracker", Requires: requires,
			Action: trigger.Mark, Mark: trigger.Marker{Name: recorded}, Match: spec.recordsDecision,
		},
		{
			ID: "tracker-decision", Event: "Stop", Mode: "stop",
			Requires: trigger.Requires{
				NotDialect: dialect.Codex,
				MCPName:    spec.Server,
				TurnHas:    touched,
				TurnLacks:  recorded,
			},
			Frequency: trigger.OncePerTurn, Produce: spec.asset("hooks/tracker-decision.txt"),
			Match: func(in Input) bool { return !spec.Held(in) },
		},
	}
}

func (spec CoordinatorSpec[Input]) recordsDecision(in Input) bool {
	var input struct {
		Kind string `json:"kind"`
	}
	if !strings.HasSuffix(spec.Tool(in), "add_comment") ||
		json.Unmarshal(spec.Input(in), &input) != nil {
		return false
	}
	return input.Kind == "decision"
}
