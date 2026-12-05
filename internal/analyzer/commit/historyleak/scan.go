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
}

func newScan(ctx *pass.Context, privateTerms []string) scan {
	const (
		paramToolTerms  = "terms"
		paramToolExempt = "exempt"
	)
	// The private terms are never echoed: a CI log must not become the leak.
	toolParams := ctx.Params(toolref.ID)
	exempt, _ := toolParams.Globs(paramToolExempt)
	return scan{
		private: wordmatch.New(privateTerms),
		tool:    wordmatch.New(toolParams.Strings(paramToolTerms, nil)),
		exempt:  exempt,
		skips:   ctx.Skips,
	}
}

func (found scan) idle() bool {
	return found.private.Empty() && found.tool.Empty()
}

func (found scan) hit(text, path string) (label string, isHit bool) {
	// A path makes the tool terms follow tool-reference's own exemptions; private terms never.
	if _, isPrivate := found.private.Find(text); isPrivate {
		return "a private term", true
	}
	if path != "" && found.spares(path) {
		return "", false
	}
	if term, isTool := found.tool.Find(text); isTool {
		return fmt.Sprintf("a reference to %q", term), true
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
