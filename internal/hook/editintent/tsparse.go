package editintent

import "strings"

func tsFunc(after string) (sig, body, check string) {
	after = tsSkipGenerics(after)
	open := strings.IndexByte(after, '(')
	if open < 0 {
		return "", "", ""
	}
	closeAt := matchClose(after, open)
	if closeAt < 0 {
		return "", "", ""
	}
	params := strings.Join(strings.Fields(after[open+1:closeAt]), " ")
	params = strings.TrimSuffix(params, ",")
	rest := after[closeAt+1:]
	header, tail := rest, ""
	if brace := strings.IndexAny(rest, "{;"); brace >= 0 {
		header, tail = rest[:brace], rest[brace:]
	}
	ret := strings.Join(strings.Fields(header), " ")
	check = tsCheck(params, ret)
	if strings.HasPrefix(tail, ";") {
		return "(" + params + ")" + ret, "", check
	}
	return "(" + params + ")" + ret, tsBody(tail), check
}

func matchClose(text string, open int) int {
	depth := 0
	for pos := open; pos < len(text); pos++ {
		switch text[pos] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
			if depth == 0 {
				return pos
			}
		}
	}
	return -1
}

func tsBody(text string) string {
	depth := 0
	for pos := 0; pos < len(text); pos++ {
		switch text[pos] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
			if depth == 0 && text[pos] == '}' {
				return strings.Join(strings.Fields(text[:pos+1]), " ")
			}
		case ';', '\n':
			if depth == 0 && strings.TrimSpace(text[:pos]) != "" {
				return strings.Join(strings.Fields(text[:pos]), " ")
			}
		}
	}
	return strings.Join(strings.Fields(text), " ")
}

func tsArrow(init string) (decl, bool) {
	rest := strings.TrimLeft(init, " \t\r\n")
	rest = strings.TrimPrefix(rest, "async ")
	rest = tsSkipGenerics(rest)
	rest = strings.TrimLeft(rest, " \t\r\n")
	if !strings.HasPrefix(rest, "(") {
		return decl{}, false
	}
	closeAt := matchClose(rest, 0)
	if closeAt < 0 {
		return decl{}, false
	}
	header, tail, hasArrow := strings.Cut(rest[closeAt+1:], "=>")
	ret := strings.Join(strings.Fields(header), " ")
	if !hasArrow || (ret != "" && !strings.HasPrefix(ret, ":")) {
		return decl{}, false
	}
	params := strings.Join(strings.Fields(rest[1:closeAt]), " ")
	params = strings.TrimSuffix(params, ",")
	return decl{
		Kind:  "func",
		Sig:   "(" + params + ")" + ret,
		Body:  tsBody(tail),
		Check: tsCheck(params, ret),
	}, true
}

func tsReexports(text, lang string) []decl {
	const aliasFields = 3
	open := strings.IndexByte(text, '{')
	closeAt := matchClose(text, max(open, 0))
	if open < 0 || closeAt < 0 {
		return nil
	}
	source := ""
	if strings.HasPrefix(strings.TrimSpace(text[closeAt+1:]), "from") {
		source = "|from"
	}
	var out []decl
	for piece := range strings.SplitSeq(text[open+1:closeAt], ",") {
		fields := strings.Fields(strings.TrimPrefix(strings.TrimSpace(piece), "type "))
		local, exported := "", ""
		switch {
		case len(fields) == 1:
			local, exported = fields[0], fields[0]
		case len(fields) == aliasFields && fields[1] == "as":
			local, exported = fields[0], fields[2]
		default:
			continue
		}
		out = append(out, decl{
			Lang: lang, Kind: "reexport", Name: exported, Body: local + source,
			IsDefault: local == "default" || exported == "default",
		})
	}
	return out
}
