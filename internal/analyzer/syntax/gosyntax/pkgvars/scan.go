package pkgvars

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

const (
	ExemptEmbed      = "embed"
	ExemptSentinel   = "sentinel"
	ExemptAssertion  = "assertion"
	ExemptLogger     = "logger"
	ExemptEnum       = "enum"
	ExemptReassigned = "reassigned"
	ExemptRepeat     = "repeat"
)

type fileScan struct {
	fset     *token.FileSet
	file     *ast.File
	assigned map[string]bool
	rebound  map[string]bool
	imports  map[string]bool
	types    map[string]bool
	errFuncs map[string]bool
	imported map[string]map[string]bool
	embeds   []*ast.CommentGroup
	enums    map[string]bool
}

func Collect(
	fset *token.FileSet, path string, file *ast.File, pkg Package,
) []syntax.Declaration {
	imports := goast.AllImportNames(file)
	scan := fileScan{
		fset:     fset,
		file:     file,
		imports:  imports,
		types:    pkg.types,
		errFuncs: pkg.errFuncs,
		rebound:  pkg.rebound,
		imported: pkg.imported,
		embeds:   embedGroups(file),
		enums:    enumNames(file, imports, pkg.consts),
	}
	if testfile.IsGoTest(path) {
		scan.assigned = pkg.assigned
	}
	return scan.run()
}

func (scan fileScan) run() []syntax.Declaration {
	var out []syntax.Declaration
	prevEnd := token.NoPos
	for _, decl := range scan.file.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.VAR {
			out = append(out, scan.genDecls(gen, prevEnd)...)
		}
		prevEnd = decl.End()
	}
	return out
}

func (scan fileScan) genDecls(gen *ast.GenDecl, declPrevEnd token.Pos) []syntax.Declaration {
	var out []syntax.Declaration
	prevEnd, specPos := declPrevEnd, gen.Pos()
	if gen.Lparen.IsValid() {
		prevEnd = gen.Lparen
	}
	for _, spec := range gen.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		if gen.Lparen.IsValid() {
			specPos = vs.Pos()
		}
		out = append(out, scan.specDecls(vs, scan.hasEmbed(prevEnd, specPos))...)
		prevEnd = vs.End()
	}
	return out
}

func (scan fileScan) specDecls(vs *ast.ValueSpec, embedded bool) []syntax.Declaration {
	out := make([]syntax.Declaration, 0, len(vs.Names))
	blankReported := false
	for idx, name := range vs.Names {
		reason := ExemptEmbed
		if !embedded {
			reason = scan.exemptReason(vs, idx)
		}
		isBlank := name.Name == "_"
		if reason == "" && isBlank {
			if blankReported {
				reason = ExemptRepeat
			}
			blankReported = true
		}
		decl := syntax.Declaration{
			Name:    name.Name,
			Kind:    "var",
			Line:    scan.fset.Position(name.Pos()).Line,
			Private: !ast.IsExported(name.Name),
			Exempt:  reason,
		}
		if isBlank {
			decl.Assertion = assertionHint(vs)
		}
		out = append(out, decl)
	}
	return out
}

func (scan fileScan) exemptReason(vs *ast.ValueSpec, idx int) string {
	if scan.isSpecExempt(vs, idx) {
		return ExemptSentinel
	}
	name := vs.Names[idx].Name
	switch {
	case name != "_" && !scan.rebound[name] && scan.isLogger(vs, idx):
		return ExemptLogger
	case name != "_" && scan.assigned[name]:
		return ExemptReassigned
	case name != "_" && scan.enums[name]:
		return ExemptEnum
	case name != "_":
		return ""
	case len(vs.Values) == len(vs.Names) && scan.isConversionOrComposite(vs.Values[idx]):
		return ExemptAssertion
	case len(vs.Values) != len(vs.Names) && (scan.isAssertion(vs) || hasNamedSibling(vs)):
		return ExemptAssertion
	}
	return ""
}

func assertionHint(vs *ast.ValueSpec) string {
	if len(vs.Values) != 1 {
		return ""
	}
	call, ok := ast.Unparen(vs.Values[0]).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return ""
	}
	if _, isSel := ast.Unparen(call.Fun).(*ast.SelectorExpr); !isSel {
		return ""
	}
	return "var _ " + types.ExprString(call.Fun) + " = " + types.ExprString(call.Args[0])
}

func hasNamedSibling(vs *ast.ValueSpec) bool {
	for _, name := range vs.Names {
		if name.Name != "_" {
			return true
		}
	}
	return false
}
