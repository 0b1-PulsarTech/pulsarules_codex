package clone

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func legacyCollect(ctx *pass.Context, minStatements int, allowed []string) []group {
	index := ctx.GoPackages()
	byHash := map[string]*group{}
	var order []string
	for _, dir := range index.Dirs() {
		for _, file := range index.Files(dir) {
			if file.Syntax == nil || !isCandidateFile(ctx, file.Path) {
				continue
			}
			for _, fn := range legacyCandidates(file.Syntax, minStatements, allowed) {
				hash := legacyFingerprint(fn)
				if byHash[hash] == nil {
					byHash[hash] = &group{}
					order = append(order, hash)
				}
				byHash[hash].sites = append(byHash[hash].sites, site{
					file: file.Path, dir: path.Dir(file.Path), name: fn.Name.Name,
					line: index.FileSet().Position(fn.Pos()).Line,
				})
			}
		}
	}
	groups := make([]group, 0, len(order))
	for _, hash := range order {
		groups = append(groups, *byHash[hash])
	}
	return groups
}

func legacyCandidates(file *ast.File, minStatements int, allowed []string) []*ast.FuncDecl {
	var funcs []*ast.FuncDecl
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil || isSkippedName(fn.Name.Name) ||
			slices.Contains(allowed, fn.Name.Name) ||
			legacyCountStatements(fn.Body) < minStatements {
			continue
		}
		funcs = append(funcs, fn)
	}
	return funcs
}

func legacyCountStatements(body *ast.BlockStmt) int {
	count := 0
	ast.Inspect(body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause, *ast.EmptyStmt:
			return true
		case ast.Stmt:
			count++
		}
		return true
	})
	return count
}

func legacyFingerprint(fn *ast.FuncDecl) string {
	var shape strings.Builder
	for _, root := range []ast.Node{fn.Type, fn.Body} {
		ast.Inspect(root, func(node ast.Node) bool {
			shape.WriteString(legacyDescribe(node))
			return true
		})
	}
	sum := sha256.Sum256([]byte(shape.String()))
	return string(sum[:])
}

func legacyDescribe(node ast.Node) string {
	switch typed := node.(type) {
	case nil:
		return ")"
	case *ast.Ident:
		return "(ident " + typed.Name
	case *ast.BasicLit:
		return fmt.Sprint("(lit ", typed.Kind, typed.Value)
	}
	return fmt.Sprintf("(%T%v", node, legacyOperator(node))
}

func legacyOperator(node ast.Node) any {
	switch typed := node.(type) {
	case *ast.BinaryExpr:
		return typed.Op
	case *ast.UnaryExpr:
		return typed.Op
	case *ast.AssignStmt:
		return typed.Tok
	case *ast.IncDecStmt:
		return typed.Tok
	case *ast.BranchStmt:
		return typed.Tok
	case *ast.GenDecl:
		return typed.Tok
	case *ast.RangeStmt:
		return typed.Tok
	case *ast.ChanType:
		return typed.Dir
	}
	return ""
}
