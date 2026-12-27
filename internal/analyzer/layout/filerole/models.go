package filerole

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const unitCaps = syntax.CapNames | syntax.CapDeclarations | syntax.CapComments

func unitLanguages() []language.ID {
	return []language.ID{
		language.Go, language.Dart, language.TypeScript, language.JavaScript, language.Python,
	}
}

func (analyzer *Analyzer) checkUnits(
	ctx *pass.Context, active map[string]bool, minFiles int,
) []finding.Finding {
	if !active[roleModels] && !active[rolePorts] && !active[roleErrors] {
		return nil
	}
	counts := make(map[language.ID]map[string]int, len(unitLanguages()))
	for _, lang := range unitLanguages() {
		counts[lang] = sourceCounts(ctx, lang)
	}
	var constraints map[siteKey]map[string]bool
	if active[rolePorts] {
		constraints = packageConstraints(ctx)
	}
	return ctx.EachUnit(
		unitCaps,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			lang := language.ForExtension(fc.Extension).ID
			dir := path.Dir(filepath.ToSlash(fc.Path))
			extension := path.Ext(fc.Path)
			home := strings.TrimSuffix(path.Base(fc.Path), extension)
			if !slices.Contains(unitLanguages(), lang) || fc.IsTest || fc.Generated ||
				counts[lang][dir] < minFiles {
				return nil
			}
			site := unitSite{
				active: active, home: home, extension: extension,
				constraints: constraints[siteKey{dir, lang}],
			}
			return analyzer.unitHits(fc, file, site)
		},
	)
}

type unitSite struct {
	active          map[string]bool
	constraints     map[string]bool
	home, extension string
}

func (analyzer *Analyzer) unitHits(
	fc pass.FileChange, file *syntax.File, site unitSite,
) []finding.Finding {
	structs := structNames(file)
	var findings []finding.Finding
	for _, name := range file.Names {
		if name.Kind != syntax.NameType || name.Local {
			continue
		}
		if site.active[roleModels] && site.home != roleModels && hasModelSuffix(name.Name) &&
			!name.Alias {
			findings = append(findings, analyzer.modelHit(fc, name, structs[name.Name], site))
		}
		if site.active[rolePorts] && site.home != rolePorts && name.Interface && !name.Alias &&
			!site.constraints[name.Name] && (!name.Implicit || file.Language != language.Go) {
			findings = append(findings, analyzer.reporter.At(
				fc.Path, name.Line,
				fmt.Sprintf("interface %s is declared outside ports%s", name.Name, site.extension),
				"move the interface to ports"+site.extension,
			))
		}
	}
	return append(findings, analyzer.sentinelHits(fc, file, site)...)
}

func (analyzer *Analyzer) modelHit(
	fc pass.FileChange, name syntax.Name, isStruct bool, site unitSite,
) finding.Finding {
	noun := "type"
	if isStruct {
		noun = "struct"
	}
	return analyzer.reporter.At(
		fc.Path, name.Line,
		fmt.Sprintf("%s %s is declared outside models%s", noun, name.Name, site.extension),
		fmt.Sprintf("move the request, response or DTO %s to models%s", noun, site.extension),
	)
}

func structNames(file *syntax.File) map[string]bool {
	structs := make(map[string]bool, len(file.Shapes))
	for _, shape := range file.Shapes {
		structs[shape.Name] = shape.Kind == syntax.ShapeStruct
	}
	return structs
}

func hasModelSuffix(name string) bool {
	return strings.HasSuffix(name, "Request") || strings.HasSuffix(name, "Response") ||
		strings.HasSuffix(name, "DTO")
}
