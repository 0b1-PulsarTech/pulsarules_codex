package controlflow

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/controlflow/mirror"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const forbidElseMessage = "else branch; return early, start from a default and override it " +
	"in one if, or use a switch expression"

func forbidSyntaxElses(
	fc pass.FileChange,
	file *syntax.File,
	reporter finding.Reporter,
	isMirrored bool,
) []finding.Finding {
	findings := make([]finding.Finding, 0, len(file.Elses))
	for _, branch := range file.Elses {
		findings = append(findings, reporter.At(
			fc.Path, branch.Line, forbidElseMessage,
			elseSuggestion(file, branch.Line, isMirrored),
		))
	}
	return findings
}

func elseSuggestion(file *syntax.File, line int, isMirrored bool) string {
	const generic = "invert the condition and return early, or assign a default first"
	idx := slices.IndexFunc(
		file.Twins,
		func(twin syntax.Twin) bool { return twin.ElseLine == line },
	)
	if !isMirrored || idx < 0 {
		return generic
	}
	advice, ok := mirror.Advise(file.Language, file.Twins[idx])
	if !ok {
		return generic
	}
	return advice.Suggestion
}

func exitSyntaxElses(
	fc pass.FileChange,
	file *syntax.File,
	reporter finding.Reporter,
) []finding.Finding {
	var findings []finding.Finding
	for _, branch := range file.Elses {
		if !branch.AfterExit {
			continue
		}
		findings = append(findings, reporter.At(
			fc.Path, branch.Line,
			"else after a branch that already returns, throws, breaks or continues; drop the else",
			"remove the else and dedent its body",
		))
	}
	return findings
}

func ForbidsElse(ctx *pass.Context, path string) bool {
	if !ctx.Config.Enabled(ID) || !ctx.Config.Enabled(mirror.ID) {
		return false
	}
	cfg, _ := schema().Decode(ctx.ParamsAt(ID, path))
	return cfg.isElseForbidden
}
