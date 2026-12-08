package validate

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func exampleParses(idx *knowledge.Index) []string {
	var problems []string
	for _, pattern := range idx.Patterns {
		body := idx.Body(knowledge.KindPattern, pattern.ID)
		offset := idx.BodyOffset(knowledge.KindPattern, pattern.ID)
		problems = append(problems, unparsedFences("patterns", pattern.ID, body, offset)...)
	}
	for _, rule := range idx.Rules {
		if slices.Contains(rule.Tags, string(language.Go)) {
			body := idx.Body(knowledge.KindRule, rule.ID)
			offset := idx.BodyOffset(knowledge.KindRule, rule.ID)
			problems = append(problems, unparsedFences("rules", rule.ID, body, offset)...)
		}
	}
	return problems
}

func unparsedFences(kind, id, body string, offset int) []string {
	var problems []string
	for _, fence := range goFences(body) {
		if err := parseGoExample(fence.Text); err != nil {
			problems = append(problems, fmt.Sprintf(
				"%s %q: go example at line %d does not parse: %v",
				kind, id, fence.Line+offset, err,
			))
		}
	}
	return problems
}

func hasPackageClause(src string) bool {
	_, err := parser.ParseFile(token.NewFileSet(), "example.go", src, parser.PackageClauseOnly)
	return err == nil
}

func parseGoExample(src string) error {
	fset := token.NewFileSet()
	// A snippet is a whole file, declarations, or statements; declarations
	// followed by statements are not accepted, split them into two fences.
	if hasPackageClause(src) {
		file, err := parser.ParseFile(fset, "example.go", src, parser.AllErrors)
		if err != nil {
			return fmt.Errorf("parse file: %w", err)
		}
		if !slices.ContainsFunc(file.Decls, realDecl) {
			return errNoSubstance()
		}
		return nil
	}
	file, declErr := parser.ParseFile(fset, "example.go", "package p\n"+src, parser.AllErrors)
	if declErr == nil && slices.ContainsFunc(file.Decls, realDecl) {
		return nil
	}
	return parseStatements(fset, src, declErr)
}

func parseStatements(fset *token.FileSet, src string, declErr error) error {
	wrapped := "package p\nfunc _() {\n" + src + "\n}\n"
	file, err := parser.ParseFile(fset, "example.go", wrapped, parser.AllErrors)
	if err != nil {
		return fmt.Errorf("parse declarations: %w", errors.Join(declErr, err))
	}
	if len(file.Decls) != 1 {
		return errors.New("snippet does not stay inside one function")
	}
	fn, isFunc := file.Decls[0].(*ast.FuncDecl)
	if !isFunc || fn.Body == nil {
		return errors.New("snippet does not stay inside one function")
	}
	if !slices.ContainsFunc(fn.Body.List, substantive) {
		return errNoSubstance()
	}
	return nil
}

func errNoSubstance() error {
	return errors.New("no declaration or statement, only comments, imports, names or empty blocks")
}

func realDecl(decl ast.Decl) bool {
	gen, isGen := decl.(*ast.GenDecl)
	return !isGen || gen.Tok != token.IMPORT
}

func substantive(stmt ast.Stmt) bool {
	switch typed := stmt.(type) {
	case *ast.EmptyStmt:
		return false
	case *ast.LabeledStmt:
		return substantive(typed.Stmt)
	case *ast.ExprStmt:
		return callOrReceive(typed.X)
	case *ast.BlockStmt:
		return slices.ContainsFunc(typed.List, substantive)
	case *ast.IfStmt:
		return substantive(typed.Body) || (typed.Else != nil && substantive(typed.Else))
	case *ast.ForStmt:
		return substantive(typed.Body)
	case *ast.RangeStmt:
		return substantive(typed.Body)
	}
	return true
}

func callOrReceive(expr ast.Expr) bool {
	switch typed := expr.(type) {
	case *ast.CallExpr:
		return true
	case *ast.UnaryExpr:
		return typed.Op == token.ARROW
	}
	return false
}
