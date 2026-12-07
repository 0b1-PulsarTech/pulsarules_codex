package flagparam

import (
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

type literalSite struct {
	signatureKey
	pos int
}

func literalSites(ctx *pass.Context, support pass.Globs) map[literalSite]bool {
	classifier := testfile.Defaults()
	sites := map[literalSite]bool{}
	for file := range ctx.RepoUnits(syntax.CapCalls) {
		if classifier.IsTest(file.Path) || support.Match(filepath.ToSlash(file.Path)) {
			continue
		}
		for _, call := range file.Calls {
			var positional []syntax.Arg
			for _, arg := range call.Args {
				if arg.Key == "" {
					positional = append(positional, arg)
				}
			}
			for pos, arg := range positional {
				if arg.Bool {
					sites[literalSite{signatureKey{file.Language, call.Name, len(positional)}, pos}] = true
				}
			}
		}
	}
	return sites
}
