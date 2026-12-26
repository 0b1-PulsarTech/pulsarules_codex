package testmirror

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/dartlayout"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

const (
	ID          = "missing-test-mirror"
	paramExempt = "exempt"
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
	const configFile = ".pulsarules.yaml"

	if ctx.Sources == nil {
		return nil
	}
	cfg, problems := analyzer.schema.Decode(ctx.Params(ID))
	exempt := cfg.exempt
	var findings []finding.Finding
	for _, problem := range problems {
		// A wrong-typed param stays silent here; load-time validation owns that report.
		if !strings.HasPrefix(problem, "invalid ") {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			configFile, 0, problem, "fix the exempt param",
		))
	}
	eligible := pass.ExtensionFilter(ctx, ID, cfg.extensions)
	findings = append(findings, analyzer.misplaced(ctx, eligible, exempt)...)
	pending := pendingMirrors(ctx, eligible, exempt)
	if len(pending) == 0 {
		return findings
	}
	covered := testPaths(ctx)
	for _, item := range pending {
		if covered.covers(item) {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			item.source, 1,
			fmt.Sprintf("no test at %s", item.mirror),
			"add the mirrored test file, or exempt the path",
		))
	}
	return findings
}

func pendingMirrors(
	ctx *pass.Context, eligible func(pass.FileChange) bool, exempt pass.Globs,
) []wanted {
	var pending []wanted
	ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if !eligible(fc) || fc.IsTest || fc.Generated || file.WithoutLogic ||
			exempt.Match(fc.Path) {
			return nil
		}
		if mirror, ok := mirrorOf(fc.Path, file); ok {
			pending = append(pending, wanted{source: fc.Path, mirror: mirror})
		}
		return nil
	})
	return pending
}

type wanted struct {
	source string
	mirror string
}

type tests struct {
	files map[string]bool
	dirs  map[string]bool
}

func (found tests) has(mirror string) bool {
	return found.files[mirror] || found.dirs[dartlayout.WithoutTestSuffix(mirror)] ||
		slices.ContainsFunc(scriptVariants(mirror), func(variant string) bool {
			return found.files[variant]
		})
}

func (found tests) covers(item wanted) bool {
	return found.has(item.mirror) || found.has(ownTest(item.source))
}

func testPaths(ctx *pass.Context) tests {
	found := tests{files: map[string]bool{}, dirs: map[string]bool{}}
	ctx.Sources.Walk(func(file, _ string) bool {
		if testfile.IsGoTest(file) || isPythonTest(file) || isScriptTest(file) {
			found.files[file] = true
		}
		if !dartlayout.IsTestFile(file) {
			return true
		}
		found.files[file] = true
		for dir := path.Dir(file); dir != "." && dir != "/"; dir = path.Dir(dir) {
			found.dirs[dir] = true
		}
		return true
	})
	return found
}

const needs = syntax.CapFunctions

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:        ID,
		Rule:      "dart-testing",
		Summary:   "a changed source file with no test at the mirrored path",
		Severity:  "warning",
		Schema:    schema(),
		Needs:     needs,
		Languages: []language.ID{language.Dart},
	}
}

func ownTest(file string) string {
	if !strings.HasSuffix(file, goSuffix) {
		return ""
	}
	return strings.TrimSuffix(file, goSuffix) + "_test.go"
}
