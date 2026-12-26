package pass

import (
	"go/ast"
	"go/parser"
	"go/token"
	"iter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (ctx *Context) EachSource(
	eligible func(fc FileChange) bool,
	check func(fc FileChange, src []byte) []finding.Finding,
) []finding.Finding {
	if ctx.Sources == nil {
		return nil
	}
	var findings []finding.Finding
	for _, fc := range ctx.ChangedFiles {
		// Changed files arrive from git as whole paths, with no walk to prune them.
		if !eligible(fc) || ctx.Skips.SkipsPath(fc.Path) {
			continue
		}
		src, ok := ctx.Sources.Read(fc.Path)
		if !ok {
			continue
		}
		findings = append(findings, check(fc, src)...)
	}
	return findings
}

func (ctx *Context) EachGoFile(
	check func(fc FileChange, fset *token.FileSet, file *ast.File) []finding.Finding,
) []finding.Finding {
	isGo := func(fc FileChange) bool { return fc.Extension == ".go" }
	// Each tree is parsed for one check and dropped, so no run holds the trees of every file.
	return ctx.EachSource(isGo, func(fc FileChange, src []byte) []finding.Finding {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, fc.Path, src, parser.ParseComments)
		if err != nil {
			return nil
		}
		return check(fc, fset, file)
	})
}

func (ctx *Context) EachSyntaxFile(
	check func(fc FileChange, file *syntax.File) []finding.Finding,
) []finding.Finding {
	return ctx.EachUnit(0, check)
}

func (ctx *Context) repoCache() *syntax.Cache {
	ctx.repo.once.Do(func() {
		ctx.repo.units = ctx.Syntax
		if ctx.RepoSyntax != nil {
			ctx.repo.units = ctx.RepoSyntax()
		}
	})
	return ctx.repo.units
}

func (ctx *Context) RepoUnitsPartial() bool {
	return ctx.repoCache().Partial()
}

func usable(file *syntax.File, needs syntax.Caps) bool {
	return file.Caps.Has(needs) && (file.ParseError == "" || needs.SurvivesParseError())
}

func (ctx *Context) RepoUnits(needs syntax.Caps) iter.Seq[*syntax.File] {
	return func(yield func(*syntax.File) bool) {
		for file := range ctx.repoCache().Files() {
			if !usable(file, needs) {
				continue
			}
			if !yield(file) {
				return
			}
		}
	}
}

func (ctx *Context) UnitsAt(paths []string, needs syntax.Caps) iter.Seq[*syntax.File] {
	return func(yield func(*syntax.File) bool) {
		units := ctx.Syntax
		if ctx.PathSyntax != nil {
			units = ctx.PathSyntax(paths)
		}
		for _, path := range paths {
			file, ok := units.Get(path)
			if !ok || !usable(file, needs) {
				continue
			}
			if !yield(file) {
				return
			}
		}
	}
}

func (ctx *Context) EachUnit(
	needs syntax.Caps,
	check func(fc FileChange, file *syntax.File) []finding.Finding,
) []finding.Finding {
	var findings []finding.Finding
	for _, fc := range ctx.ChangedFiles {
		if ctx.Skips.SkipsPath(fc.Path) {
			continue
		}
		file, ok := ctx.Syntax.Get(fc.Path)
		if !ok || !file.Caps.Has(needs) ||
			(file.ParseError != "" && !needs.SurvivesParseError()) {
			continue
		}
		kept, _ := file.Trimmed()
		findings = append(findings, check(fc, kept)...)
	}
	return findings
}
