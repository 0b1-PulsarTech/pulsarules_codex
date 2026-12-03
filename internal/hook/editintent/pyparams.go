package editintent

import "strings"

func pySig(params string) (sig, check string) {
	var tokens []string
	for _, piece := range splitTop(params) {
		token, isDefaulted := pyParam(piece)
		if token == "" {
			continue
		}
		if isDefaulted {
			token += "="
		}
		tokens = append(tokens, token)
	}
	check = strings.Join(tokens, ",")
	return "(" + check + ")", check
}

func pyParam(piece string) (string, bool) {
	core, _, isDefaulted := strings.Cut(strings.TrimSpace(piece), "=")
	core = strings.TrimSpace(core)
	if core == "*" || core == "/" {
		return core, isDefaulted
	}
	rest := strings.TrimLeft(core, "*")
	stars := core[:len(core)-len(rest)]
	return stars + rest[:identLen(rest)], isDefaulted
}

func splitTop(text string) []string {
	var out []string
	depth, from := 0, 0
	for pos, char := range text {
		switch char {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, text[from:pos])
				from = pos + 1
			}
		}
	}
	return append(out, text[from:])
}

func pyExtends(before, after string) bool {
	oldTokens, newTokens := strings.Split(before, ","), strings.Split(after, ",")
	if before == "" {
		oldTokens = nil
	}
	if len(newTokens) < len(oldTokens) {
		return false
	}
	for idx, old := range oldTokens {
		oldBase, isOldDefault := strings.CutSuffix(old, "=")
		newBase, isNewDefault := strings.CutSuffix(newTokens[idx], "=")
		if oldBase != newBase || (isOldDefault && !isNewDefault) {
			return false
		}
	}
	for _, extra := range newTokens[len(oldTokens):] {
		if !strings.HasSuffix(extra, "=") && !strings.HasPrefix(extra, "*") {
			return false
		}
	}
	return true
}
