package housefunction

import (
	"cmp"
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID                = "house-function"
	paramHomes        = "homes"
	needs             = syntax.CapFunctions | syntax.CapNames
	defaultSuggestion = "import it from there, or rename this one if it does something else"
)

type Analyzer struct{ reporter finding.Reporter }

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, problems := schema().Decode(ctx.Params(ID))
	if len(problems) > 0 {
		found := make([]finding.Finding, 0, len(problems))
		for _, problem := range problems {
			found = append(found, analyzer.problem(problem))
		}
		return found
	}
	if len(cfg.homes) == 0 || ctx.Sources == nil {
		return nil
	}
	homes, homeProblems := loadHomes(ctx, cfg.homes)
	found := make([]finding.Finding, 0, len(homeProblems))
	for _, problem := range homeProblems {
		found = append(found, analyzer.problem(problem))
	}
	return append(found, ctx.EachUnit(
		needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			return analyzer.checkFile(fc, file, homes)
		},
	)...)
}

func (analyzer *Analyzer) problem(text string) finding.Finding {
	const configFile = ".pulsarules.yaml"
	found := analyzer.reporter.At(configFile, 0, text, "fix the param in "+configFile)
	found.Severity = finding.SeverityWarning
	return found
}

func (analyzer *Analyzer) checkFile(
	fc pass.FileChange, file *syntax.File, homes []home,
) []finding.Finding {
	if fc.Generated || inAnyHome(fc.Path, homes) {
		return nil
	}
	family := familyOf(file.Language)
	var found []finding.Finding
	for _, fn := range namedFunctions(file) {
		key := exportKey{family: family, name: fn.Name}
		for _, loaded := range homes {
			if loaded.entry.Allows(fc.Path) {
				continue
			}
			homePath, ok := loaded.exports[key]
			if !ok {
				continue
			}
			found = append(found, analyzer.reporter.At(
				fc.Path,
				fn.Line,
				fmt.Sprintf("func %s is already exported by %s", fn.Name, homePath),
				cmp.Or(loaded.entry.Message, defaultSuggestion),
			))
			break
		}
	}
	return found
}

func inAnyHome(path string, homes []home) bool {
	for _, loaded := range homes {
		if loaded.contains(path) {
			return true
		}
	}
	return false
}

func namedFunctions(file *syntax.File) []syntax.Function {
	found := make([]syntax.Function, 0, len(file.Functions))
	for _, fn := range file.Functions {
		switch fn.Kind {
		case syntax.FuncFunction:
			found = append(found, fn)
		case syntax.FuncClosure:
			if _, ok := namedBinding(file, fn); ok {
				found = append(found, fn)
			}
		}
	}
	return found
}

func namedBinding(file *syntax.File, fn syntax.Function) (syntax.Name, bool) {
	for _, name := range file.Names {
		if name.Name == fn.Name && name.Line == fn.Line &&
			(name.Kind == syntax.NameConstant || name.Kind == syntax.NameVariable) {
			return name, true
		}
	}
	return syntax.Name{}, false
}

func exportedFunction(file *syntax.File, fn syntax.Function) bool {
	if fn.Kind == syntax.FuncClosure {
		name, ok := namedBinding(file, fn)
		return ok && name.Exported
	}
	for _, name := range file.Names {
		if name.Name != fn.Name || name.Line != fn.Line {
			continue
		}
		return name.Exported && name.Kind == syntax.NameFunction
	}
	return false
}

func familyOf(id language.ID) language.ID {
	if id.IsScriptFamily() {
		return language.TypeScript
	}
	return id
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "minimalism",
		Summary:  "a local function that repeats one a configured home module already exports",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs,
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
