package historyleak

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/naming/toolref"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/wordmatch"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	wssource "github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type scan struct {
	private wordmatch.Matcher
	tool    wordmatch.Matcher
	exempt  pass.Globs
	skips   wssource.SkipSet

	isHomePath   bool
	isIPv4       bool
	detectExempt pass.Globs
}

func newScan(ctx *pass.Context, cfg settings) scan {
	const paramToolExempt = "exempt"
	// The private terms are never echoed: a CI log must not become the leak.
	toolParams := ctx.Params(toolref.ID)
	exempt, _ := toolParams.Globs(paramToolExempt)
	return scan{
		private: wordmatch.New(cfg.privateTerms),
		tool:    wordmatch.New(toolParams.Strings(toolref.ParamTerms, nil)),
		exempt:  exempt,
		skips:   ctx.Skips,

		isHomePath:   slices.Contains(cfg.detect, detectHomePath),
		isIPv4:       slices.Contains(cfg.detect, detectIPv4),
		detectExempt: cfg.detectExempt,
	}
}

func (found scan) idle() bool {
	return found.private.Empty() && found.tool.Empty() && !found.isHomePath && !found.isIPv4
}

func (found scan) hit(text, path string) (label string, isHit bool) {
	// A path makes the tool terms follow tool-reference's own exemptions; private terms never.
	if _, isPrivate := found.private.Find(text); isPrivate {
		return "a private term", true
	}
	if path != "" && found.spares(path) {
		return found.detected(text, path)
	}
	if term, isTool := found.tool.Find(text); isTool {
		return fmt.Sprintf("a reference to %q", term), true
	}
	return found.detected(text, path)
}

func (found scan) detected(text, path string) (label string, isHit bool) {
	if path != "" && (found.skips.SkipsPath(path) || found.detectExempt.Match(path)) {
		return "", false
	}
	switch {
	case found.isHomePath && hasHomePath(text):
		return "a home path", true
	case found.isIPv4 && hasIPv4(text):
		return "an IPv4 address", true
	}
	return "", false
}

func (found scan) spares(path string) bool {
	return path == projectfile.Name || found.skips.SkipsPath(path) || found.exempt.Match(path)
}

func (found scan) namesPrivate(path string) bool {
	_, isPrivate := found.private.Find(path)
	return isPrivate
}

func isStringList(raw any) bool {
	switch list := raw.(type) {
	case nil:
		return true
	case []string:
		return !slices.ContainsFunc(list, func(item string) bool {
			return strings.TrimSpace(item) == ""
		})
	case []any:
		for _, item := range list {
			if text, isText := item.(string); !isText || strings.TrimSpace(text) == "" {
				return false
			}
		}
		return true
	}
	return false
}
