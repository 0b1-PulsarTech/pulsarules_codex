package trigger

import (
	"errors"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
)

type Sink interface {
	Add(event, text string)
	Deny(event, reason string)
	Warn(text string)
}

type Engine[Input Payload] struct {
	Rows    []Row[Input]
	Facts   Facts
	Markers Markers
	Sink    Sink
	Env     Env
	Modes   map[string]hookcfg.Mode
}

func (eng *Engine[Input]) Run(mode string, payloads []Input) error {
	var errs []error
	for _, in := range payloads {
		claims := map[string]bool{}
		for _, row := range eng.Rows {
			if row.Mode != "" && row.Mode != mode {
				continue
			}
			errs = append(errs, eng.fire(row, in, claims))
		}
	}
	return errors.Join(errs...)
}

func (eng *Engine[Input]) fire(row Row[Input], in Input, claims map[string]bool) error {
	setting := eng.Modes[row.ID]
	if setting == hookcfg.ModeOff || (row.Match != nil && !row.Match(in)) {
		return nil
	}
	cl := claimer[Input]{markers: eng.Markers}
	if _, seen := claims[row.claimKey()]; !seen && cl.taken(row, in) {
		return nil
	}
	if !eng.satisfied(row.Requires) {
		return nil
	}
	switch row.Action {
	case Mark:
		if eng.admit(cl, row, in, "", claims) {
			eng.mark(row.Mark)
		}
	case Cleanup, Compact, ResetTurn:
		if eng.admit(cl, row, in, "", claims) {
			eng.clear(row.Action)
		}
	case Count:
		eng.Markers.BumpCalls(AgentKey(in.Agent()))
	default:
		return eng.emit(cl, row, in, claims, setting)
	}
	return nil
}

func (eng *Engine[Input]) clear(action Action) {
	switch action {
	case Cleanup:
		eng.Markers.Cleanup()
	case Compact:
		eng.Markers.Compact()
	case ResetTurn:
		eng.Markers.ResetTurn()
	}
}

func (eng *Engine[Input]) admit(
	cl claimer[Input], row Row[Input], in Input, content string, claims map[string]bool,
) bool {
	key := row.claimKey()
	if won, seen := claims[key]; seen && row.Group != "" {
		return won
	}
	won := cl.claim(row, in, content)
	claims[key] = won
	return won
}

func (eng *Engine[Input]) mark(marker Marker) {
	if marker.Session {
		eng.Markers.MarkSession(marker.Name)
		return
	}
	eng.Markers.MarkTurn(marker.Name)
}

func (eng *Engine[Input]) emit(
	cl claimer[Input], row Row[Input], in Input, claims map[string]bool, setting hookcfg.Mode,
) error {
	if row.Frequency == BlockThenRemind {
		return eng.emitRemind(row, in, setting, claims)
	}
	if won, seen := claims[row.claimKey()]; seen && row.Group != "" && !won {
		return nil
	}
	emission, err := row.Produce(in)
	if err != nil || emission.Text == "" {
		return err
	}
	content := emission.Key
	if content == "" {
		content = emission.Text
	}
	if !eng.admit(cl, row, in, content, claims) {
		return nil
	}
	action := row.Action
	if emission.Block {
		action = Deny
	}
	eng.send(row, action, setting, emission.Text)
	return nil
}

func (eng *Engine[Input]) send(row Row[Input], action Action, setting hookcfg.Mode, text string) {
	if action == Deny && setting == hookcfg.ModeNudge {
		action = Context
	}
	switch action {
	case Deny:
		eng.Sink.Deny(row.Event, text)
	case Warn:
		eng.Sink.Warn(text)
	default:
		eng.Sink.Add(row.Event, text)
	}
}
