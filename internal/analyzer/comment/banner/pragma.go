package banner

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func isToolPragma(line string) bool {
	body, ok := strings.CutPrefix(strings.TrimSpace(line), "//")
	if !ok {
		return false
	}
	fields := strings.Fields(body)
	return len(fields) > 0 && pragmaArgsMatch(fields[0], fields[1:])
}

func pragmaArgsMatch(tag string, args []string) bool {
	switch tag {
	case "@flow":
		return len(args) == 0 || oneOf(args, "strict", "strict-local")
	case "@noflow":
		return len(args) == 0
	case "@jsx", "@jsxFrag", "@jsxImportSource":
		return len(args) == 1
	case "@jsxRuntime":
		return oneOf(args, "classic", "automatic")
	case "@refresh":
		return oneOf(args, "reset")
	}
	return false
}

func oneOf(args []string, values ...string) bool {
	return len(args) == 1 && slices.Contains(values, args[0])
}

func isPythonPragma(line string) bool {
	return lexer.IsDirectiveLine(lexer.DialectPython, line)
}

func isParserDirective(line string) bool {
	// Docker reads these only from the first lines, so they cannot move below code.
	body, ok := strings.CutPrefix(strings.TrimSpace(line), "#")
	if !ok {
		return false
	}
	key, _, found := strings.Cut(body, "=")
	name := strings.ToLower(strings.TrimSpace(key))
	return found && oneOf([]string{name}, "syntax", "escape", "check")
}
