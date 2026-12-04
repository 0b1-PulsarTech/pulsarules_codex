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
	remindKey := row.remindKey(in, agent)
	verdict := eng.Markers.BlockOrRemind(agent, remindKey, span, calls)
	limit := max(row.Denies, 1)
	repeats := 0
	if verdict == marker.VerdictRemind {
		eng.Markers.SettleDenies(remindKey, limit)
	} else {
		repeats = eng.Markers.TakeDeny(remindKey, limit)
	}
	if _, seen := claims[key]; !seen && row.Group != "" {
		claims[key] = verdict == marker.VerdictRemind || repeats > 0
	}
	if repeats > 0 {
		return eng.sendDenial(row, in, setting, emission, repeats)
	}
	if verdict == marker.VerdictRemind {
		return eng.sendReminder(row, in)
	}
	return nil
}

func (eng *Engine[Input]) sendDenial(
	row Row[Input], in Input, setting hookcfg.Mode, emission Emission, repeats int,
) error {
	if row.Denial != nil {
		var err error
		if emission, err = row.Denial(in, repeats); err != nil {
			return err
		}
	}
	eng.send(row, Deny, setting, emission.Text)
	if row.Denied != nil && setting != hookcfg.ModeNudge {
		row.Denied(in)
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
