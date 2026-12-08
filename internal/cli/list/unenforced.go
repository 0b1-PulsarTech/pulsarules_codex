package list

import (
	"cmp"
	"fmt"
	"io"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/clause"
)

type unenforcedJSON struct {
	Rule   string `json:"rule"`
	Anchor string `json:"anchor"`
	Title  string `json:"title"`
}

type unenforcedReport struct {
	Count    int              `json:"count"`
	Judgment int              `json:"judgment"`
	Clauses  []unenforcedJSON `json:"clauses"`
}

func writeUnenforced(writer io.Writer, req request) error {
	report := clause.Gaps(req.idx)
	views := make([]unenforcedJSON, len(report.Clauses))
	for pos, gap := range report.Clauses {
		views[pos] = unenforcedJSON{Rule: gap.Rule, Anchor: gap.Anchor, Title: gap.Title}
	}
	slices.SortStableFunc(views, func(left, right unenforcedJSON) int {
		return cmp.Compare(left.Rule, right.Rule)
	})
	if req.format == formatJSON {
		return renderJSON(writer, unenforcedReport{
			Count: len(views), Judgment: report.Judgment, Clauses: views,
		})
	}
	for _, view := range views {
		writeRow(writer, view.Rule+"#"+view.Anchor, view.Title)
	}
	_, _ = fmt.Fprintf(writer, "%d unenforced, %d judgment\n", len(views), report.Judgment)
	return nil
}
