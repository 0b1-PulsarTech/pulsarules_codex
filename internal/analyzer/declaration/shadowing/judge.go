package shadowing

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (analyzer *Analyzer) judgeScopes(path string, scopes []syntax.Scope) []finding.Finding {
	byID := make(map[int]syntax.Scope, len(scopes))
	for _, scope := range scopes {
		byID[scope.ID] = scope
	}
	var findings []finding.Finding
	for _, scope := range scopes {
		for _, name := range scope.Names {
			kind, isShadow := hiddenKind(byID, scope.Parent, name)
			if !isShadow {
				continue
			}
			findings = append(findings, analyzer.reporters.shadow.At(
				path,
				name.Line,
				fmt.Sprintf("%q shadows an outer %s", name.Name, kind),
				shadowHint(name),
			))
		}
		findings = append(findings, analyzer.judgeReuse(path, scope)...)
	}
	return findings
}

func shadowHint(name syntax.ScopeName) string {
	if name.SelfCopy {
		// Deleting the copy would share the outer variable again, which the IR cannot prove safe.
		return fmt.Sprintf(
			"keep the copy and rename it to avoid shadowing, for example %sSnapshot := %s",
			name.Name, name.Name,
		)
	}
	return fmt.Sprintf("rename the inner %q to avoid shadowing", name.Name)
}

func hiddenKind(byID map[int]syntax.Scope, parent int, name syntax.ScopeName) (string, bool) {
	// A comma-ok idiom rebinds ok on purpose.
	if name.Name == "ok" || name.Signature || name.LiteralParam {
		return "", false
	}
	if name.Builtin {
		return "builtin", true
	}
	return "variable", declaredOuter(byID, parent, name)
}

func declaredOuter(byID map[int]syntax.Scope, parent int, inner syntax.ScopeName) bool {
	for parent != 0 {
		outer, ok := byID[parent]
		if !ok {
			return false
		}
		for _, declared := range outer.Names {
			// A name is visible only after its declaration.
			if declared.Name == inner.Name && declared.Seq < inner.Seq {
				return true
			}
		}
		parent = outer.Parent
	}
	return false
}

func (analyzer *Analyzer) judgeReuse(path string, scope syntax.Scope) []finding.Finding {
	findings := make([]finding.Finding, 0, len(scope.Reused))
	for _, name := range scope.Reused {
		hit := analyzer.reporters.reuse.At(
			path,
			name.Line,
			fmt.Sprintf("%q is reassigned by := in the block that declares it", name.Name),
			fmt.Sprintf(
				"declare the new variables with var above and assign with =, "+
					"so reusing %q reads as the reassignment it is",
				name.Name,
			),
		)
		// The fix a reuse finding asks for, a var declaration above the call, is the
		// named-returns rule's territory.
		hit.RuleID = "named-returns"
		findings = append(findings, hit)
	}
	return findings
}
