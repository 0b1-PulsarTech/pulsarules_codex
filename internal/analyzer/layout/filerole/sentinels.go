package filerole

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (analyzer *Analyzer) sentinelHits(
	fc pass.FileChange, file *syntax.File, site unitSite,
) []finding.Finding {
	if !site.active[roleErrors] || site.home == roleErrors {
		return nil
	}
	var findings []finding.Finding
	for _, decl := range file.Declarations {
		if !strings.HasPrefix(decl.Name, "Err") || !isErrorCtor(decl.Ctor) {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			fc.Path, decl.Line,
			fmt.Sprintf("sentinel %s is declared outside errors%s", decl.Name, site.extension),
			"move the sentinel error to errors"+site.extension,
		))
	}
	return findings
}

func isErrorCtor(ctor string) bool {
	return ctor == "errors.New" || strings.HasSuffix(ctor, "Error") ||
		strings.HasSuffix(ctor, "Exception")
}
