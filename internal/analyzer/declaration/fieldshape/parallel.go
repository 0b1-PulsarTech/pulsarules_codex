package fieldshape

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
)

type link struct {
	left, right int
	shared      []string
}

func (analyzer *Analyzer) ruleB(
	item unit, minParallel int, groups []group,
) (hits []finding.Finding, folded map[string]bool) {
	folded = map[string]bool{}
	parent := make([]int, len(groups))
	for idx := range parent {
		parent[idx] = idx
	}
	var links []link
	for left := range groups {
		for right := left + 1; right < len(groups); right++ {
			shared := sharedTyped(groups[left], groups[right])
			if len(shared) < minParallel || allBoolSuffixes(groups[left], shared) {
				continue
			}
			links = append(links, link{left: left, right: right, shared: shared})
			parent[root(parent, left)] = root(parent, right)
		}
	}
	for _, component := range components(parent, links) {
		hits = append(hits, analyzer.parallelHit(item, groups, component))
		for _, idx := range component.members {
			folded[groups[idx].prefix] = true
		}
	}
	return hits, folded
}

type component struct {
	members []int
	shared  map[string]bool
}

func root(parent []int, idx int) int {
	for parent[idx] != idx {
		parent[idx] = parent[parent[idx]]
		idx = parent[idx]
	}
	return idx
}

func components(parent []int, links []link) []component {
	byRoot := map[int]*component{}
	var order []int
	for _, edge := range links {
		top := root(parent, edge.left)
		if byRoot[top] == nil {
			byRoot[top] = &component{shared: map[string]bool{}}
			order = append(order, top)
		}
		for _, idx := range []int{edge.left, edge.right} {
			if !slices.Contains(byRoot[top].members, idx) {
				byRoot[top].members = append(byRoot[top].members, idx)
			}
		}
		for _, suffix := range edge.shared {
			byRoot[top].shared[suffix] = true
		}
	}
	out := make([]component, 0, len(order))
	for _, top := range order {
		slices.Sort(byRoot[top].members)
		out = append(out, *byRoot[top])
	}
	return out
}

func sharedTyped(left, right group) []string {
	var shared []string
	for _, one := range left.members {
		for _, other := range right.members {
			if one.suffix() == other.suffix() && one.typ == other.typ &&
				!slices.Contains(shared, one.suffix()) {
				shared = append(shared, one.suffix())
			}
		}
	}
	return shared
}

func allBoolSuffixes(items group, shared []string) bool {
	for _, member := range items.members {
		if slices.Contains(shared, member.suffix()) && !member.isBool {
			return false
		}
	}
	return true
}

func (analyzer *Analyzer) parallelHit(
	item unit, groups []group, found component,
) finding.Finding {
	prefixes := make([]string, 0, len(found.members))
	var fields []string
	seen := map[string]bool{}
	for _, idx := range found.members {
		prefixes = append(prefixes, groups[idx].display())
		for pos, member := range groups[idx].members {
			suffix := member.suffix()
			if found.shared[suffix] && !seen[suffix] {
				seen[suffix] = true
				fields = append(fields, groups[idx].remainders()[pos])
			}
		}
	}
	list := strings.Join(fields, ", ")
	return analyzer.reporter.At(
		item.Path, item.Line, printable.JoinAnd(prefixes)+" repeat the fields "+list,
		"declare one type with "+list+" and use it once per prefix: "+
			strings.Join(prefixes, ", ")+" <Type>",
	)
}
