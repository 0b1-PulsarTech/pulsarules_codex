package hook

import (
	"os"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/overlap"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/emoji"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type governor struct {
	index     *knowledge.Index
	loader    func() *loader.Layered
	installed func(id string) bool
}

func (gov governor) check(
	catalog func() (*emoji.Catalog, error),
) func(root string, status vcs.Status) review.Findings {
	return func(root string, status vcs.Status) review.Findings {
		resolved, err := catalog()
		if err != nil {
			printHookError(os.Stderr, "get emoji catalog", err)
			return review.Findings{}
		}
		return gov.changes(root, status, resolved)
	}
}

const (
	governanceHeader = "Governance checks:"
	hookLocations    = 5
)

func (gov governor) changes(
	root string,
	status vcs.Status,
	catalog *emoji.Catalog,
) review.Findings {
	repo, err := vcs.Open(root)
	if err != nil {
		return brokenCheck("open repository", err)
	}
	lines, err := repo.ChangedLines()
	if err != nil {
		return brokenCheck("read changed lines", err)
	}
	return summarize(repo.Root(), gov.analyze(repo, governance.Request{
		Scope:  governance.ScopeChanged,
		Status: &status,
		Files:  governance.FileSetChanged,
		Lines:  &lines,
	}, catalog))
}

func brokenCheck(action string, err error) review.Findings {
	text := "\n" + governanceHeader + "\n  " + action + ": " + printable.Line(err.Error()) + "\n"
	return review.Findings{Text: text, Total: 1}
}

func (gov governor) analyze(
	repo *vcs.Repository, req governance.Request, catalog *emoji.Catalog,
) findings.Report {
	// The empty commit message is deliberate: only the git commit-msg hook validates one.
	cfg, configFindings := gov.loader().ForRoot(repo.Root())
	req.Origin = governance.OriginHook
	result := governance.NewSession(repo, gov.index, catalog, cfg).
		WithInstalledSkills(gov.installed).Analyze(req)
	result.Findings = slices.Concat(configFindings, overlap.Drop(result.Findings))
	return result
}

func governanceBlock(report findings.Report) (block string, count int) {
	var unread strings.Builder
	for _, gap := range report.Gaps {
		unread.WriteString("  not checked: " + printable.Line(gap) + "\n")
	}
	// The gaps go first, so no finding above them takes them for its detail lines.
	text := unread.String() + report.Text(findings.HookCompact(hookLocations), "")
	if text == "" {
		return "", 0
	}
	if note := report.Suppression(); note != "" {
		// The hook has no footer of its own, so the suppression is stated here
		// rather than dropped: a filtered block must say it was filtered.
		text += "  " + note + "\n"
	}
	return "\n" + governanceHeader + "\n" + text, len(report.Findings)
}
