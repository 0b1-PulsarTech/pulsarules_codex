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

const scriptCaps = syntax.CapNames | syntax.CapDeclarations

func scriptLanguages() []language.ID {
	return []language.ID{
		language.Dart, language.TypeScript, language.JavaScript, language.Python,
	}
}

func (analyzer *Analyzer) checkScripts(
	ctx *pass.Context, active map[string]bool, minFiles int,
) []finding.Finding {
	if !active[roleModels] && !active[rolePorts] && !active[roleErrors] {
		return nil
	}
	counts := make(map[language.ID]map[string]int, len(scriptLanguages()))
	for _, lang := range scriptLanguages() {
		counts[lang] = sourceCounts(ctx, lang)
	}
	return ctx.EachUnit(
		scriptCaps,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			lang := language.ForExtension(fc.Extension).ID
			dir := path.Dir(filepath.ToSlash(fc.Path))
			extension := path.Ext(fc.Path)
			home := strings.TrimSuffix(path.Base(fc.Path), extension)
			if !slices.Contains(scriptLanguages(), lang) || fc.IsTest || fc.Generated ||
				counts[lang][dir] < minFiles {
				return nil
			}
			return analyzer.scriptHits(fc, file, scriptSite{active, home, extension})
		},
	)
}

type scriptSite struct {
	active          map[string]bool
	home, extension string
}

func (analyzer *Analyzer) scriptHits(
	fc pass.FileChange, file *syntax.File, site scriptSite,
) []finding.Finding {
	var findings []finding.Finding
	for _, name := range file.Names {
		if name.Kind != syntax.NameType {
			continue
		}
		if site.active[roleModels] && site.home != roleModels && hasModelSuffix(name.Name) {
			findings = append(findings, analyzer.reporter.At(
				fc.Path, name.Line,
				fmt.Sprintf("type %s is declared outside models%s", name.Name, site.extension),
				"move the request, response or DTO type to models"+site.extension,
			))
		}
		if site.active[rolePorts] && site.home != rolePorts && name.Interface {
			findings = append(findings, analyzer.reporter.At(
				fc.Path, name.Line,
				fmt.Sprintf("interface %s is declared outside ports%s", name.Name, site.extension),
				"move the interface to ports"+site.extension,
			))
		}
	}
	return append(findings, analyzer.sentinelHits(fc, file, site)...)
}
