package forbiddenimport

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID              = "forbidden-import"
	paramImports    = "imports"
	paramAllowOnly  = "allow_only"
	paramAllowTests = "allow_tests"
	needs           = syntax.CapImports

	defaultSuggestion = "drop the import; the go-strict rule names the replacement"
	goStandardLibrary = "$gostd"
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		cfg, _ := schema().Decode(ctx.ParamsAt(ID, fc.Path))
		if fc.Generated || fc.WithTestSupport(cfg.testSupport).IsTest && cfg.isTestAllowed {
			return nil
		}
		return analyzer.checkFile(fc, file, cfg)
	})
}

func (analyzer *Analyzer) checkFile(
	fc pass.FileChange, file *syntax.File, cfg settings,
) []finding.Finding {
	const (
		quotes         = "\"'`"
		unlistedAdvice = "drop the import, or add its path to allow_only"
	)
	findings := make([]finding.Finding, 0, len(file.Imports))
	for _, spec := range file.Imports {
		got := strings.Trim(spec.Literal, quotes)
		idx := slices.IndexFunc(cfg.imports, func(entry banlist.Entry) bool {
			return !entry.Allows(fc.Path) && isWithin(got, entry.Name, file.Language)
		})
		var message, suggestion string
		switch {
		case idx >= 0:
			message = fmt.Sprintf("import %q is forbidden in this project", got)
			suggestion = cmp.Or(cfg.imports[idx].Message, defaultSuggestion)
		case len(cfg.allowOnly) > 0 && !isListed(got, file.Language, cfg.allowOnly):
			message = fmt.Sprintf("import %q is not on the allow list of this project", got)
			suggestion = unlistedAdvice
		default:
			continue
		}
		findings = append(findings, analyzer.reporter.At(fc.Path, spec.Line, message, suggestion))
	}
	return findings
}

func isWithin(path, root string, lang language.ID) bool {
	separator := "/"
	if lang == language.Python {
		separator = "."
	}
	return path == root || strings.HasPrefix(path, root+separator)
}

func isRelative(path string, lang language.ID) bool {
	// Dart writes a relative URI with no scheme: every other one is dart: or package:.
	return strings.HasPrefix(path, ".") || lang == language.Dart && !strings.Contains(path, ":")
}

func isListed(path string, lang language.ID, allowed []string) bool {
	if isRelative(path, lang) {
		return true
	}
	return slices.ContainsFunc(allowed, func(root string) bool {
		if root != goStandardLibrary {
			return isWithin(path, root, lang)
		}
		// Go keeps dotless first path elements for the standard library.
		first, _, _ := strings.Cut(path, "/")
		return lang == language.Go && !strings.Contains(first, ".")
	})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "go-strict",
		Summary:  "an import of a path the project forbids",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs,
	}
}
