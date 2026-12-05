package gitinitbranch

import (
	"slices"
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

func argWords(call syntax.Call) []string {
	var words []string
	for _, arg := range call.Args {
		if arg.HasStr {
			words = append(words, shellWords(arg.Str)...)
		}
		words = append(words, arg.Strs...)
	}
	return words
}

func shellWords(text string) []string {
	fields := strings.Fields(text)
	if len(fields) > 1 && fields[0] == "git" {
		return fields
	}
	return []string{text}
}

func runsGitInit(call syntax.Call) bool {
	isGit := strings.Contains(strings.ToLower(call.Name), "git")
	hasInit := false
	for _, word := range argWords(call) {
		switch word {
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
		if slices.ContainsFunc(argWords(call), isBranchWord) {
			return true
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
	return slices.ContainsFunc(argWords(call), func(word string) bool {
		return word == "-b" || strings.HasPrefix(word, "--initial-branch")
	})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "build",
		Needs:    syntax.CapCalls,
		Summary:  "a test's git init call with no initial branch argument",
		Severity: "warning",
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
