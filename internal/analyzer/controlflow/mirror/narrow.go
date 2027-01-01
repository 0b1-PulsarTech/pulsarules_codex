package mirror

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func hasNarrowing(lang language.ID) bool {
	return lang == language.TypeScript || lang == language.Svelte || lang == language.Dart
}

func (pair side) hidesNarrowing(lang language.ID) bool {
	// The compiler narrows a value inside the if. Choosing the object first drops that narrowing.
	if pair.role != RoleObject && pair.role != RoleContainer && pair.role != RoleKey {
		return false
	}
	for _, name := range narrowed(pair.Condition, lang != language.Dart) {
		for _, part := range pair.Then {
			if mentions(part.Text, name) {
				return true
			}
		}
	}
	return false
}

func narrowed(test syntax.Part, byTruth bool) []string {
	if name := rootOf(test); name.Kind == syntax.PartName && byTruth {
		return []string{name.Text}
	}
	switch test.Kind {
	case syntax.PartCall:
		return guarded(test)
	case syntax.PartWrap:
		var names []string
		switch test.Name {
		case "&&", "||", "!":
			for _, part := range test.Parts {
				names = append(names, narrowed(part, byTruth)...)
			}
		case "===", "!==", "==", "!=", "in", "instanceof", "is":
			// A member compared with an enum member is a discriminant too.
			isNarrowing := slices.ContainsFunc(test.Parts, func(part syntax.Part) bool {
				return isConstant(part) || byTruth && part.Kind == syntax.PartMember
			})
			if strings.Contains(test.Name, "=") && !isNarrowing {
				return nil
			}
			for _, part := range test.Parts {
				if name := rootOf(unwrapped(part)); name.Kind == syntax.PartName {
					names = append(names, name.Text)
				}
			}
		}
		return names
	}
	return nil
}

func unwrapped(part syntax.Part) syntax.Part {
	if part.Kind == syntax.PartWrap && part.Name == "typeof" {
		return part.Parts[0]
	}
	return part
}

func isConstant(part syntax.Part) bool {
	return part.Kind == syntax.PartLiteral || part.Text == "undefined"
}

func guarded(call syntax.Part) []string {
	callee := call.Parts[0]
	if callee.Kind == syntax.PartMember && !strings.HasPrefix(callee.Name, "is") {
		return nil
	}
	var names []string
	for _, part := range call.Parts[1:] {
		if name := rootOf(part); name.Kind == syntax.PartName {
			names = append(names, name.Text)
		}
	}
	return names
}
