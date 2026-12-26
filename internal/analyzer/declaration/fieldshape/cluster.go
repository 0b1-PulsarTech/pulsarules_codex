package fieldshape

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
)

type cluster struct {
	members []*unit
	pairs   []pair
	sides   map[*unit]mirror.Side
}

func (analyzer *Analyzer) repeatedFindings(
	units []unit, cfg settings, judge mirror.Judge, changed map[string]bool,
) []finding.Finding {
	var whole []pair
	var findings []finding.Finding
	for _, candidate := range ruleC(units, cfg, judge) {
		if candidate.kind == kindWhole {
			whole = append(whole, candidate)
			continue
		}
		found, reported := candidate.orient(changed)
		if reported {
			message, advice := found.describe()
			findings = append(findings, analyzer.reporter.At(
				found.left.owner.Path, found.left.owner.Line, message, advice,
			))
		}
	}
	for _, comp := range clusters(whole, cfg.clusterFindings) {
		if hub, found := comp.hub(changed); found {
			message, advice := comp.describe(hub)
			findings = append(findings, analyzer.reporter.At(hub.Path, hub.Line, message, advice))
		}
	}
	return findings
}

func (found pair) from(hub *unit) pair {
	if found.right.owner == hub {
		found.left, found.right = found.right, found.left
	}
	return found
}

func clusters(pairs []pair, merge bool) []cluster {
	for at := range pairs {
		pairs[at] = pairs[at].inOrder()
	}
	slices.SortFunc(pairs, func(first, second pair) int {
		return cmp.Or(
			compareUnits(first.left.owner, second.left.owner),
			compareUnits(first.right.owner, second.right.owner),
		)
	})
	edges := make([][2]*unit, 0, len(pairs))
	for _, found := range pairs {
		edges = append(edges, [2]*unit{found.left.owner, found.right.owner})
	}
	groups := mirror.Components(edges, merge)
	comps := make([]cluster, 0, len(groups))
	for _, group := range groups {
		kept := make([]pair, 0, len(group))
		for _, edge := range group {
			kept = append(kept, pairs[edge])
		}
		comps = append(comps, newCluster(kept))
	}
	return comps
}

func newCluster(pairs []pair) cluster {
	sides := map[*unit]mirror.Side{}
	for _, found := range pairs {
		sides[found.left.owner], sides[found.right.owner] = found.left.side(), found.right.side()
	}
	return cluster{
		members: slices.SortedFunc(maps.Keys(sides), compareUnits), pairs: pairs, sides: sides,
	}
}

func (comp cluster) hub(changed map[string]bool) (*unit, bool) {
	edges := map[*unit]int{}
	for _, found := range comp.pairs {
		edges[found.left.owner]++
		edges[found.right.owner]++
	}
	var best *unit
	for _, member := range comp.members {
		if changed[member.Path] && (best == nil || edges[member] > edges[best]) {
			best = member
		}
	}
	return best, best != nil
}

func (comp cluster) describe(hub *unit) (message, advice string) {
	edge := comp.bestEdge(hub)
	message, _ = edge.describe()
	if len(comp.members) > 2 {
		message = comp.manyMessage(hub, edge)
	}
	return message, comp.advice(hub)
}

func (comp cluster) bestEdge(hub *unit) pair {
	var best pair
	for _, found := range comp.pairs {
		if (found.left.owner == hub || found.right.owner == hub) &&
			(best.left.owner == nil || len(found.shared) > len(best.shared)) {
			best = found.from(hub)
		}
	}
	return best
}

func (comp cluster) manyMessage(hub *unit, edge pair) string {
	every := maps.Clone(edge.shared)
	for _, found := range comp.pairs {
		maps.DeleteFunc(every, func(name string, _ bool) bool { return !found.shared[name] })
	}
	if len(every) > 0 {
		edge.shared = every
	}
	names, where := []string{hub.Name}, []string{}
	for _, member := range comp.members {
		if member != hub {
			names = append(names, member.Name)
			where = append(where, fmt.Sprintf("%s:%d", member.Path, member.Line))
		}
	}
	return printable.JoinAnd(names) + " repeat the fields " + edge.labels() + " (" +
		strings.Join(where, ", ") + ")"
}

func (comp cluster) advice(hub *unit) string {
	sides := make([]mirror.Side, 0, len(comp.members))
	for _, member := range comp.members {
		sides = append(sides, comp.sides[member])
	}
	if small, others, found := mirror.EmbedTarget(sides); found {
		return mirror.EmbedAdvice(hub.Language, sides[small].Name, others)
	}
	return mirror.ExtractAdvice(hub.Language)
}

func (analyzer *Analyzer) stampFindings(
	units []unit, cfg settings, judge mirror.Judge, changed map[string]bool,
) []finding.Finding {
	var members []mirror.Member
	for idx := range units {
		item := &units[idx]
		if item.kind != syntax.ShapeInterface && (!cfg.skipTagged || !item.tagged) {
			members = append(members, mirror.Member{Place: item.Place, Fields: stampFields(item)})
		}
	}
	hits := judge.StampHits(members, changed)
	findings := make([]finding.Finding, 0, len(hits))
	at := analyzer.reporter.At
	for _, hit := range hits {
		findings = append(findings, at(hit.Path, hit.Line, hit.Message, hit.Advice))
	}
	return findings
}
