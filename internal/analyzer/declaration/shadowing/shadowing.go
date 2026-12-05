package shadowing

import (
	"fmt"
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID      = "shadowing"
	reuseID = "short-decl-reuse"
)

type Analyzer struct {
	reporters fileReporters
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporters: fileReporters{
		shadow: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
		// The two findings share scope machinery but say opposite things.
		reuse: finding.NewReporter(reuseID, finding.SeverityWarning, finding.CatAST),
	}}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	goFindings := ctx.EachGoFile(func(fc pass.FileChange, file *ast.File) []finding.Finding {
		return analyzer.checkFile(ctx.ASTCache.FileSet(), fc, file, analyzer.reporters)
	})
	return append(goFindings, analyzer.analyzeScopes(ctx)...)
}

type fileReporters struct {
	shadow finding.Reporter
	reuse  finding.Reporter
}

func (reps fileReporters) forFunc(
	fset *token.FileSet, fc pass.FileChange, findings *[]finding.Finding,
) reporter {
	reported := make(map[string]bool)
	// One report per name per function. The mandated `(out T, err error)` plus
	// a commit/rollback defer makes reusing err routine, and repeating the
	// same advice at every `:=` in the body buries the other findings.
	return reporter{
		shadow: func(pos token.Pos, name, kind string) {
			// Only shadowing exempts "ok"; short-decl-reuse still reports it.
			if name == "ok" {
				return
			}
			*findings = append(*findings, reps.shadow.At(
				fc.Path,
				fset.Position(pos).Line,
				fmt.Sprintf("%q shadows an outer %s", name, kind),
				fmt.Sprintf("rename the inner %q to avoid shadowing", name),
			))
		},
		reuse: func(pos token.Pos, name string) {
			if reported[name] {
				return
			}
			reported[name] = true
			hit := reps.reuse.At(
				fc.Path,
				fset.Position(pos).Line,
				fmt.Sprintf("%q is reassigned by := in the block that declares it", name),
				fmt.Sprintf(
					"declare the new variables with var above and assign with =, "+
						"so reusing %q reads as the reassignment it is",
					name,
				),
			)
			// The fix a reuse finding asks for, a var declaration above the call, is the
			// named-returns rule's territory.
			hit.RuleID = "named-returns"
			*findings = append(*findings, hit)
		},
	}
}

func (analyzer *Analyzer) checkFile(
	fset *token.FileSet, fc pass.FileChange, file *ast.File, reps fileReporters,
) []finding.Finding {
	var findings []finding.Finding
	// simplification: function literals are not walked; doing so mostly finds
	// `if err := f(); err != nil` in closures, not worth reporting yet. Upgrade
	// path: walk FuncLit bodies in walkStmt.
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		walker := scopeWalker{
			scopes: newScopeStack(),
			report: reps.forFunc(fset, fc, &findings),
		}

		// Package scope: the function's own name is not part of its block.
		walker.scopes.push()
		if fn.Name != nil {
			walker.scopes.declare(fn.Name.Name)
		}

		// The function block. Go puts the receiver, the parameters, the named
		// results and the body's top-level statements in this one block, so
		// walkStmts runs the body here instead of pushing a block of its own.
		walker.scopes.push()
		declareFields(walker.scopes, fn.Recv, fn.Type.Params, fn.Type.Results)
		walker.walkStmts(fn.Body.List)
	}

	return findings
}

func declareFields(scopes *scopeStack, lists ...*ast.FieldList) {
	for _, list := range lists {
		if list == nil {
			continue
		}
		for _, field := range list.List {
			for _, id := range field.Names {
				if id.Name == "_" {
					continue
				}
				scopes.declareAs(id.Name, originSignature)
			}
		}
	}
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "effective-go",
		Needs:    needs,
		Summary:  "an identifier that shadows an outer one, or a := that redeclares a name",
		Severity: "warning",
		Languages: []language.ID{
			language.Dart, language.TypeScript, language.JavaScript, language.Svelte,
			language.Python,
		},
	}
}
