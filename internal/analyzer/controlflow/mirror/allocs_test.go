package mirror

import "testing"

const rows = 64

type totals struct {
	front, round []int
	label        string
	last         any
	first, again chan int
}

//go:noinline
func exitElse(flags []bool) int {
	found := totals{front: make([]int, 0, rows), round: make([]int, 0, rows)}
	for idx, isRound := range flags {
		if isRound {
			found.round = append(found.round, idx)
		} else {
			found.front = append(found.front, idx)
		}
	}
	return len(found.round) + len(found.front)
}

//go:noinline
func exitSuggested(flags []bool) int {
	found := totals{front: make([]int, 0, rows), round: make([]int, 0, rows)}
	for idx, isRound := range flags {
		if isRound {
			found.round = append(found.round, idx)
			continue
		}
		found.front = append(found.front, idx)
	}
	return len(found.round) + len(found.front)
}

//go:noinline
func localElse(flags []bool, label string) (size int) {
	for _, isSet := range flags {
		var name string
		if isSet {
			name = label
		} else {
			name = "none"
		}
		size += len(name)
	}
	return size
}

//go:noinline
func localSuggested(flags []bool, label string) (size int) {
	for _, isSet := range flags {
		name := "none"
		if isSet {
			name = label
		}
		size += len(name)
	}
	return size
}

//go:noinline
func textElse(found *totals, flags []bool) {
	for _, isSet := range flags {
		if isSet {
			found.label = "on"
		} else {
			found.label = "off"
		}
	}
}

//go:noinline
func textSuggested(found *totals, flags []bool) {
	for _, isSet := range flags {
		label := "off"
		if isSet {
			label = "on"
		}
		found.label = label
	}
}

//go:noinline
func boxedElse(found *totals, flags []bool) {
	for _, isSet := range flags {
		if isSet {
			found.last = "on"
		} else {
			found.last = "off"
		}
	}
}

//go:noinline
func boxedSuggested(found *totals, flags []bool) {
	for _, isSet := range flags {
		var label any = "off"
		if isSet {
			label = "on"
		}
		found.last = label
	}
}

//go:noinline
func itemElse(flags []bool) int {
	out := make([]string, 0, rows)
	for _, isSet := range flags {
		if isSet {
			out = append(out, "on")
		} else {
			out = append(out, "off")
		}
	}
	return len(out)
}

//go:noinline
func itemSuggested(flags []bool) int {
	out := make([]string, 0, rows)
	for _, isSet := range flags {
		item := "off"
		if isSet {
			item = "on"
		}
		out = append(out, item)
	}
	return len(out)
}

//go:noinline
func sendElse(found *totals, flags []bool) {
	for idx, isSet := range flags {
		if isSet {
			found.first <- idx
		} else {
			found.again <- idx
		}
		<-found.drained(isSet)
	}
}

//go:noinline
func sendSuggested(found *totals, flags []bool) {
	for idx, isSet := range flags {
		target := found.again
		if isSet {
			target = found.first
		}
		target <- idx
		<-found.drained(isSet)
	}
}

func (found *totals) drained(isFirst bool) chan int {
	if isFirst {
		return found.first
	}
	return found.again
}

//go:noinline
func truthElse(flags []bool) (kept int) {
	for idx := range flags {
		var isOdd bool
		if idx%2 == 1 {
			isOdd = true
		} else {
			isOdd = false
		}
		if isOdd {
			kept++
		}
	}
	return kept
}

//go:noinline
func truthSuggested(flags []bool) (kept int) {
	for idx := range flags {
		isOdd := idx%2 == 1
		if isOdd {
			kept++
		}
	}
	return kept
}

type form struct {
	name            string
	other, proposed func()
}

func forms(flags []bool) []form {
	found := &totals{first: make(chan int, 1), again: make(chan int, 1)}
	return []form{
		{
			name:     "exit",
			other:    func() { exitElse(flags) },
			proposed: func() { exitSuggested(flags) },
		},
		{
			name:     "a default in a local",
			other:    func() { localElse(flags, "set") },
			proposed: func() { localSuggested(flags, "set") },
		},
		{
			name:     "a local written once to a field",
			other:    func() { textElse(found, flags) },
			proposed: func() { textSuggested(found, flags) },
		},
		{
			name:     "a local written once to a field of any",
			other:    func() { boxedElse(found, flags) },
			proposed: func() { boxedSuggested(found, flags) },
		},
		{
			name:     "item",
			other:    func() { itemElse(flags) },
			proposed: func() { itemSuggested(flags) },
		},
		{
			name:     "channel",
			other:    func() { sendElse(found, flags) },
			proposed: func() { sendSuggested(found, flags) },
		},
		{
			name:     "condition",
			other:    func() { truthElse(flags) },
			proposed: func() { truthSuggested(flags) },
		},
	}
}

//nolint:paralleltest // testing.AllocsPerRun refuses to run in parallel
func TestAdvise_Allocations(t *testing.T) {
	flags := make([]bool, rows)
	for idx := range flags {
		flags[idx] = idx%3 == 0
	}
	for _, testCase := range forms(flags) {
		//nolint:paralleltest // testing.AllocsPerRun refuses to run in parallel
		t.Run(testCase.name, func(t *testing.T) {
			const runs = 100
			want := testing.AllocsPerRun(runs, testCase.other)
			if got := testing.AllocsPerRun(runs, testCase.proposed); got > want {
				t.Errorf("allocs = %v, want %v", got, want)
			}
		})
	}
}
