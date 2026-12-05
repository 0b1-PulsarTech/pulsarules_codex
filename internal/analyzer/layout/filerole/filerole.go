package filerole

import (
	"fmt"
	"go/ast"
	"path"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID            = "file-role"
	paramRoles    = "roles"
	paramMinFiles = "min_files"
)

type Analyzer struct {
	schema   pass.Schema[settings]
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		schema:   schema(),
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := analyzer.schema.Decode(ctx.Params(ID))
	active, unknown := readRoles(cfg.roles)
	var findings []finding.Finding
	if len(ctx.ChangedFiles) > 0 {
		for _, name := range unknown {
			findings = append(findings, analyzer.reporter.At(
				"", 0, fmt.Sprintf("unknown file role %q", name),
				"use ports, errors or models in the file-role roles param",
			))
		}
	}
	if len(active) == 0 || ctx.Sources == nil {
		return findings
	}
	minFiles := cfg.minFiles
	findings = append(findings, analyzer.checkScripts(ctx, active, minFiles)...)
	counts := sourceCounts(ctx, language.Go)
	return append(findings, ctx.EachGoFile(
		func(fc pass.FileChange, file *ast.File) []finding.Finding {
			dir := path.Dir(filepath.ToSlash(fc.Path))
			if fc.IsTest || fc.Generated || counts[dir] < minFiles {
				return nil
			}
			check := fileCheck{
				fset: ctx.ASTCache.FileSet(), fc: fc, active: active,
				known: packageConstraints(ctx, dir, file),
			}
			return analyzer.checkFile(check, file)
		},
	)...)
}

func sourceCounts(ctx *pass.Context, lang language.ID) map[string]int {
	counts := make(map[string]int)
	ctx.Sources.Walk(func(file string, ext string) bool {
		file = filepath.ToSlash(file)
		if language.ForExtension(ext).ID == lang && !ctx.TestClassifier.IsTest(file) {
			counts[path.Dir(file)]++
		}
		return true
	})
	return counts
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:        ID,
		Rule:      "go-strict",
		Summary:   "a non-test declaration outside the file its role names",
		Severity:  "warning",
		Schema:    schema(),
		Needs:     scriptCaps,
		Languages: scriptLanguages(),
	}
}
