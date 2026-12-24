package nolint

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comment/nolint/jsrules"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/controlflow"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

const silencedHint = "drop the name from the directive, or enable the rule in the config"

type silenceCheck struct {
	ctx      *pass.Context
	linters  func() (linterSet, error)
	isWarned atomic.Bool
}

func newSilenceCheck(ctx *pass.Context) *silenceCheck {
	configured, _ := ctx.Params(golangcilint.ID)[golangcilint.ParamConfigPath].(string)
	return &silenceCheck{ctx: ctx, linters: sync.OnceValues(func() (linterSet, error) {
		return readLinterSet(ctx.ProjectDir, configured)
	})}
}

type located struct {
	path    string
	lang    language.ID
	spec    lexer.CommentSyntax
	comment syntax.Comment
	file    []syntax.Comment
}

func (check *silenceCheck) judge(reporter finding.Reporter, at located) []finding.Finding {
	if at.lang != language.Go {
		return check.judgeForeign(reporter, at)
	}
	names := nolintNames(at.comment.Text)
	if len(names) == 0 || check.ctx.ProjectDir == "" {
		return nil
	}
	set, err := check.linters()
	if err != nil || set.path == "" {
		return check.unchecked(reporter, err)
	}
	var findings []finding.Finding
	for _, name := range names {
		// control-flow still reads this directive, so dropping it would raise a finding.
		if strings.EqualFold(name, controlflow.NestifAlias) &&
			check.ctx.Config.Enabled(controlflow.ID) {
			continue
		}
		var message string
		switch set.verdict(name) {
		case verdictRuns:
			continue
		case verdictOff:
			message = fmt.Sprintf(
				"//nolint:%s silences nothing: %s is not enabled in %s", name, name, set.path,
			)
		case verdictUnlisted:
			message = fmt.Sprintf(
				"//nolint:%s silences nothing: %s is not enabled in %s, "+
					"and is not in the golangci-lint 2.16 list",
				name, name, set.path,
			)
		}
		findings = append(findings, reporter.At(at.path, at.comment.Line, message, silencedHint))
	}
	return findings
}

func (check *silenceCheck) judgeForeign(
	reporter finding.Reporter, at located,
) []finding.Finding {
	directive, rules := suppressedRules(at.lang, lexer.CommentBody(at.comment.Text, at.spec))
	if len(rules) == 0 {
		return nil
	}
	off := check.offLookup(directive, at)
	var findings []finding.Finding
	for _, rule := range rules {
		config := off(rule)
		if config == "" || isSetInline(at.file, at.spec, rule) {
			continue
		}
		message := fmt.Sprintf(
			"%s %s silences nothing: %s is turned off in %s", directive, rule, rule, config,
		)
		findings = append(findings, reporter.At(at.path, at.comment.Line, message, silencedHint))
	}
	return findings
}

func (check *silenceCheck) offLookup(directive string, at located) jsrules.Lookup {
	if tool, isJS := jsrules.ToolFor(directive); isJS {
		return jsrules.Read(check.ctx.Sources, tool, at.path)
	}
	return rulesTurnedOff(check.ctx.Sources, check.ctx.ProjectDir, at.lang, at.path)
}

func (check *silenceCheck) unchecked(
	reporter finding.Reporter, err error,
) []finding.Finding {
	if check.isWarned.Swap(true) {
		return nil
	}
	message := "no golangci-lint config found, so //nolint linter names are not checked"
	if err != nil {
		message = "//nolint linter names are not checked: " + err.Error()
	}
	hit := reporter.At(
		"",
		0,
		message,
		"name a golangci-lint config with --golangci-config; vxc.yml is not read",
	)
	hit.Severity = finding.SeverityInfo
	return []finding.Finding{hit}
}

func nolintNames(comment string) []string {
	rest, found := strings.CutPrefix(comment, "//nolint:")
	if !found {
		return nil
	}
	list, _, _ := strings.Cut(rest, "//")
	var names []string
	for name := range strings.SplitSeq(list, ",") {
		if name = strings.TrimSpace(name); name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}
