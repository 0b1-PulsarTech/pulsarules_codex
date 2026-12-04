package editintent

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/sfc"
)

func tsDecls(src string) ([]decl, bool) {
	return linkPrev(tsScan(tsMask(src), langTypeScript)), true
}

func jsDecls(src string) ([]decl, bool) {
	return linkPrev(tsScan(tsMask(src), langJavaScript)), true
}

func svelteDecls(src string) ([]decl, bool) {
	scripts, err := sfc.Extract(src)
	if err != nil {
		return nil, false
	}
	var out []decl
	for _, script := range scripts {
		if script.TypeScript {
			out = append(out, tsScan(tsMask(script.Text), langSvelte)...)
		}
	}
	return linkPrev(out), true
}

func tsMask(src string) string {
	result := lexer.Literals(src, lexer.SlashSyntax(), lexer.JSStrings())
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

func tsScan(masked, lang string) []decl {
	var out []decl
	depth := 0
	for pos := 0; pos < len(masked); {
		end := strings.IndexByte(masked[pos:], '\n')
		if end < 0 {
			end = len(masked) - pos
		}
		line := strings.TrimSpace(masked[pos : pos+end])
		if depth == 0 && strings.HasPrefix(line, "export ") {
			if item, isDecl := tsHeader(masked[pos:], line); isDecl {
				item.Lang = lang
				out = append(out, item)
			}
		}
		depth += strings.Count(line, "{") - strings.Count(line, "}")
		pos += end + 1
	}
	return out
}

func tsHeader(text, line string) (decl, bool) {
	rest := strings.TrimPrefix(line, "export ")
	isDefault := strings.HasPrefix(rest, "default ")
	rest = strings.TrimPrefix(rest, "default ")
	rest = strings.TrimPrefix(rest, "declare ")
	rest = strings.TrimPrefix(rest, "abstract ")
	rest = strings.TrimPrefix(rest, "async ")
	keyword, tail, hasTail := strings.Cut(rest, " ")
	if !hasTail {
		return decl{}, false
	}
	tail = strings.TrimLeft(strings.TrimPrefix(tail, "*"), " ")
	name := tail[:tsIdentLen(tail)]
	if name == "" {
		return decl{}, false
	}
	item := decl{Kind: "const", Name: name, IsDefault: isDefault}
	lead := len(text) - len(strings.TrimLeft(text, " \t"))
	after := text[lead+len(line)-len(tail)+len(name):]
	switch keyword {
	case "function", "function*":
		item.Kind = "func"
		item.Sig, item.Body, item.Check = tsFunc(after)
	case "class":
		item.Kind = "class"
		item.Body = tsBody(after)
	case "const", "let", "var":
		item.Body = tsBody(tsInit(after))
	default:
		return decl{}, false
	}
	return item, true
}

func tsIdentLen(text string) int {
	for idx, char := range text {
		isIdent := char == '_' || char == '$' || char >= 'a' && char <= 'z' ||
			char >= 'A' && char <= 'Z' || idx > 0 && char >= '0' && char <= '9'
		if !isIdent {
			return idx
		}
	}
	return len(text)
}
