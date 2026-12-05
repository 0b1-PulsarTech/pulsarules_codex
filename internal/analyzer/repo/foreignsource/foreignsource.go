package foreignsource

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

var _ pass.Analyzer = (*Analyzer)(nil)

const (
	ID             = "foreign-source"
	ParamForbidden = "forbidden_languages"
	ParamAllow     = "allow"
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
	cfg, problems := schema().Decode(ctx.Params(ID))
	if analyzer.repo == nil || len(cfg.forbidden) == 0 {
		return nil
	}
	allow := cfg.allow
	forbidden, unknown := forbiddenIDs(cfg.forbidden)
	problems = append(problems, unknown...)
	var findings []finding.Finding
	for _, problem := range problems {
		findings = append(findings, analyzer.reporter.At(
			".pulsarules.yaml", 0, problem, "fix the param",
		))
	}
	return append(findings, analyzer.judgeTracked(forbidden, allow)...)
}

func (analyzer *Analyzer) judgeTracked(
	forbidden []language.ID,
	allow pass.Globs,
) []finding.Finding {
	// The index, not ctx.ChangedFiles: the rule judges what is tracked, not only what changed.
	tracked, err := analyzer.repo.Files(vcs.Staged, ".")
	if errors.Is(err, vcs.ErrNoRepository) || errors.Is(err, vcs.ErrGitNotFound) {
		return nil
	}
	if err != nil {
		return []finding.Finding{analyzer.reporter.At(
			".", 0, "cannot list the git index: "+err.Error(), "fix the git error and retry",
		)}
	}
	byExt := extensionSet(forbidden)
	var findings []finding.Finding
	for _, file := range tracked {
		lang, found := byExt[strings.ToLower(path.Ext(file))]
		if !found || allow.Match(file) {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			file, 0, string(lang)+" source is tracked but "+string(lang)+" is a forbidden language",
			"remove the file, or list it under the allow param",
		))
	}
	return findings
}

func extensionSet(forbidden []language.ID) map[string]language.ID {
	// Built once per run: the language table is rebuilt on every lookup.
	byExt := map[string]language.ID{}
	for _, id := range forbidden {
		for _, ext := range language.Extensions(id) {
			byExt[ext] = id
		}
	}
	return byExt
}

func forbiddenIDs(names []string) (known []language.ID, problems []string) {
	for _, name := range names {
		id := language.ID(strings.ToLower(name))
		if len(language.Extensions(id)) == 0 {
			problems = append(
				problems,
				fmt.Sprintf("unknown language %q in %s", name, ParamForbidden),
			)
			continue
		}
		known = append(known, id)
	}
	return known, problems
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "foreign-source",
		Summary:  "a tracked source file in a language the project forbids",
		Severity: "error",
		Schema:   schema(),
	}
}
