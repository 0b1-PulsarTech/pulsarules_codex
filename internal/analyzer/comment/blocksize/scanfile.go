package blocksize

import (
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/lexcomments"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type limit struct {
	maxLines int
	reporter finding.Reporter
}

func scanFile(fc pass.FileChange, comments []syntax.Comment, bound limit) []finding.Finding {
	spec := language.ForExtension(fc.Extension).Comments
	var findings []finding.Finding
	for _, run := range lexcomments.Runs(comments) {
		blockStart, blockLines := 0, 0
		exempt := false
		for _, line := range run {
			if line.Skip {
				continue
			}
			if blockLines == 0 {
				blockStart = line.No
				// A simplification block states the ceiling and an upgrade path, which no
				// 3-line cap holds.
				exempt = lexer.IsGeneratedMarkerLine(line.Text) ||
					lexer.IsSimplificationMarker(line.Text, spec)
			}
			blockLines++
		}
		if blockLines > bound.maxLines && !exempt {
			findings = append(findings, bound.reporter.At(
				fc.Path,
				blockStart,
				"comment block is "+strconv.Itoa(blockLines)+" lines, max "+
					strconv.Itoa(bound.maxLines),
				"split the comment or move the explanation into named functions/types",
			))
		}
	}
	return findings
}
