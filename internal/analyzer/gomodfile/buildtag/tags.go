package buildtag

import (
	"go/build/constraint"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/goplatform"
)

type usage struct {
	name string
	file string
	line int
}

type gate struct {
	tags   []string
	exempt []string
}

func (set gate) built(tag string) bool {
	return slices.Contains(set.tags, tag) || goplatform.HostTag(tag)
}

func (set gate) custom(tag string) bool {
	return !goplatform.IsToolchainTag(tag) && !slices.Contains(set.exempt, tag)
}

func treeTags(ctx *pass.Context, set gate) []usage {
	first := map[string]usage{}
	ctx.Sources.Walk(func(file, ext string) bool {
		if ext != ".go" || ctx.Skips.SkipsPath(file) {
			return true
		}
		src, ok := ctx.Sources.Read(file)
		if !ok {
			return true
		}
		for _, found := range headerTags(file, string(src), set) {
			if known, seen := first[found.name]; !seen || found.file < known.file {
				first[found.name] = found
			}
		}
		return true
	})
	found := make([]usage, 0, len(first))
	for _, item := range first {
		found = append(found, item)
	}
	slices.SortFunc(
		found,
		func(left, right usage) int { return strings.Compare(left.name, right.name) },
	)
	return found
}

func headerTags(file, src string, set gate) []usage {
	expr, line := headerExpr(src)
	// A file the default gate already compiles needs no tag to be covered.
	if expr == nil || expr.Eval(set.built) {
		return nil
	}
	var found []usage
	for _, name := range positiveTags(expr, set) {
		found = append(found, usage{name: name, file: file, line: line})
	}
	return found
}

func positiveTags(expr constraint.Expr, set gate) []string {
	// A negated tag is compiled by default, so only a positive one can go uncompiled.
	switch node := expr.(type) {
	case *constraint.TagExpr:
		if set.built(node.Tag) || !set.custom(node.Tag) {
			return nil
		}
		return []string{node.Tag}
	case *constraint.AndExpr:
		return append(positiveTags(node.X, set), positiveTags(node.Y, set)...)
	case *constraint.OrExpr:
		return append(positiveTags(node.X, set), positiveTags(node.Y, set)...)
	}
	return nil
}
