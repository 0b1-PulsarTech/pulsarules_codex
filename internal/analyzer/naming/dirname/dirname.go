package dirname

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/dartlayout"
)

const (
	ID           = "directory-name"
	paramInclude = "include"
	paramExempt  = "exempt"
	paramPattern = "pattern"
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	const (
		configFile     = ".pulsarules.yaml"
		defaultPattern = `^[a-z][a-z0-9]*$`
	)
	params := ctx.Params(ID)
	include, includeProblems := params.Globs(paramInclude)
	exempt, exemptProblems := params.Globs(paramExempt)
	allowed, patternErr := regexp.Compile(params.String(paramPattern, defaultPattern))
	var findings []finding.Finding
	for _, problem := range append(includeProblems, exemptProblems...) {
		findings = append(findings, analyzer.reporter.At(configFile, 0, problem, "fix the param"))
	}
	if patternErr != nil {
		message := fmt.Sprintf(
			"invalid %s %q: %v",
			paramPattern,
			params.String(paramPattern, ""),
			patternErr,
		)
		return append(
			findings,
			analyzer.reporter.At(configFile, 0, message, "fix the pattern param"),
		)
	}
	if len(include) == 0 {
		return findings
	}
	judge := judge{
		ctx: ctx, allowed: allowed, exempt: exempt,
		mirror: regexp.MustCompile(`^[a-z][a-z0-9]*(?:_[a-z0-9]+)+$`),
	}
	seen := map[string]bool{}
	for _, fc := range ctx.ChangedFiles {
		if ctx.Skips.SkipsPath(fc.Path) || !include.Match(fc.Path) || judge.isGone(fc.Path) {
			continue
		}
		segments := strings.Split(path.Dir(fc.Path), "/")
		for depth, segment := range segments {
			dir := strings.Join(segments[:depth+1], "/")
			if segment == "." || seen[dir] {
				continue
			}
			seen[dir] = true
			if judge.accepts(dir, segment) {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				dir, 0,
				fmt.Sprintf("directory name %q is not a single lowercase word", segment),
				"rename the directory to one lowercase word",
			))
		}
	}
	return findings
}

type judge struct {
	ctx     *pass.Context
	allowed *regexp.Regexp
	mirror  *regexp.Regexp
	exempt  pass.Globs
	paths   map[string]bool
}

func (item *judge) isGone(file string) bool {
	if item.ctx.Sources == nil {
		return false
	}
	_, ok := item.ctx.Sources.Read(file)
	return !ok
}

func (item *judge) accepts(dir, segment string) bool {
	if item.allowed.MatchString(segment) || item.exempt.Match(dir) {
		return true
	}
	if !item.mirror.MatchString(segment) {
		return false
	}
	source, isTestDir := dartlayout.SourceOfTestDir(dir)
	return isTestDir && item.exists(source)
}

func (item *judge) exists(file string) bool {
	if item.paths == nil {
		item.paths = map[string]bool{}
		if item.ctx.Sources != nil {
			item.ctx.Sources.Walk(func(found, _ string) bool {
				item.paths[found] = true
				return true
			})
		}
	}
	return item.paths[file]
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:     ID,
		Rule:   "dart-style",
		Params: []string{paramInclude, paramExempt, paramPattern},
	}
}
