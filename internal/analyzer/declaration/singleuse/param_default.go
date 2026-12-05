package singleuse

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/wordmatch"
)

func isParamDefault(ctx *pass.Context, decl declaration, owner string) bool {
	if ctx.Syntax == nil || ctx.Sources == nil {
		return false
	}
	file, ok := ctx.Syntax.Get(decl.File)
	src, readable := ctx.Sources.Read(decl.File)
	if !ok || !readable {
		return false
	}
	lines := strings.Split(string(src), "\n")
	matcher := wordmatch.New([]string{decl.Name})
	for _, fn := range file.Functions {
		if fn.Name != owner || fn.Line < 1 || fn.BodyStart > len(lines) {
			continue
		}
		if _, found := matcher.Find(paramList(lines, fn)); found {
			return true
		}
	}
	return false
}

func paramList(lines []string, fn syntax.Function) string {
	text := strings.Join(lines[fn.Line-1:max(fn.BodyStart, fn.Line)], "\n")
	_, rest, found := strings.Cut(text, "(")
	if !found {
		return ""
	}
	depth := 1
	for idx, char := range rest {
		switch char {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 {
			return rest[:idx]
		}
	}
	return rest
}
