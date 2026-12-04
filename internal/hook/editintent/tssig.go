package editintent

import "strings"

const tsCheckSep = "\x1f"

func tsCheck(params, ret string) string {
	var tokens []string
	for _, piece := range tsSplit(params) {
		if token, isParam := tsParam(piece); isParam {
			tokens = append(tokens, token)
		}
	}
	return strings.Join(tokens, "\n") + tsCheckSep + ret
}

func tsDepthStep(text string, pos int) int {
	switch text[pos] {
	case '(', '[', '{', '<':
		return 1
	case ')', ']', '}':
		return -1
	case '>':
		if pos > 0 && text[pos-1] == '=' {
			return 0
		}
		return -1
	}
	return 0
}

func tsSplit(text string) []string {
	var out []string
	depth, from := 0, 0
	for pos := range len(text) {
		depth += tsDepthStep(text, pos)
		if text[pos] == ',' && depth == 0 {
			out = append(out, text[from:pos])
			from = pos + 1
		}
	}
	return append(out, text[from:])
}

func tsMarks(text string) (colon, eq int) {
	colon, eq = -1, -1
	depth := 0
	for pos := range len(text) {
		depth += tsDepthStep(text, pos)
		if depth != 0 {
			continue
		}
		if text[pos] == ':' && colon < 0 {
			colon = pos
		}
		if text[pos] == '=' && (pos+1 >= len(text) || text[pos+1] != '>') {
			return colon, pos
		}
	}
	return colon, eq
}

func tsParam(piece string) (string, bool) {
	piece = strings.TrimSpace(piece)
	if piece == "" {
		return "", false
	}
	colon, eq := tsMarks(piece)
	name, typ := piece, ""
	switch {
	case eq >= 0 && colon >= 0:
		name, typ = piece[:colon], piece[colon+1:eq]
	case eq >= 0:
		name = piece[:eq]
	case colon >= 0:
		name, typ = piece[:colon], piece[colon+1:]
	}
	token := strings.Join(strings.Fields(typ), " ")
	if token == "" {
		token = "any"
	}
	if strings.HasPrefix(name, "...") {
		token = "..." + token
	}
	if eq >= 0 || strings.HasSuffix(strings.TrimSpace(name), "?") {
		token += "?"
	}
	return token, true
}

func tsExtends(before, after string) bool {
	oldParams, oldRet, _ := strings.Cut(before, tsCheckSep)
	newParams, newRet, _ := strings.Cut(after, tsCheckSep)
	oldTokens, newTokens := tsTokens(oldParams), tsTokens(newParams)
	if oldRet != newRet || len(newTokens) < len(oldTokens) {
		return false
	}
	for idx, old := range oldTokens {
		if newTokens[idx] != old {
			return false
		}
	}
	for _, extra := range newTokens[len(oldTokens):] {
		if !strings.HasSuffix(extra, "?") && !strings.HasPrefix(extra, "...") {
			return false
		}
	}
	return true
}

func tsTokens(params string) []string {
	if params == "" {
		return nil
	}
	return strings.Split(params, "\n")
}

func tsSkipGenerics(after string) string {
	trimmed := strings.TrimLeft(after, " \t\r\n")
	if !strings.HasPrefix(trimmed, "<") {
		return after
	}
	depth := 0
	for pos := range len(trimmed) {
		depth += tsDepthStep(trimmed, pos)
		if depth == 0 {
			return trimmed[pos+1:]
		}
	}
	return after
}

func tsInit(after string) string {
	head := after
	if end := strings.IndexAny(after, ";\n"); end >= 0 {
		head = after[:end]
	}
	if _, eq := tsMarks(head); eq >= 0 {
		return after[eq+1:]
	}
	return after
}
