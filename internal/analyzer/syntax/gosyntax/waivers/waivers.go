package waivers

import (
	"go/ast"
	"go/token"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type directive struct {
	waiver             syntax.Waiver
	commentEnd, column int
}

func Collect(fset *token.FileSet, file *ast.File) []syntax.Waiver {
	found := directives(fset, file)
	if len(found) == 0 {
		return nil
	}
	ast.Inspect(file, func(node ast.Node) bool {
		if node != nil {
			widen(found, fset.Position(node.Pos()), fset.Position(node.End()).Line)
		}
		return true
	})
	waived := make([]syntax.Waiver, len(found))
	for idx, entry := range found {
		waived[idx] = entry.waiver
	}
	return waived
}

func widen(found []directive, start token.Position, endLine int) {
	for idx := range found {
		// golangci-lint stretches a directive over the node that starts under it, same column.
		if found[idx].commentEnd == start.Line-1 && found[idx].column == start.Column {
			found[idx].waiver.EndLine = max(found[idx].waiver.EndLine, endLine)
		}
	}
}

func directives(fset *token.FileSet, file *ast.File) []directive {
	var found []directive
	for _, group := range file.Comments {
		for _, comment := range group.List {
			// golangci-lint drops the slashes and spaces before it looks for the directive.
			list, ok := strings.CutPrefix(strings.TrimLeft(comment.Text, "/ "), "nolint:")
			if !ok {
				continue
			}
			start, end := fset.Position(group.Pos()), fset.Position(group.End()).Line
			found = append(found, directive{
				waiver:     syntax.Waiver{Line: start.Line, EndLine: end, Rules: rules(list)},
				commentEnd: end,
				column:     start.Column,
			})
		}
	}
	return found
}

func rules(list string) []string {
	list, _, _ = strings.Cut(list, "//")
	var names []string
	for name := range strings.SplitSeq(list, ",") {
		names = append(names, strings.ToLower(strings.TrimSpace(name)))
	}
	return names
}
