package complexity

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	paramExtraLanguages   = "extra_languages"
	paramExemptAttributes = "exempt_attributes"
)

type syntaxScope struct {
	allowed    []string
	languages  []string
	attributes []string
}

func newSyntaxScope(ctx *pass.Context, allowed []string) syntaxScope {
	params := ctx.Params(MagicID)
	return syntaxScope{
		allowed:    allowed,
		languages:  params.Strings(paramExtraLanguages, nil),
		attributes: params.Strings(paramExemptAttributes, defaultExemptAttributes()),
	}
}

func (scope syntaxScope) checks(fc pass.FileChange, file *syntax.File) bool {
	if fc.IsTest || strings.HasSuffix(fc.Path, ".d.ts") {
		return false
	}
	switch file.Language {
	case language.Dart, language.Go, language.Python:
		return true
	}
	return slices.Contains(scope.languages, string(file.Language))
}

func (scope syntaxScope) flags(number syntax.Number) bool {
	if slices.Contains(scope.allowed, number.Value) {
		return false
	}
	return number.Attr == "" || !slices.Contains(scope.attributes, number.Attr)
}

func defaultExemptAttributes() []string {
	return []string{
		"cx", "cy", "d", "fill-opacity", "offset", "opacity", "points", "r", "rx", "ry",
		"stop-opacity", "stroke-opacity", "stroke-width", "transform", "viewBox",
		"x", "x1", "x2", "y", "y1", "y2",
	}
}
