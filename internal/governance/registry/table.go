package registry

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/arch"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/character"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comment/banner"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comment/blocksize"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comment/bodyheader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comment/doc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comment/narration"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comment/simplification"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comment/testdoc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comment/trackerref"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comment/workaround"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/branch"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/message"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/movepurity"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comparison/fieldchain"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/complexity"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/concurrency/clock"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/concurrency/fanoutsend"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/concurrency/loopexit"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/concurrency/subscription"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/controlflow"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/controlflow/loopdefer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/controlflow/maporderleak"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/interfacegroup"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/packagevar"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/shadowing"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/singleuse"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/strayoutput"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/typeescape"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/errorflow"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/errorflow/deferredcommit"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/errorflow/emptywrap"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/errorflow/errortextmatch"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/errorflow/messageshape"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layout/crosssrc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layout/filecount"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layout/filesize"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layout/importgroup"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layout/testmirror"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/naming/denylist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/naming/dirname"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/naming/identifier"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/naming/singleletter"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/naming/toolref"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/repo/gitinitbranch"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/security/pproflabel"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/security/secretlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/signature/flagparam"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/signature/namedreturns"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/signature/resultcount"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/signature/variadicindex"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntaxreport"
)

func specs() []entry {
	// Run order is table order; ordering and dedupe of the results is a pipeline transform.
	content := grouped("Content analyzers", contentSpecs())
	rest := slices.Concat(grouped("Style analyzers", styleSpecs()), grouped(
		"Architecture analyzers", []entry{
			plain(arch.DescribeBoundary(), GateArch, arch.NewPackageBoundaryAnalyzer),
			plain(arch.DescribeCycle(), GateArch, arch.NewImportCycleAnalyzer),
		}),
		grouped("History analyzers", historySpecs()),
		grouped("Tooling analyzers", toolingSpecs()),
		grouped("Infra analyzers", infraSpecs()),
		grouped("Repo analyzers", repoSpecs()),
		grouped("Layout analyzers", layoutSpecs()),
		grouped("CLI analyzers", cliSpecs()),
		grouped("Strict analyzers", strictSpecs()),
		grouped("Clones analyzers", clonesSpecs()))
	reports := grouped("Syntax analyzers", syntaxSpecs(syntaxNeeds(content, rest)))
	return slices.Concat(content, reports, rest)
}

func syntaxNeeds(tables ...[]entry) []syntaxreport.Need {
	var descriptors []pass.Descriptor
	for _, table := range tables {
		for _, spec := range table {
			descriptors = append(descriptors, spec.Descriptor)
		}
	}
	return syntaxreport.NeedsOf(descriptors)
}

func contentSpecs() []entry {
	return []entry{
		plain(filesize.Describe(), GateStatic, filesize.NewAnalyzer),
		plain(character.DescribeText(), GateStatic, character.NewTextAnalyzer),
		plain(character.DescribeTypographic(), GateStatic, character.NewTypographicAnalyzer),
		plain(importgroup.Describe(), GateStatic, importgroup.NewAnalyzer),
		plain(identifier.Describe(), GateStatic, identifier.NewAnalyzer),
		plain(banner.Describe(), GateStatic, banner.NewAnalyzer),
		plain(blocksize.Describe(), GateStatic, blocksize.NewAnalyzer),
		plain(simplification.Describe(), GateStatic, simplification.NewAnalyzer),
		viaDeps(message.Describe(), GateStatic, func(deps Deps) pass.Analyzer {
			return message.NewAnalyzer(deps.Emoji).WithRange(deps.Repo, deps.History)
		}),
		viaDeps(movepurity.Describe(), GateStatic, func(deps Deps) pass.Analyzer {
			return movepurity.NewAnalyzer(deps.Repo)
		}),
		plain(narration.Describe(), GateStatic, narration.NewAnalyzer),
		plain(workaround.Describe(), GateStatic, workaround.NewAnalyzer),
		plain(trackerref.Describe(), GateStatic, trackerref.NewAnalyzer),
		// Full-only gate, which the pre-push hook's history run includes. A branch name is not a
		// property of a staged change, so gating a commit on it would block work that a
		// rename before pushing fixes.
		viaDeps(branch.Describe(), GateFullOnly, func(deps Deps) pass.Analyzer {
			return branch.NewAnalyzer(deps.Repo)
		}),
		viaDeps(golangcilint.Describe(), GateLint, func(deps Deps) pass.Analyzer {
			return golangcilint.NewAnalyzer(golangcilint.ID, deps.Linter)
		}),
		hide(viaDeps(command.Describe(), GateFullOnly, func(deps Deps) pass.Analyzer {
			return command.NewAnalyzer(deps.Index)
		})),
	}
}

func syntaxSpecs(needs []syntaxreport.Need) []entry {
	languages := syntaxreport.Languages()
	specs := make([]entry, 0, len(languages))
	for _, lang := range languages {
		specs = append(specs, plain(syntaxreport.Describe(lang), GateStatic,
			func() *syntaxreport.Analyzer { return syntaxreport.NewAnalyzer(lang, needs) }))
	}
	return specs
}

func styleSpecs() []entry {
	return append([]entry{
		plain(controlflow.Describe(), GateStatic, controlflow.NewAnalyzer),
		plain(shadowing.Describe(), GateStatic, shadowing.NewAnalyzer),
		plain(complexity.Describe(), GateStatic, complexity.NewAnalyzer),
		plain(complexity.DescribeMagicNumber(), GateStatic, complexity.NewMagicNumberAnalyzer),
		plain(namedreturns.Describe(), GateStatic, namedreturns.NewAnalyzer),
		plain(testdoc.Describe(), GateStatic, testdoc.NewAnalyzer),
		plain(fieldchain.Describe(), GateStatic, fieldchain.NewAnalyzer),
		plain(fieldshape.Describe(), GateStatic, fieldshape.NewAnalyzer),
		plain(singleuse.Describe(), GateStatic, singleuse.NewAnalyzer),
		plain(doc.Describe(), GateStatic, doc.NewAnalyzer),
		plain(bodyheader.Describe(), GateStatic, bodyheader.NewAnalyzer),
		plain(singleletter.Describe(), GateStatic, singleletter.NewAnalyzer),
		plain(denylist.Describe(), GateStatic, denylist.NewAnalyzer),
		plain(variadicindex.Describe(), GateStatic, variadicindex.NewAnalyzer),
		plain(resultcount.Describe(), GateStatic, resultcount.NewAnalyzer),
		plain(flagparam.Describe(), GateStatic, flagparam.NewAnalyzer),
		plain(interfacegroup.Describe(), GateStatic, interfacegroup.NewAnalyzer),
		plain(packagevar.Describe(), GateStatic, packagevar.NewAnalyzer),
		plain(strayoutput.Describe(), GateStatic, strayoutput.NewAnalyzer),
		plain(maporderleak.Describe(), GateStatic, maporderleak.NewAnalyzer),
		plain(typeescape.Describe(), GateStatic, typeescape.NewAnalyzer),
		plain(filecount.Describe(), GateStatic, filecount.NewAnalyzer),
		plain(clock.Describe(), GateStatic, clock.NewAnalyzer),
		plain(loopexit.Describe(), GateStatic, loopexit.NewAnalyzer),
		plain(subscription.Describe(), GateStatic, subscription.NewAnalyzer),
		plain(fanoutsend.Describe(), GateStatic, fanoutsend.NewAnalyzer),
		plain(loopdefer.Describe(), GateStatic, loopdefer.NewAnalyzer),
		plain(pproflabel.Describe(), GateStatic, pproflabel.NewAnalyzer),
		plain(secretlog.Describe(), GateStatic, secretlog.NewAnalyzer),
		plain(gitinitbranch.Describe(), GateStatic, gitinitbranch.NewAnalyzer),
		plain(errorflow.Describe(), GateStatic, errorflow.NewAnalyzer),
		plain(emptywrap.Describe(), GateStatic, emptywrap.NewAnalyzer),
		plain(deferredcommit.Describe(), GateStatic, deferredcommit.NewAnalyzer),
		plain(messageshape.Describe(), GateStatic, messageshape.NewAnalyzer),
		plain(errortextmatch.Describe(), GateStatic, errortextmatch.NewAnalyzer),
		plain(toolref.Describe(), GateStatic, toolref.NewAnalyzer),
		plain(dirname.Describe(), GateStatic, dirname.NewAnalyzer),
		plain(crosssrc.Describe(), GateStatic, crosssrc.NewAnalyzer),
		plain(testmirror.Describe(), GateStatic, testmirror.NewAnalyzer),
	}, instrumentationSpecs()...)
}
