package gitinitbranch

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "git-init-without-branch"

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(
		syntax.CapCalls,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if !fc.IsTest {
				return nil
			}
			var findings []finding.Finding
			for _, call := range file.Calls {
				if runsGitInit(call) && !namesBranch(call) &&
					namesBranchLater(file, call) {
					findings = append(findings, analyzer.reporter.At(
						fc.Path,
						call.Line,
						"git init without -b takes the branch name from the machine's init.defaultBranch",
						"pass -b main (or --initial-branch=main) so the test does not depend on git config",
					))
				}
			}
			return findings
		},
	)
}

func runsGitInit(call syntax.Call) bool {
	isGit := strings.Contains(strings.ToLower(call.Name), "git")
	hasInit := false
	for _, arg := range call.Args {
		if !arg.HasStr {
			continue
		}
		switch arg.Str {
		case "git":
			isGit = true
		case "init":
			hasInit = true
		case "--bare", "commit", "-m", "--message":
			return false
		}
	}
	return isGit && hasInit
}

func namesBranchLater(file *syntax.File, init syntax.Call) bool {
	for _, call := range file.Calls {
		if call.Line <= init.EndLine {
			continue
		}
		for _, arg := range call.Args {
			if arg.HasStr && isBranchWord(arg.Str) {
				return true
			}
		}
	}
	return false
}

func isBranchWord(word string) bool {
	switch word {
	case "branch", "main", "master", "checkout", "switch", "--show-current", "--abbrev-ref":
		return true
	}
	return false
}

func namesBranch(call syntax.Call) bool {
	for _, arg := range call.Args {
		if arg.HasStr && (arg.Str == "-b" || strings.HasPrefix(arg.Str, "--initial-branch")) {
			return true
		}
	}
	return false
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "build", Needs: syntax.CapCalls, Languages: []language.ID{language.Go},
	}
}
