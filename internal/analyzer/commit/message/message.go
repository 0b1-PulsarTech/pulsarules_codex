package message

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/naming/toolref"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/wordmatch"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/commitmsg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/emoji"
)

const (
	ID         = "commit-lint"
	commitRule = "commits"
)

const (
	ParamEmojiHardWindow  = "emoji_hard_window"
	ParamEmojiSoftWindow  = "emoji_soft_window"
	ParamEmojiSuggestions = "emoji_suggestions"
)

var _ pass.Analyzer = (*Analyzer)(nil)

type Analyzer struct {
	catalog   *emoji.Catalog
	ruleCfg   ruleConfig
	windowCfg emojiWindowConfig
	repo      historyReader
	rng       string

	reporters ruleReporters
}

func NewAnalyzer(catalog *emoji.Catalog) *Analyzer {
	return &Analyzer{
		catalog:   catalog,
		ruleCfg:   defaultRuleConfig(),
		windowCfg: defaultEmojiWindowConfig(),

		reporters: defaultRuleReporters(),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	windowCfg := analyzer.windowCfg.merge(ctx.Params(ID))
	findings := analyzer.judgeRange(ctx, windowCfg)
	if ctx.CommitMsg != "" {
		findings = append(findings, analyzer.judge(ctx, draft{
			text: ctx.CommitMsg, history: historySubjects(ctx.GitHistory), window: windowCfg,
		})...)
	}
	for index := range findings {
		findings[index].RuleID = commitRule
	}
	return findings
}

type draft struct {
	text    string
	history []string
	window  emojiWindowConfig
}

func (analyzer *Analyzer) judge(ctx *pass.Context, candidate draft) []finding.Finding {
	msg := commitmsg.Parse(candidate.text)
	findings := make([]finding.Finding, 0, typicalFindingCapacity)
	findings = append(findings, validate(msg, analyzer.ruleCfg, analyzer.reporters)...)
	findings = append(findings, emojiCheck{
		message:   msg,
		catalog:   analyzer.catalog,
		history:   candidate.history,
		config:    candidate.window,
		reporters: analyzer.reporters,
	}.validate()...)
	return append(findings, validateToolMention(
		msg, wordmatch.New(ctx.Params(toolref.ID).Strings(toolref.ParamTerms, nil)),
		analyzer.reporters,
	)...)
}

func historySubjects(entries []pass.GitCommitEntry) []string {
	subjects := make([]string, len(entries))
	for index, entry := range entries {
		subjects[index] = entry.Subject
	}
	return subjects
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     commitRule,
		Summary:  "a commit message that breaks the format, emoji or tool-mention rules",
		Severity: "error, info for the soft emoji repeat",
		Schema:   windowSchema(defaultEmojiWindowConfig()),
	}
}
