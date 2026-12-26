package textalias

import "slices"

type Span struct{ From, To int }

type entry[Node any] struct {
	value  Node
	within Span
	hide   bool
}

type Scope[Node any] struct {
	entries map[string][]entry[Node]
	active  map[string]bool
}

func (scope *Scope[Node]) Assign(name string, value Node, within Span) {
	scope.add(name, entry[Node]{value: value, within: within})
}

func (scope *Scope[Node]) Hide(name string, within Span) {
	scope.add(name, entry[Node]{within: within, hide: true})
}

func (scope *Scope[Node]) add(name string, item entry[Node]) {
	if scope.entries == nil {
		scope.entries = map[string][]entry[Node]{}
	}
	scope.entries[name] = append(scope.entries[name], item)
}

type Stack[Node any] []*Scope[Node]

func (stack Stack[Node]) Source(
	name string, at int, read func(value Node, outer Stack[Node]) (string, bool),
) (string, bool) {
	for idx, scope := range slices.Backward(stack) {
		if scope == nil {
			continue
		}
		if scope.hiddenAt(name, at) {
			return "", false
		}
		assigned, found := scope.assignedAt(name, at)
		if !found {
			continue
		}
		return scope.resolve(name, assigned.value, stack[:idx+1], read)
	}
	return "", false
}

func (scope *Scope[Node]) resolve(
	name string, value Node, outer Stack[Node],
	read func(value Node, outer Stack[Node]) (string, bool),
) (string, bool) {
	if scope.active == nil {
		scope.active = map[string]bool{}
	}
	if scope.active[name] {
		return "", false
	}
	scope.active[name] = true
	defer delete(scope.active, name)
	return read(value, outer)
}

func (scope *Scope[Node]) hiddenAt(name string, at int) bool {
	for _, item := range scope.entries[name] {
		if item.hide && spanActive(item.within, at) {
			return true
		}
	}
	return false
}

func (scope *Scope[Node]) assignedAt(name string, at int) (entry[Node], bool) {
	var best entry[Node]
	found := false
	for _, item := range scope.entries[name] {
		if item.hide || !before(item.within, at) {
			continue
		}
		if !found || item.within.From >= best.within.From {
			best, found = item, true
		}
	}
	return best, found
}

func spanActive(span Span, at int) bool {
	if span.From == 0 && span.To == 0 {
		return true
	}
	return span.From <= at && at < span.To
}

func before(span Span, at int) bool {
	if span.From == 0 && span.To == 0 {
		return true
	}
	return span.To <= at
}

func (stack Stack[Node]) Hidden(name string, at int) bool {
	return stack.HiddenFrom(name, at, 0)
}

func (stack Stack[Node]) HiddenFrom(name string, at int, from int) bool {
	if from < 0 {
		from = 0
	}
	for idx, scope := range slices.Backward(stack) {
		if idx < from {
			break
		}
		if scope != nil && scope.hiddenAt(name, at) {
			return true
		}
	}
	return false
}

func (stack Stack[Node]) Bound(name string, at int) bool {
	for _, scope := range slices.Backward(stack) {
		if scope == nil {
			continue
		}
		if scope.hiddenAt(name, at) {
			return true
		}
		if _, found := scope.assignedAt(name, at); found {
			return true
		}
	}
	return false
}
