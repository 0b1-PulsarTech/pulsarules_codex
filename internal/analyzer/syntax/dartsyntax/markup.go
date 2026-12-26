package dartsyntax

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func markupOf(called []syntax.Call) []syntax.MarkupNode {
	var nodes []syntax.MarkupNode
	for _, call := range called {
		if !startsUpper(call.Name) {
			continue
		}
		nodes = append(nodes, syntax.MarkupNode{
			Kind: syntax.MarkupElement, Name: call.Name, Line: call.Line,
			Attrs: markupAttrs(call),
		})
	}
	return nodes
}

func startsUpper(name string) bool {
	return name != "" && name[0] >= 'A' && name[0] <= 'Z'
}

func markupAttrs(call syntax.Call) []syntax.MarkupAttr {
	var attrs []syntax.MarkupAttr
	for idx, arg := range call.Args {
		key := argKey(call, idx)
		if key == "" {
			continue
		}
		attrs = append(attrs, syntax.MarkupAttr{
			Name: key, Value: argValue(arg), Dynamic: !argStatic(arg),
		})
	}
	return attrs
}

func argKey(call syntax.Call, idx int) string {
	if call.Args[idx].Key != "" {
		return call.Args[idx].Key
	}
	offset := len(call.Args) - len(call.Keys)
	if offset < 0 || idx < offset {
		return ""
	}
	keyIdx := idx - offset
	if keyIdx >= len(call.Keys) {
		return ""
	}
	return call.Keys[keyIdx]
}

func argValue(arg syntax.Arg) string {
	if arg.HasStr {
		return arg.Str
	}
	return arg.Text
}

func argStatic(arg syntax.Arg) bool {
	if arg.HasStr || arg.HasInt || arg.HasMillis || arg.Bool || arg.Ident != "" {
		return true
	}
	return staticDotted(arg.Text)
}

func staticDotted(text string) bool {
	if !strings.Contains(text, ".") {
		return false
	}
	parts := strings.Split(text, ".")
	for _, part := range parts {
		if part == "" || !dottedPart(part) {
			return false
		}
	}
	first := parts[0][0]
	return first >= 'A' && first <= 'Z'
}

func dottedPart(part string) bool {
	for idx := 0; idx < len(part); idx++ {
		char := part[idx]
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') || char == '_' || char == '$' {
			continue
		}
		return false
	}
	return true
}
