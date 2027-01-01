package hook

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
)

func newsOf(root string, report findings.Report, isTold func(marker.Mark) bool) review.News {
	marks := numbered(root, report)
	news := review.News{Judged: judgedScopes(root, report)}
	fresh := report
	fresh.Findings, fresh.Gaps = nil, nil
	untold := map[hitID][]marker.Mark{}
	for _, hit := range report.Findings {
		if mark := marks.take(hit); !isTold(mark) {
			fresh.Findings = append(fresh.Findings, hit)
			untold[idOf(hit)] = append(untold[idOf(hit)], mark)
		}
	}
	news.Kept = marks.every
	// Only what is listed is told; the rest stays for the next answer.
	for _, hit := range findings.Listed(fresh.Findings, hookLocations) {
		news.Tell = append(news.Tell, untold[idOf(hit)][0])
		untold[idOf(hit)] = untold[idOf(hit)][1:]
	}
	for _, gap := range report.Gaps {
		mark := marker.Mark{Root: root, Analyzer: "gap", Rest: gap}
		if !isTold(mark) {
			fresh.Gaps = append(fresh.Gaps, gap)
			news.Tell = append(news.Tell, mark)
		}
	}
	if len(fresh.Findings)+len(fresh.Gaps) == 0 {
		return news
	}
	news.Text, _ = governanceBlock(fresh)
	if told := len(report.Findings) - len(fresh.Findings); told > 0 {
		news.Text += fmt.Sprintf(
			"  %d finding(s) told earlier in this session are still open\n",
			told,
		)
	}
	return news
}

func withFormat(found review.Findings, scope marker.Scope, note string) review.Findings {
	add := func(text string) string {
		if text == "" {
			text = "\n" + governanceHeader + "\n"
		}
		return text + note
	}
	news := found.News
	if note != "" {
		found.Text = add(found.Text)
		found.Total++
	}
	found.News = func(isTold func(marker.Mark) bool) review.News {
		told := news(isTold)
		told.Judged = append(told.Judged, scope)
		if note == "" {
			return told
		}
		mark := marker.Mark{Scope: scope}
		told.Kept = append(told.Kept, mark)
		if !isTold(mark) {
			told.Text, told.Tell = add(told.Text), append(told.Tell, mark)
		}
		return told
	}
	return found
}
