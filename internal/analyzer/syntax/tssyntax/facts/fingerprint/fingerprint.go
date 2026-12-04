package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps syntax.Caps = syntax.CapFingerprint

func Annotate(nodes []*ast.Node, funcs []syntax.Function) {
	for idx, node := range nodes {
		if !isCandidate(funcs[idx]) {
			continue
		}
		funcs[idx].Fingerprint = shapeHash(node)
		funcs[idx].Statements = countStatements(node.Body())
	}
}

func isCandidate(fn syntax.Function) bool {
	switch fn.Kind {
	case syntax.FuncFunction, syntax.FuncMethod:
		return true
	case syntax.FuncClosure:
		return !fn.Nested
	}
	return false
}

func shapeHash(fn *ast.Node) string {
	var shape strings.Builder
	var visit ast.Visitor
	visit = func(node *ast.Node) bool {
		shape.WriteString("(" + strconv.Itoa(int(node.Kind)))
		if hasText(node.Kind) {
			shape.WriteString(" " + node.Text())
		}
		node.ForEachChild(visit)
		shape.WriteString(")")
		return false
	}
	name := fn.Name()
	fn.ForEachChild(func(child *ast.Node) bool {
		if child != name {
			visit(child)
		}
		return false
	})
	sum := sha256.Sum256([]byte(shape.String()))
	return hex.EncodeToString(sum[:])
}

func hasText(kind ast.Kind) bool {
	switch kind {
	case ast.KindIdentifier, ast.KindPrivateIdentifier, ast.KindStringLiteral,
		ast.KindNumericLiteral, ast.KindBigIntLiteral, ast.KindNoSubstitutionTemplateLiteral,
		ast.KindTemplateHead, ast.KindTemplateMiddle, ast.KindTemplateTail,
		ast.KindRegularExpressionLiteral:
		return true
	}
	return false
}

func countStatements(body *ast.Node) int {
	count := 0
	var visit ast.Visitor
	visit = func(node *ast.Node) bool {
		if ast.IsFunctionLike(node) {
			return false
		}
		if node.Kind != ast.KindBlock && node.Kind != ast.KindEmptyStatement &&
			ast.IsStatement(node) {
			count++
		}
		node.ForEachChild(visit)
		return false
	}
	body.ForEachChild(visit)
	return count
}
