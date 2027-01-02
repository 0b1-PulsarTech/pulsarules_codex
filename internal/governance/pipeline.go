package governance

import (
	"cmp"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/packagevar"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/overrides"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/rulesummary"
)

type transform func([]finding.Finding) []finding.Finding

type pipeline struct {
	analyzers  []registry.Built
	cfg        *pass.AnalysisConfig
	transforms []transform
	ran        []string
	owners     map[string]string
}

func newPipeline(
	cfg *pass.AnalysisConfig, analyzers []registry.Built, transforms []transform,
) *pipeline {
	return &pipeline{analyzers: analyzers, cfg: cfg, transforms: transforms}
}

func (pipe *pipeline) run(ctx *pass.Context, seed []finding.Finding) []finding.Finding {
	reported := slices.Clone(seed)
	pipe.owners = map[string]string{}
	for _, entry := range pipe.analyzers {
		if !pipe.cfg.Enabled(entry.ID) {
			continue
		}
		found := entry.Analyzer.Analyze(ctx)
		pipe.ran = append(pipe.ran, entry.ID)
		for _, hit := range found {
			pipe.owners[hit.AnalyzerID] = entry.ID
		}
		reported = append(reported, pipe.overridden(entry.ID, found)...)
	}
	for _, apply := range pipe.transforms {
		reported = apply(reported)
	}
	return reported
}

func (pipe *pipeline) judged(ctx *pass.Context, all []finding.Finding) findings.Judged {
	unrun := ctx.NotRun.Items()
	judged := findings.Judged{All: all, Owners: pipe.owners, Analyzers: slices.DeleteFunc(
		slices.Clone(pipe.ran),
		func(id string) bool {
			return slices.ContainsFunc(unrun, func(item finding.Unavailable) bool {
				return item.Analyzer == id
			})
		},
	)}
	for _, file := range ctx.ChangedFiles {
		// A file that stopped parsing reports none of its findings, and none of them is fixed.
		parsed, isSource := ctx.Syntax.Get(file.Path)
		isUnparsed := isSource && parsed.ParseError != ""
		if !isUnparsed && !ctx.Skips.SkipsPath(file.Path) {
			judged.Files = append(judged.Files, file.Path)
		}
	}
	return judged
}

func (pipe *pipeline) overridden(id string, findings []finding.Finding) []finding.Finding {
	if pipe.cfg == nil {
		return findings
	}
	return overrides.Apply(findings, id, pipe.cfg.Overrides)
}

func (sess *Session) transforms() []transform {
	return []transform{
		packagevar.DropSingleUseDuplicates,
		rulesummary.Attach(sess.index, registry.Rules(), sess.installed),
		orderFindings,
	}
}

func orderFindings(findings []finding.Finding) []finding.Finding {
	slices.SortStableFunc(findings, func(left, right finding.Finding) int {
		return cmp.Or(
			cmp.Compare(right.Severity, left.Severity),
			strings.Compare(left.File, right.File),
			cmp.Compare(left.Line, right.Line),
		)
	})
	return slices.CompactFunc(findings, func(left, right finding.Finding) bool {
		return newFindingKey(left) == newFindingKey(right)
	})
}

type findingKey struct {
	analyzerID string
	file       string
	line       int
	message    string
}

func newFindingKey(hit finding.Finding) findingKey {
	return findingKey{
		analyzerID: hit.AnalyzerID,
		file:       hit.File,
		line:       hit.Line,
		message:    hit.Message,
	}
}
