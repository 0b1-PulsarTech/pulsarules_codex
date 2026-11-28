package agentfiles

import (
	"errors"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

var _ pass.Analyzer = (*Analyzer)(nil)

const (
	ID         = "agent-tooling-files"
	ParamPaths = "paths"
	ParamAllow = "allow"
)

type Analyzer struct {
	repo     fileLister
	reporter finding.Reporter
}

func NewAnalyzer(repo fileLister) *Analyzer {
	return &Analyzer{
		repo:     repo,
		reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatProject),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	if analyzer.repo == nil {
		return nil
	}
	params := ctx.Params(ID)
	extra, extraProblems := params.Globs(ParamPaths)
	allow, allowProblems := params.Globs(ParamAllow)
	var findings []finding.Finding
	for _, problem := range append(extraProblems, allowProblems...) {
		findings = append(findings, analyzer.reporter.At(
			".pulsarules.yaml", 0, problem, "fix the param",
		))
	}
	// The index, not ctx.ChangedFiles: the default skip dirs hide .claude/ from every walk.
	tracked, err := analyzer.repo.Files(vcs.Staged, ".")
	if errors.Is(err, vcs.ErrNoRepository) || errors.Is(err, vcs.ErrGitNotFound) {
		return findings
	}
	if err != nil {
		return append(findings, analyzer.reporter.At(
			".", 0, "cannot list the git index: "+err.Error(), "fix the git error and retry",
		))
	}
	for _, file := range tracked {
		if (isAgentPath(file) || extra.Match(file)) && !allow.Match(file) {
			findings = append(findings, analyzer.reporter.At(
				file, 0, "AI tooling file is tracked and must not be committed",
				"untrack it and add it to .git/info/exclude, or list it under the allow param",
			))
		}
	}
	return append(findings, gitignoreFindings(ctx, tracked, allow)...)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:     ID,
		Rule:   "agent-tooling-files",
		Params: []string{ParamPaths, ParamAllow},
	}
}
