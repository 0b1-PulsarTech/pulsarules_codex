package failures

import "slices"

type binding struct {
	use             EarlyUse
	values          []string
	aliases         map[string]int
	depth           int
	condition       int
	isUsed          bool
	isErrorRead     bool
	isDropped       bool
	first           *Use
	firstName       string
	incomingAliases map[string]int
}

func (held *binding) position(name string) (int, bool) {
	// A blank name holds nothing, so no read of it reaches a pair.
	if name == "" || name == "_" {
		return 0, false
	}
	if at := slices.Index(held.values, name); at >= 0 {
		return at, true
	}
	at, isAlias := held.aliases[name]
	return at, isAlias
}

type Tracker struct {
	facts      []EarlyUse
	open       []*binding
	bound      []*binding
	writes     []string
	depth      int
	condition  int
	conditions int
}

func (track *Tracker) Facts() []EarlyUse { return track.facts }

func (track *Tracker) Open() { track.depth++ }

func (track *Tracker) Close() {
	track.release(func(held *binding) bool { return held.depth >= track.depth })
	track.depth--
}

func (track *Tracker) Bind(use EarlyUse, values []string) {
	track.bound = append(track.bound, &binding{use: use, values: slices.Clone(values)})
}

func (track *Tracker) ReadValue(name string, use Use) {
	for _, held := range track.open {
		at, isHeld := held.position(name)
		switch {
		case !isHeld:
		case use.Alias != "":
			if held.incomingAliases == nil {
				held.incomingAliases = map[string]int{}
			}
			held.incomingAliases[use.Alias] = at
		case held.first == nil:
			held.first, held.firstName = &use, name
		}
	}
}

func (track *Tracker) ReadError(name string) {
	for _, held := range track.open {
		held.isErrorRead = held.isErrorRead || held.use.Error == name
	}
}

func (track *Tracker) Write(name string) { track.writes = append(track.writes, name) }

func (track *Tracker) Drop(name string) {
	for _, held := range track.open {
		_, isHeld := held.position(name)
		held.isDropped = held.isDropped || isHeld || held.use.Error == name
	}
}

func (track *Tracker) Condition(read func()) {
	if track.condition != 0 {
		read()
		return
	}
	track.conditions++
	track.condition = track.conditions
	read()
	track.condition = 0
}

func (track *Tracker) EndStatement() {
	track.release(track.settle)
	for _, held := range track.bound {
		held.depth = track.depth
		track.open = append(track.open, held)
	}
	track.bound, track.writes = nil, nil
}

func (track *Tracker) release(isOver func(held *binding) bool) {
	track.open = slices.DeleteFunc(track.open, func(held *binding) bool {
		if !isOver(held) {
			return false
		}
		if held.isUsed {
			track.facts = append(track.facts, held.use)
		}
		return true
	})
}

func (track *Tracker) settle(held *binding) bool {
	if held.isErrorRead {
		// A simple test of the value shares the condition that checks the error.
		if held.condition != 0 && held.condition == track.condition && held.use.Kind == UseOther {
			held.isUsed = false
		}
		return true
	}
	if held.isDropped {
		return true
	}
	track.promote(held)
	if slices.Contains(track.writes, held.use.Error) {
		return true
	}
	for name := range held.aliases {
		if slices.Contains(track.writes, name) {
			delete(held.aliases, name)
		}
	}
	isRewritten := slices.ContainsFunc(track.writes, func(name string) bool {
		return name != "_" && slices.Contains(held.values, name)
	})
	for name, at := range held.incomingAliases {
		if held.aliases == nil {
			held.aliases = map[string]int{}
		}
		held.aliases[name] = at
	}
	held.incomingAliases = nil
	return isRewritten
}

func (track *Tracker) promote(held *binding) {
	if held.first == nil || held.isUsed {
		held.first = nil
		return
	}
	position, _ := held.position(held.firstName)
	held.isUsed, held.condition = true, track.condition
	held.use.Line, held.use.Value, held.use.Position = held.first.Line, held.firstName, position
	held.use.Kind, held.use.Given = held.first.Kind, held.first.Given
	held.use.Field = held.first.Field
	held.first = nil
}

func (track *Tracker) IsIdle() bool { return len(track.open) == 0 }
