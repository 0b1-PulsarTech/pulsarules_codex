package syntaxtest

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func Part(part syntax.Part) string {
	children := make([]string, 0, len(part.Parts))
	for _, child := range part.Parts {
		children = append(children, Part(child))
	}
	out := fmt.Sprintf("%s:%s{%s}", part.Kind, part.Name, part.Text)
	if len(children) > 0 {
		out += "(" + strings.Join(children, ", ") + ")"
	}
	return out
}

func Twins(twins []syntax.Twin) []string {
	out := make([]string, 0, len(twins))
	for _, twin := range twins {
		out = append(out, fmt.Sprintf("%d/%d if %s {%s} else {%s} binds=%v leave=%q",
			twin.Line, twin.ElseLine, twin.Condition.Text, texts(twin.Then), texts(twin.Else),
			twin.Binds, twin.Leave))
	}
	return out
}

func texts(parts []syntax.Part) string {
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		out = append(out, part.Text)
	}
	return strings.Join(out, "; ")
}
