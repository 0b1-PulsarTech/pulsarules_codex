package hook

import (
	"bytes"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/emoji"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func (gov governor) fileReview(
	catalog func() (*emoji.Catalog, error),
) func(dir, file string) review.Findings {
	return func(dir, file string) review.Findings {
		resolved := resolveCatalog(catalog)
		if resolved == nil {
			return review.Findings{}
		}
		return gov.file(dir, file, resolved)
	}
}

func (gov governor) file(dir, file string, catalog *emoji.Catalog) review.Findings {
	abs, err := filepath.EvalSymlinks(file)
	if err != nil {
		return review.Findings{}
	}
	fileDir := filepath.Dir(abs)
	// A file in another repository must not be judged by this project's mode.
	if !vcs.SameRepository(fileDir, dir) {
		return review.Findings{}
	}
	repo, err := vcs.Open(fileDir)
	if err != nil {
		return review.Findings{}
	}
	rel, err := filepath.Rel(repo.Root(), abs)
	if err != nil || strings.HasPrefix(rel, "..") {
		return review.Findings{}
	}
	rel = filepath.ToSlash(rel)
	status := vcs.Status{Changes: []vcs.Change{{
		Path: rel, Extension: filepath.Ext(rel), Staging: 'M', Worktree: ' ', Staged: true,
	}}}
	// The commit scope runs only the static gate, over exactly the one listed file.
	report := gov.analyze(repo, governance.Request{
		Scope: governance.ScopeCommit, Status: &status, Files: governance.FileSetEdited,
		Reminders: true,
	}, catalog)
	report.Findings = onlyFile(report.Findings, rel)
	report, reminders := report.WithoutReminders()
	found := summarize(repo.Root(), report)
	found.Reminders = remindersOf(reminders, report.Syntax)
	if note, isJudged := formatNote(abs, rel); isJudged && gov.formatChecked(repo.Root(), rel) {
		scope := marker.Scope{Root: repo.Root(), File: rel, Analyzer: "gofmt"}
		found = withFormat(found, scope, note)
	}
	return found
}

func remindersOf(hits []finding.Finding, units *syntax.Cache) []review.Reminder {
	reminders := make([]review.Reminder, 0, len(hits))
	for _, hit := range hits {
		scope, start, end := scopeBounds(hit, units)
		reminders = append(reminders, review.Reminder{
			Analyzer: hit.AnalyzerID, FilePath: hit.File, Scope: scope,
			LineNumber: hit.Line, SignatureStart: start, SignatureEnd: end,
			Text: hit.Message, Hint: hit.Suggestion,
		})
	}
	return reminders
}

func scopeOf(hit finding.Finding, units *syntax.Cache) string {
	scope, _, _ := scopeBounds(hit, units)
	return scope
}

func scopeBounds(hit finding.Finding, units *syntax.Cache) (name string, start, end int) {
	file, isRead := units.Get(hit.File)
	if !isRead {
		return hit.Message, 0, 0
	}
	if fn, found := enclosingFunction(file, hit.Line); found {
		if fn.Line <= hit.Line && hit.Line <= fn.BodyStart {
			return fn.QualifiedName(), fn.Line, max(fn.Line, fn.BodyStart)
		}
		return fn.QualifiedName(), 0, 0
	}
	if name, start, end = declaredAt(file, hit.Line); name != "" {
		return name, start, end
	}
	for _, shape := range file.Shapes {
		if shape.Span().Line <= hit.Line && hit.Line <= shape.Span().EndLine {
			return shape.Name, 0, 0
		}
	}
	return hit.Message, 0, 0
}

func declaredAt(file *syntax.File, line int) (name string, start, end int) {
	for _, method := range file.Contracts {
		if method.Line == line {
			return method.QualifiedName(), method.Line, method.EndLine
		}
	}
	for _, declared := range file.Names {
		if declared.Target != "" && declared.Line == line {
			return declared.Name, 0, 0
		}
	}
	return "", 0, 0
}

func enclosingFunction(file *syntax.File, line int) (syntax.Function, bool) {
	var around syntax.Function
	found := false
	for _, fn := range file.Functions {
		if fn.Line <= line && line <= fn.BodyEnd {
			around, found = fn, true
		}
	}
	return around, found
}

func onlyFile(hits []finding.Finding, rel string) []finding.Finding {
	return slices.DeleteFunc(slices.Clone(hits), func(hit finding.Finding) bool {
		// A finding with no file belongs to the project, not to this edit.
		return hit.File != rel
	})
}

func formatNote(abs, rel string) (note string, isJudged bool) {
	if filepath.Ext(abs) != ".go" {
		return "", false
	}
	src, err := os.ReadFile(filepath.Clean(abs))
	if err != nil {
		return "", false
	}
	formatted, err := format.Source(src)
	if err != nil {
		return "", false
	}
	if bytes.Equal(formatted, src) || lexer.IsGeneratedSource(src) {
		return "", true
	}
	return "  gofmt: " + printable.Path(rel) + " is not formatted; run gofmt -w\n", true
}

func (gov governor) formatChecked(root, rel string) bool {
	// gofmt is outside the analyzers, so it must follow the same skip-dir filter they do.
	cfg, _ := gov.loader().ForRoot(root)
	walkSkips, _ := projectfacts.SkipSets(cfg.SkipDirs)
	return !walkSkips.SkipsPath(rel)
}
