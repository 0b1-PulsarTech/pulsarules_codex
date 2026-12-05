package version

import (
	"fmt"
	"path"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const ID = "go-mod-version"

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatProject),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	isManifest := func(fc pass.FileChange) bool { return analyzer.handler(fc.Path) != nil }
	return ctx.EachSource(isManifest, func(fc pass.FileChange, src []byte) []finding.Finding {
		return analyzer.handler(fc.Path)(fc.Path, src)
	})
}

func (analyzer *Analyzer) handler(file string) func(string, []byte) []finding.Finding {
	switch path.Base(file) {
	case "go.mod":
		return analyzer.goMod
	case "pubspec.yaml":
		return analyzer.pubspec
	case "package.json":
		return analyzer.packageJSON
	case "pyproject.toml":
		return analyzer.pyproject
	}
	return nil
}

func (analyzer *Analyzer) goMod(file string, src []byte) []finding.Finding {
	mod, err := modfile.Parse(file, src, nil)
	if err != nil {
		return analyzer.unparsable(file, err)
	}
	return analyzer.check(file, mod)
}

func (analyzer *Analyzer) check(file string, mod *modfile.File) []finding.Finding {
	var findings []finding.Finding
	if mod.Go != nil && strings.Count(mod.Go.Version, ".") >= 2 {
		findings = append(findings, analyzer.reporter.At(
			file, mod.Go.Syntax.Start.Line,
			fmt.Sprintf("go directive %s pins a patch version", mod.Go.Version),
			"write the minor version only (go 1.N) and upgrade the installed Go instead",
		))
	}
	if mod.Toolchain != nil {
		findings = append(findings, analyzer.reporter.At(
			file, mod.Toolchain.Syntax.Start.Line,
			fmt.Sprintf("toolchain directive %s pins a toolchain", mod.Toolchain.Name),
			"delete the toolchain line and upgrade the installed Go instead",
		))
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "build",
		Summary:  "a go directive with a patch version",
		Severity: "warning",
	}
}
