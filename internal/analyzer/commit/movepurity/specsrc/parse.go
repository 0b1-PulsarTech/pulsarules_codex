package specsrc

import (
	"path"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type File struct {
	Specs  []string
	Masked string
}

type span struct{ start, end int }

func Family(file string) string {
	switch path.Ext(file) {
	case ".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs", ".svelte":
		return "script"
	case ".py":
		return "python"
	}
	return ""
}

func Parse(file, src string) (File, bool) {
	lits := language.ScanLiterals(path.Ext(file), src)
	if lits.Incomplete() {
		return File{}, false
	}
	spans := scriptSpans
	if Family(file) == "python" {
		spans = pythonSpans
	}
	var parsed File
	var masked strings.Builder
	last := 0
	for _, found := range spans(src, lits) {
		parsed.Specs = append(parsed.Specs, src[found.start:found.end])
		masked.WriteString(src[last:found.start] + "\x00")
		last = found.end
	}
	masked.WriteString(src[last:])
	parsed.Masked = masked.String()
	return parsed, true
}

func scriptSpans(src string, lits language.Literals) []span {
	var found []span
	for start := 0; start < len(src); start++ {
		if !lits.Contains(start) || lits.InComment(start) {
			continue
		}
		end := start
		for end < len(src) && lits.Contains(end) {
			end++
		}
		quote := src[start]
		if (quote == '\'' || quote == '"') && end-start >= 2 && isModuleSlot(src[:start]) {
			found = append(found, span{start + 1, end - 1})
		}
		start = end
	}
	return found
}

func isModuleSlot(before string) bool {
	before = strings.TrimRightFunc(before, unicode.IsSpace)
	if rest, isCall := strings.CutSuffix(before, "("); isCall {
		word := lastWord(strings.TrimRightFunc(rest, unicode.IsSpace))
		return word == "import" || word == "require"
	}
	word := lastWord(before)
	return word == "from" || word == "import"
}

func lastWord(text string) string {
	start := len(text)
	for start > 0 && (unicode.IsLetter(rune(text[start-1])) || text[start-1] == '_') {
		start--
	}
	return text[start:]
}

func pythonSpans(src string, _ language.Literals) []span {
	var found []span
	isDocstring := false
	for lineStart := 0; lineStart < len(src); {
		lineEnd := len(src)
		if idx := strings.IndexByte(src[lineStart:], '\n'); idx >= 0 {
			lineEnd = lineStart + idx
		}
		line := src[lineStart:lineEnd]
		if spec, ok := fromSpan(line, lineEnd); ok && !isDocstring {
			found = append(found, spec)
		}
		// The literal scanner does not read Python strings, so a triple quote is counted here.
		if (strings.Count(line, `"""`)+strings.Count(line, "'''"))%2 == 1 {
			isDocstring = !isDocstring
		}
		lineStart = lineEnd + 1
	}
	return found
}

func fromSpan(line string, lineEnd int) (span, bool) {
	indent := len(line) - len(strings.TrimLeft(line, " \t"))
	rest, isFrom := strings.CutPrefix(line[indent:], "from ")
	if !isFrom {
		return span{}, false
	}
	token := strings.TrimLeft(rest, " \t")
	modLen := strings.IndexAny(token, " \t")
	after := strings.TrimLeft(token[max(modLen, 0):], " \t")
	if modLen <= 0 || !strings.HasPrefix(after, "import") {
		return span{}, false
	}
	start := lineEnd - len(token)
	return span{start, start + modLen}, true
}
