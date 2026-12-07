package cancelroots

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type owner struct {
	span syntax.Span
	name string
}

func (checker Checker) freshRoots(
	path string, file *syntax.File, kind cancelType,
) []finding.Finding {
	var found []finding.Finding
	for _, site := range kind.sites(file) {
		owners := cancelOwners(file, kind, site.call.Line)
		if site.call.Compared || len(owners) == 0 || isDetached(file, site.call.Line) {
			continue
		}
		if kind.chained != nil && kind.chained(file, owners, site) {
			continue
		}
		found = append(found, checker.fresh.At(path, site.call.Line, kind.fresh, kind.freshHint))
	}
	return found
}

func cancelOwners(file *syntax.File, kind cancelType, line int) []owner {
	var owners []owner
	for _, fn := range slices.Concat(file.Functions, file.Closures) {
		span := fn.Span()
		if line < span.Line || line > span.EndLine {
			continue
		}
		for _, param := range fn.ParamTypes {
			if param.Name != "" && param.Name != "_" && kind.matches(param.Type) {
				owners = append(owners, owner{span: span, name: param.Name})
			}
		}
	}
	return owners
}

func isDetached(file *syntax.File, line int) bool {
	return slices.ContainsFunc(file.Comments, func(comment syntax.Comment) bool {
		return (comment.Line == line || comment.Line == line-1) &&
			strings.HasPrefix(strings.TrimLeft(comment.Text, "/*# \t"), "detach:")
	})
}
