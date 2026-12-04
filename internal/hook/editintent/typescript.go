package editintent

import (
	"slices"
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
		out = append(out, tsScan(tsMask(script.Text), langSvelte)...)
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
		isList := strings.HasPrefix(line, "export {") || strings.HasPrefix(line, "export type {")
		if depth == 0 && isList {
			out = append(out, tsReexports(masked[pos:], lang)...)
		} else if depth == 0 && strings.HasPrefix(line, "export ") {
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
		item = tsVar(item, tsInit(after))
	case "type":
		item.Kind, item.Body = "type", tsBody(tsInit(after))
	case "interface":
		item.Kind, item.Body = "interface", tsBody(after)
	default:
		return decl{}, false
	}
	return item, true
}

func tsVar(item decl, init string) decl {
	arrow, isArrow := tsArrow(init)
	if !isArrow {
		item.Body = tsBody(init)
		return item
	}
	item.Kind, item.Sig, item.Body, item.Check = arrow.Kind, arrow.Sig, arrow.Body, arrow.Check
	return item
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

func overloadChanges(before, after []decl, oldDup, newDup map[string]bool) []Change {
	var out []Change
	seen := map[string]bool{}
	for _, item := range before {
		key := item.key()
		if !oldDup[key] || !newDup[key] || seen[key] || !isScriptLang(item.Lang) {
			continue
		}
		seen[key] = true
		oldSet, newSet := overloadSet(before, key), overloadSet(after, key)
		for _, old := range oldSet {
			if slices.ContainsFunc(
				newSet,
				func(next decl) bool { return tsExtends(old.Check, next.Check) },
			) {
				continue
			}
			out = append(out, Change{
				Kind: Signature, Lang: item.Lang,
				Old: item.label() + old.Sig, New: item.label() + joinSigs(newSet),
			})
			break
		}
	}
	return out
}

func overloadSet(decls []decl, key string) []decl {
	var out []decl
	for _, item := range decls {
		if item.key() == key && item.Body == "" {
			out = append(out, item)
		}
	}
	return out
}

func joinSigs(decls []decl) string {
	if len(decls) == 0 {
		return ""
	}
	var sigs []string
	for _, item := range decls {
		sigs = append(sigs, item.Sig)
	}
	return strings.Join(sigs, " | "+decls[0].label())
}
