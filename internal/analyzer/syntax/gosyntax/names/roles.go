package names

import (
	"go/ast"
	"go/token"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapNameRoles | syntax.CapTypeDerived

type role int

const (
	roleNone role = iota
	roleSibling
	roleJudged
)

func (scan *collector) addRole(
	ident *ast.Ident, kind syntax.NameKind, level role, derived ...string,
) *syntax.Name {
	name := scan.add(ident, kind)
	if name == nil {
		return nil
	}
	name.Sibling = level != roleNone
	name.Judged = level == roleJudged
	name.TypeDerived = level != roleNone && slices.ContainsFunc(derived, func(from string) bool {
		return from != "" && strings.EqualFold(ident.Name, from)
	})
	return name
}

func (scan *collector) assignNames(assign *ast.AssignStmt, kind syntax.NameKind) {
	defines := assign.Tok == token.DEFINE
	for pos, lhs := range assign.Lhs {
		ident, ok := lhs.(*ast.Ident)
		if !ok || (!defines && ident.Name == "_") {
			continue
		}
		level := roleJudged
		switch {
		case !defines:
			level = roleSibling
		case ident.Name == "_":
			level = roleNone
		}
		name := scan.addRole(ident, kind, level, assignedType(assign, pos))
		// A plain assignment only feeds the sibling index; the name rules never judge it.
		if name != nil && !defines {
			name.Exempt = true
		}
	}
}

func assignedType(assign *ast.AssignStmt, pos int) string {
	switch {
	case len(assign.Rhs) == len(assign.Lhs):
		return typeOfExpr(assign.Rhs[pos])
	case len(assign.Rhs) == 1:
		return typeOfExpr(assign.Rhs[0])
	}
	return ""
}

func (scan *collector) valueSpec(spec *ast.ValueSpec, kind syntax.NameKind) {
	for pos, ident := range spec.Names {
		derived := []string{typeName(spec.Type)}
		if len(spec.Values) == len(spec.Names) {
			derived = append(derived, typeOfExpr(spec.Values[pos]))
		}
		scan.addRole(ident, kind, roleJudged, derived...)
	}
}
