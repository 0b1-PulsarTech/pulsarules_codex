package mixedreceiver

import (
	"cmp"
	"slices"
)

func (list methods) mixedAt(rules []exception) (method, bool) {
	if list.repeats() {
		return method{}, false
	}
	var onPointer, onValue methods
	for _, item := range list {
		isExcepted := slices.ContainsFunc(rules, func(rule exception) bool {
			return rule.matches(item.fn)
		})
		switch {
		case isExcepted:
		case item.fn.PointerReceiver:
			onPointer = append(onPointer, item)
		default:
			onValue = append(onValue, item)
		}
	}
	if len(onPointer) == 0 || len(onValue) == 0 {
		return method{}, false
	}
	smaller, larger := onValue, onPointer
	if len(onPointer) < len(onValue) {
		smaller, larger = onPointer, onValue
	}
	if site, ok := smaller.firstChanged(); ok {
		return site, true
	}
	return larger.firstChanged()
}

func (list methods) repeats() bool {
	// A method declared twice comes from build-tag variants, which never compile together.
	seen := map[string]bool{}
	for _, item := range list {
		if seen[item.fn.Name] {
			return true
		}
		seen[item.fn.Name] = true
	}
	return false
}

func (list methods) firstChanged() (method, bool) {
	changed := slices.DeleteFunc(slices.Clone(list), func(item method) bool {
		return !item.isChanged
	})
	if len(changed) == 0 {
		return method{}, false
	}
	return slices.MinFunc(changed, func(left, right method) int {
		return cmp.Or(cmp.Compare(left.file, right.file), cmp.Compare(left.fn.Line, right.fn.Line))
	}), true
}
