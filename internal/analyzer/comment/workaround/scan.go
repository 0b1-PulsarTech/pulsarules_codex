package workaround

import (
	"cmp"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/lexcomments"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type bodyLine struct {
	no   int
	text string
}

func scanFile(
	fc pass.FileChange, reporter finding.Reporter, cfg settings, comments []syntax.Comment,
) []finding.Finding {
	var findings []finding.Finding
	spec := language.ForExtension(fc.Extension).Comments
	matcher := newMatcher(cfg.phrases)
	for _, run := range withTrailing(comments) {
		lines := bodies(run, spec)
		if len(lines) == 0 || exemptRun(lines, cfg.reasons) {
			continue
		}
		for idx, line := range lines {
			phrase, found := matcher.find(
				withoutModifierUses(lexer.WithoutCodeSpans(line.text), nextBody(lines, idx)),
			)
			if !found {
				continue
			}
			findings = append(findings, reporter.At(
				fc.Path,
				line.no,
				"comment justifies a workaround: \""+phrase+"\"",
				"fix the root cause, or encode the constraint as a type, test or lint; "+
					"a workaround that has to stay says why in words (\"because ...\")",
			))
		}
	}
	return findings
}

func nextBody(lines []bodyLine, idx int) string {
	if idx+1 >= len(lines) {
		return ""
	}
	return lexer.WithoutCodeSpans(lines[idx+1].text)
}

func bodies(run []lexcomments.Line, spec lexer.CommentSyntax) []bodyLine {
	lines := make([]bodyLine, 0, len(run))
	for _, line := range run {
		if line.Skip {
			continue
		}
		if body := lexer.CommentBody(line.Text, spec); body != "" {
			lines = append(lines, bodyLine{no: line.No, text: body})
		}
	}
	return lines
}

func withTrailing(comments []syntax.Comment) [][]lexcomments.Line {
	runs := lexcomments.Runs(comments)
	covered := map[int]bool{}
	for _, run := range runs {
		for _, line := range run {
			covered[line.No] = true
		}
	}
	for _, comment := range comments {
		if comment.Own || covered[comment.Line] {
			continue
		}
		runs = append(runs, []lexcomments.Line{{
			No: comment.Line, Text: comment.Text, Skip: comment.Directive,
		}})
	}
	slices.SortFunc(runs, func(left, right []lexcomments.Line) int {
		return cmp.Compare(left[0].No, right[0].No)
	})
	return runs
}
