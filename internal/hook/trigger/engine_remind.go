package trigger

import (
	"cmp"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
)

func (eng *Engine[Input]) emitRemind(
	row Row[Input], in Input, setting hookcfg.Mode, claims map[string]bool,
) error {
	key := row.claimKey()
	if won, seen := claims[key]; seen && row.Group != "" && !won {
		return nil
	}
	emission, err := row.Produce(in)
	if err != nil || emission.Text == "" {
		return err
	}
	agent := AgentKey(in.Agent())
	var standard hookcfg.Steering
	span, calls := cmp.Or(row.Window, standard.Span()), cmp.Or(row.Calls, standard.Calls())
	verdict := eng.Markers.BlockOrRemind(agent, row.remindKey(in, agent), span, calls)
	if _, seen := claims[key]; !seen && row.Group != "" {
		claims[key] = verdict != marker.VerdictQuiet
	}
	switch verdict {
	case marker.VerdictBlock:
		eng.send(row, Deny, setting, emission.Text)
		if row.Denied != nil && setting != hookcfg.ModeNudge {
			row.Denied(in)
		}
	case marker.VerdictRemind:
		return eng.sendReminder(row, in)
	case marker.VerdictQuiet:
	}
	return nil
}

func (eng *Engine[Input]) sendReminder(row Row[Input], in Input) error {
	if row.Remind == nil {
		return nil
	}
	reminder, err := row.Remind(in)
	if err != nil || reminder.Text == "" {
		return err
	}
	eng.Sink.Add(row.Event, reminder.Text)
	return nil
}

func (row Row[Input]) remindKey(in Input, agent string) string {
	const hashChars = 32
	key := row.claimKey() + "-agent-" + agent
	if row.Requires.Language != "" {
		key += "-" + string(row.Requires.Language)
	}
	if row.Key != nil {
		key += "-" + digest(row.Key(in), hashChars)
	}
	return key
}
