package editintent

import (
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type pyScope struct {
	indent int
	name   string
}

func pyDecls(src string) ([]decl, bool) {
	lines := strings.Split(pyMask(src), "\n")
	var out []decl
	var stack []pyScope
	for idx := 0; idx < len(lines); idx++ {
		line := strings.TrimRight(lines[idx], "\r")
		trimmed := strings.TrimLeft(line, " \t")
		if trimmed == "" {
			continue
		}
		indent := len(line) - len(trimmed)
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		item, last, isDecl := pyHeader(lines, idx, trimmed)
		if !isDecl {
			idx = last
			continue
		}
		item.Scope = scopeOf(stack)
		item.Body = pyBody(lines, last+1, indent)
		out = append(out, item)
		stack = append(stack, pyScope{indent: indent, name: item.Name})
		idx = last
	}
	return linkPrev(out), true
}

func scopeOf(stack []pyScope) string {
	names := make([]string, 0, len(stack))
	for _, scope := range stack {
		names = append(names, scope.name)
	}
	return strings.Join(names, ".")
}

func pyHeader(lines []string, idx int, trimmed string) (item decl, last int, isDecl bool) {
	rest := strings.TrimPrefix(trimmed, "async ")
	keyword, tail, hasKeyword := strings.Cut(rest, " ")
	if !hasKeyword || (keyword != "def" && keyword != "class") {
		return decl{}, idx, false
	}
	tail = strings.TrimLeft(tail, " ")
	name := tail[:identLen(tail)]
	if name == "" {
		return decl{}, idx, false
	}
	item = decl{Lang: langPython, Kind: "func", Name: name}
	if keyword == "class" {
		item.Kind = "class"
		return item, idx, true
	}
	after := strings.TrimLeft(tail[len(name):], " ")
	if !strings.HasPrefix(after, "(") {
		return decl{}, idx, false
	}
	params, closeLine, isClosed := pyParamText(lines, idx, after[1:])
	if !isClosed {
		return decl{}, closeLine, false
	}
	item.Sig, item.Check = pySig(params)
	return item, closeLine, true
}

func identLen(text string) int {
	for idx, char := range text {
		if char != '_' && !unicode.IsLetter(char) && (idx == 0 || !unicode.IsDigit(char)) {
			return idx
		}
	}
	return len(text)
}

func pyParamText(lines []string, idx int, first string) (text string, last int, isClosed bool) {
	var out strings.Builder
	depth := 1
	for line := first; ; {
		for pos, char := range line {
			switch char {
			case '(', '[', '{':
				depth++
			case ')', ']', '}':
				depth--
			}
			if depth == 0 {
				out.WriteString(line[:pos])
				return out.String(), idx, true
			}
		}
		out.WriteString(line + " ")
		idx++
		if idx >= len(lines) {
			return "", idx, false
		}
		line = lines[idx]
	}
}

func pyBody(lines []string, from, indent int) string {
	var out []string
	for _, line := range lines[min(from, len(lines)):] {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if len(line)-len(strings.TrimLeft(line, " \t")) <= indent {
			break
		}
		out = append(out, trimmed)
	}
	return strings.Join(out, "\n")
}

func pyMask(src string) string {
	syntax := lexer.StringSyntax{Delims: []lexer.StringDelim{
		{Open: `"""`, Close: `"""`, Escapes: true, Multiline: true},
		{Open: `'''`, Close: `'''`, Escapes: true, Multiline: true},
		{Open: `"`, Close: `"`, Escapes: true},
		{Open: `'`, Close: `'`, Escapes: true},
	}, EndAtNewline: true}
	result := lexer.Literals(src, lexer.CommentSyntax{Line: []string{"#"}}, syntax)
	masked := []byte(src)
	for _, span := range append(result.Spans, result.Comments...) {
		for pos := span.Start; pos < span.End && pos < len(masked); pos++ {
			if masked[pos] != '\n' {
				masked[pos] = ' '
			}
		}
	}
	return string(masked)
}
