package flagparam

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type signatureKey struct {
	lang  language.ID
	name  string
	arity int
}

func declaredSignatures(ctx *pass.Context) map[signatureKey]bool {
	declared := map[signatureKey]bool{}
	for file := range ctx.RepoUnits(syntax.CapResults) {
		for _, sig := range file.Signatures {
			if !sig.Anonymous {
				declared[signatureKey{file.Language, sig.Name, len(sig.ParamTypes)}] = true
			}
		}
	}
	return declared
}

func (repo *repoFacts) isDictated(file *syntax.File, fn syntax.Function) bool {
	switch {
	case fn.Anonymous, fn.Override, isSetterName(fn.Name),
		fn.Kind == syntax.FuncAccessor, fn.Kind == syntax.FuncClosure:
		return true
	}
	return repo.declared[signatureKey{file.Language, fn.Name, len(fn.ParamTypes)}]
}

func isSetterName(name string) bool {
	rest, ok := strings.CutPrefix(name, "Set")
	if !ok {
		rest, ok = strings.CutPrefix(name, "set")
	}
	if !ok {
		return false
	}
	if rest, ok = strings.CutPrefix(rest, "_"); ok {
		return rest != ""
	}
	first, _ := utf8.DecodeRuneInString(rest)
	return unicode.IsUpper(first)
}
