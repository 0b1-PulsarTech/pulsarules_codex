package singleuse

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func checkCandidate(
	ctx *pass.Context,
	provider declarationSource,
	decl declaration,
	reporter finding.Reporter,
) []finding.Finding {
	owner, ok := provider.SoleUser(ctx, decl)
	if !ok {
		return nil
	}
	hint := fmt.Sprintf("move the declaration inside %s", owner)
	if isParamDefault(ctx, decl, owner) {
		hint = "a parameter default cannot see a local: make it a static of the class"
	}
	hit := reporter.At(
		decl.File,
		decl.Line,
		fmt.Sprintf("%s is referenced only inside %s", decl.Name, owner),
		hint,
	)
	hit.Symbol = decl.Name
	return []finding.Finding{hit}
}
