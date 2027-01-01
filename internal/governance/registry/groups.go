package registry

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/cliexit"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comment/expiry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comment/nolint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/commitauthor"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/commitorder"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/commitsize"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/generatedingit"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/historyleak"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/lintconfig"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/rootcommit"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comparison/samesides"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/controlflow/mirroredif"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/controlflow/unreachable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/assertionposition"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/forbiddencall"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/forbiddenimport"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/housefunction"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/mixedreceiver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/unusedexport"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/formatdrift"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/document/markdownlink"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/document/staledoc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/duplication/clone"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/gomodfile/buildtag"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/gomodfile/siblingreplace"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/gomodfile/version"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layout/eachkey"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layout/effectassign"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layout/filerole"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layout/rawelement"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layout/topdirs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/naming/typecollision"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/repo/agentfiles"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/repo/foreignsource"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/repo/overridereason"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/sqlfile/lockorder"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/sqlfile/migrationdml"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/sqlfile/ordertiebreak"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/sqlfile/tablefile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/transport/grpccode"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/transport/httptimeout"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/transport/urlescape"
)

func historySpecs() []entry {
	return []entry{
		viaDeps(commitsize.Describe(), GateStatic, func(deps Deps) pass.Analyzer {
			return commitsize.NewAnalyzer(deps.Repo, deps.History)
		}),
		viaDeps(commitauthor.Describe(), GateStatic, func(deps Deps) pass.Analyzer {
			return commitauthor.NewAnalyzer(deps.Repo, deps.History)
		}),
		viaDeps(commitorder.Describe(), GateHistory, func(deps Deps) pass.Analyzer {
			return commitorder.NewAnalyzer(deps.Repo, deps.History)
		}),
		viaDeps(historyleak.Describe(), GateHistory, func(deps Deps) pass.Analyzer {
			return historyleak.NewAnalyzer(deps.Repo, deps.History)
		}),
		viaDeps(rootcommit.Describe(), GateHistory, func(deps Deps) pass.Analyzer {
			return rootcommit.NewAnalyzer(deps.Repo)
		}),
		viaDeps(generatedingit.Describe(), GateStatic, func(deps Deps) pass.Analyzer {
			return generatedingit.NewAnalyzer(deps.Repo, deps.History)
		}),
	}
}

func toolingSpecs() []entry {
	return []entry{
		plain(version.Describe(), GateStatic, version.NewAnalyzer),
		plain(nolint.Describe(), GateStatic, nolint.NewAnalyzer),
		plain(expiry.Describe(), GateStatic, expiry.NewAnalyzer),
		viaDeps(lintconfig.Describe(), GateStatic, func(deps Deps) pass.Analyzer {
			return lintconfig.NewAnalyzer(deps.Repo).
				WithSchemas(schemaLookup(paramSchemas())).
				WithSeverities(defaultSeverity)
		}),
		plain(buildtag.Describe(), GateStatic, buildtag.NewAnalyzer),
		plain(siblingreplace.Describe(), GateArch, siblingreplace.NewAnalyzer),
		plain(formatdrift.Describe(), GateArch, formatdrift.NewAnalyzer),
	}
}

func infraSpecs() []entry {
	return []entry{
		plain(grpccode.Describe(), GateStatic, grpccode.NewAnalyzer),
		plain(httptimeout.Describe(), GateStatic, httptimeout.NewAnalyzer),
		plain(urlescape.Describe(), GateStatic, urlescape.NewAnalyzer),
		plain(migrationdml.Describe(), GateStatic, migrationdml.NewAnalyzer),
		plain(ordertiebreak.Describe(), GateStatic, ordertiebreak.NewAnalyzer),
		plain(lockorder.Describe(), GateStatic, lockorder.NewAnalyzer),
		plain(tablefile.Describe(), GateStatic, tablefile.NewAnalyzer),
	}
}

func repoSpecs() []entry {
	return []entry{
		viaDeps(agentfiles.Describe(), GateStatic, func(deps Deps) pass.Analyzer {
			return agentfiles.NewAnalyzer(deps.Repo)
		}),
		viaDeps(foreignsource.Describe(), GateStatic, func(deps Deps) pass.Analyzer {
			return foreignsource.NewAnalyzer(deps.Repo)
		}),
		viaDeps(overridereason.Describe(), GateStatic, func(Deps) pass.Analyzer {
			return overridereason.NewAnalyzer(defaultSeverity)
		}),
		plain(markdownlink.Describe(), GateStatic, markdownlink.NewAnalyzer),
		viaDeps(staledoc.Describe(), GateArch, func(deps Deps) pass.Analyzer {
			return staledoc.NewAnalyzer(deps.IsInstalled)
		}),
	}
}

func layoutSpecs() []entry {
	return []entry{
		plain(topdirs.Describe(), GateStatic, topdirs.NewAnalyzer),
		plain(rawelement.Describe(), GateStatic, rawelement.NewAnalyzer),
		plain(eachkey.Describe(), GateStatic, eachkey.NewAnalyzer),
		plain(effectassign.Describe(), GateStatic, effectassign.NewAnalyzer),
	}
}

func cliSpecs() []entry {
	return []entry{
		plain(cliexit.Describe(), GateStatic, cliexit.NewAnalyzer),
	}
}

func strictSpecs() []entry {
	return []entry{
		plain(forbiddenimport.Describe(), GateStatic, forbiddenimport.NewAnalyzer),
		plain(forbiddencall.Describe(), GateStatic, forbiddencall.NewAnalyzer),
		plain(housefunction.Describe(), GateStatic, housefunction.NewAnalyzer),
		plain(filerole.Describe(), GateArch, filerole.NewAnalyzer),
		plain(assertionposition.Describe(), GateStatic, assertionposition.NewAnalyzer),
		plain(unusedexport.Describe(), GateArch, unusedexport.NewAnalyzer),
	}
}

func clonesSpecs() []entry {
	return []entry{
		plain(clone.Describe(), GateArch, clone.NewAnalyzer),
		plain(typecollision.Describe(), GateArch, typecollision.NewAnalyzer),
	}
}

func lateStyleSpecs() []entry {
	return append(
		instrumentationSpecs(),
		plain(samesides.Describe(), GateStatic, samesides.NewAnalyzer),
		plain(unreachable.Describe(), GateStatic, unreachable.NewAnalyzer),
		plain(mixedreceiver.Describe(), GateArch, mixedreceiver.NewAnalyzer),
		plain(mirroredif.Describe(), GateStatic, mirroredif.NewAnalyzer),
	)
}
