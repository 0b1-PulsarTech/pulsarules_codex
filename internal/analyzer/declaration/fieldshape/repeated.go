package fieldshape

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type kind int

const (
	kindWhole kind = iota
	kindPrefixWhole
	kindPrefixPrefix
)

type pair struct {
	left, right part
	shared      map[string]bool
	kind        kind
}

func ruleC(units []unit, cfg settings, judge mirror.Judge) []pair {
	byModule := map[string][]part{}
	interfaces := map[string]map[string]bool{}
	var modules []string
	for idx := range units {
		key := units[idx].module
		if byModule[key] == nil {
			modules = append(modules, key)
			interfaces[key] = map[string]bool{}
		}
		if units[idx].kind == syntax.ShapeInterface {
			interfaces[key][units[idx].name] = true
		}
		byModule[key] = append(byModule[key], partsOf(&units[idx], cfg.ignorePrefixes)...)
	}
	pairs := make([]pair, 0, len(units))
	for _, key := range modules {
		pairs = append(pairs, matchModule(byModule[key], cfg, interfaces[key], judge)...)
	}
	return pairs
}

func matchModule(
	parts []part, cfg settings, interfaces map[string]bool, judge mirror.Judge,
) []pair {
	const postingCap = 300
	posting := map[string][]int{}
	for idx, item := range parts {
		for name, typ := range item.items {
			posting[name+"|"+typ] = append(posting[name+"|"+typ], idx)
		}
	}
	counts := map[[2]int]int{}
	for _, ids := range posting {
		if len(ids) > postingCap {
			continue
		}
		for pos, first := range ids {
			for _, second := range ids[pos+1:] {
				if parts[first].owner != parts[second].owner {
					counts[[2]int{first, second}]++
				}
			}
		}
	}
	best := map[[2]*unit]pair{}
	for ids, shared := range counts {
		found, accepted := classify(parts[ids[0]], parts[ids[1]], shared, cfg)
		if !accepted || references(found.left.owner, found.right.owner) ||
			found.excluded(cfg, interfaces, judge) {
			continue
		}
		key := [2]*unit{found.left.owner, found.right.owner}
		if previous, seen := best[key]; !seen || outranks(found, previous) {
			best[key] = found
		}
	}
	pairs := make([]pair, 0, len(best))
	for _, found := range best {
		pairs = append(pairs, found)
	}
	slices.SortFunc(pairs, func(first, second pair) int {
		return cmp.Or(
			strings.Compare(first.left.owner.path, second.left.owner.path),
			cmp.Compare(first.left.owner.line, second.left.owner.line),
			strings.Compare(first.right.owner.path, second.right.owner.path),
			cmp.Compare(first.right.owner.line, second.right.owner.line),
		)
	})
	return pairs
}

func outranks(found, previous pair) bool {
	if found.kind != previous.kind {
		return found.kind > previous.kind
	}
	return len(found.shared) > len(previous.shared)
}

func classify(first, second part, shared int, cfg settings) (pair, bool) {
	if shared < cfg.repeatedShared {
		return pair{}, false
	}
	found := pair{left: first, right: second, shared: map[string]bool{}}
	switch {
	case !first.whole && !second.whole:
		found.kind = kindPrefixPrefix
	case first.whole && second.whole:
		if !cfg.wholeStructs || 2*shared < max(len(first.items), len(second.items)) {
			return pair{}, false
		}
		found.kind = kindWhole
	default:
		if first.whole {
			found.left, found.right = second, first
		}
		if 2*shared < len(found.right.items) {
			return pair{}, false
		}
		found.kind = kindPrefixWhole
	}
	for name, typ := range found.left.items {
		if right, ok := found.right.items[name]; ok && right == typ {
			found.shared[name] = true
		}
	}
	return found, true
}

func (found pair) describe() (message, advice string) {
	where := fmt.Sprintf("(%s:%d)", found.right.owner.path, found.right.owner.line)
	switch found.kind {
	case kindPrefixPrefix:
		return found.left.group.display() + "{" + found.labels() + "} in " +
				found.left.owner.name + " repeats " + found.right.label() + " " + where,
			"extract one shared type and use it in both"
	case kindPrefixWhole:
		return found.left.group.display() + "* in " + found.left.owner.name +
				" repeats the fields of " + found.right.owner.name + " " + where,
			"replace the flattened fields with one field of type " + found.right.owner.name
	case kindWhole:
		return found.left.owner.name + " repeats the fields " + found.labels() + " of " +
				found.right.owner.name + " " + where,
			"extract the shared fields into one type and use it in both"
	}
	return "", ""
}

func (found pair) labels() string {
	var names []string
	for _, name := range found.left.names {
		if found.shared[name] {
			names = append(names, found.left.labels[name])
		}
	}
	return strings.Join(names, ", ")
}
