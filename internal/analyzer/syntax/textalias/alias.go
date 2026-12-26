package textalias

import "slices"

type binding[Node any] struct {
	value Node
	end   int
	hide  bool
}

type Scope[Node any] map[string][]binding[Node]

func (scope Scope[Node]) Assign(name string, value Node, end int) {
	scope[name] = append(scope[name], binding[Node]{value: value, end: end})
}

func (scope Scope[Node]) Hide(name string, end int) {
	scope[name] = append(scope[name], binding[Node]{end: end, hide: true})
}

type Stack[Node any] []Scope[Node]

func (stack Stack[Node]) Push() Stack[Node] { return append(slices.Clone(stack), Scope[Node]{}) }

func (stack Stack[Node]) Top() Scope[Node] { return stack[len(stack)-1] }

func (stack Stack[Node]) Bound(name string, at int) bool {
	_, _, found := stack.last(name, at)
	return found
}

func (stack Stack[Node]) Lookup(
	name string, at int,
) (Node, Stack[Node], bool) {
	last, outer, found := stack.last(name, at)
	return last.value, outer, found && !last.hide
}

func (stack Stack[Node]) last(
	name string, at int,
) (binding[Node], Stack[Node], bool) {
	var best binding[Node]
	var found bool
	for idx, scope := range slices.Backward(stack) {
		for _, item := range scope[name] {
			if item.end <= at && (!found || item.end >= best.end) {
				best, found = item, true
			}
		}
		if found {
			return best, stack[:idx+1], true
		}
	}
	return best, nil, false
}
