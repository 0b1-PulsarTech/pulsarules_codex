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

func modelLanguages() []language.ID {
	return []language.ID{language.Dart, language.TypeScript, language.Python}
}

func (analyzer *Analyzer) checkModels(
	ctx *pass.Context, active map[string]bool, minFiles int,
) []finding.Finding {
	if !active[roleModels] {
		return nil
	}
	counts := make(map[language.ID]map[string]int, len(modelLanguages()))
	for _, lang := range modelLanguages() {
		counts[lang] = sourceCounts(ctx, lang)
	}
	return ctx.EachUnit(
		syntax.CapNames,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			lang := language.ForExtension(fc.Extension).ID
			dir := path.Dir(filepath.ToSlash(fc.Path))
			extension := path.Ext(fc.Path)
			home := strings.TrimSuffix(path.Base(fc.Path), extension)
			if !slices.Contains(modelLanguages(), lang) || fc.IsTest || fc.Generated ||
				counts[lang][dir] < minFiles || home == roleModels {
				return nil
			}
			return analyzer.modelHits(fc, file, extension)
		},
	)
}

func (analyzer *Analyzer) modelHits(
	fc pass.FileChange, file *syntax.File, extension string,
) []finding.Finding {
	var findings []finding.Finding
	for _, name := range file.Names {
		if name.Kind != syntax.NameType || !hasModelSuffix(name.Name) {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			fc.Path, name.Line,
			fmt.Sprintf("type %s is declared outside models%s", name.Name, extension),
			"move the request, response or DTO type to models"+extension,
		))
	}
	return findings
}
