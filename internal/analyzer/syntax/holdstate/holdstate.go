package holdstate

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type State struct {
	uses, given []string
	isDropped   bool
}

func Of[Key comparable](states map[Key]*State, key Key) *State {
	state, found := states[key]
	if !found {
		state = &State{}
		states[key] = state
	}
	return state
}

func (state *State) Use(name string) { state.uses = appendNew(state.uses, name) }

func (state *State) Take(name string) {
	// A method value carries the handle away, so it never reads as the plain call.
	state.Use(name + "@value")
}

func (state *State) Give(path string) {
	// A callee with no name cannot be judged, so the hold goes with it.
	if path == "" {
		state.Drop()
		return
	}
	state.given = appendNew(state.given, path)
}

func (state *State) Drop() { state.isDropped = true }

func (state *State) Fill(hold syntax.Hold) (syntax.Hold, bool) {
	hold.Uses, hold.Given = state.uses, state.given
	return hold, !state.isDropped
}

func appendNew(list []string, item string) []string {
	if slices.Contains(list, item) {
		return list
	}
	return append(list, item)
}
