package hook

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/baseline"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
)

type noLines struct{}

func (noLines) Line(string, int) string { return "" }

func newsOf(report findings.Report, isNew func(key string) bool) string {
	fresh := report
	fresh.Findings, fresh.Gaps = nil, nil
	seen := map[string]int{}
	for _, hit := range report.Findings {
		// Without the source line, an edit near a known finding does not make it a new one.
		entry := baseline.Fingerprint(hit, noLines{})
		name := strings.Join([]string{entry.Analyzer, entry.File, entry.Message}, "\x00")
		seen[name]++
		if isNew(name + "\x00" + strconv.Itoa(seen[name])) {
			fresh.Findings = append(fresh.Findings, hit)
		}
	}
	for _, gap := range report.Gaps {
		if isNew("gap\x00" + gap) {
			fresh.Gaps = append(fresh.Gaps, gap)
		}
	}
	if len(fresh.Findings)+len(fresh.Gaps) == 0 {
		return ""
	}
	text, _ := governanceBlock(fresh)
	if told := len(report.Findings) - len(fresh.Findings); told > 0 {
		text += fmt.Sprintf("  %d finding(s) told earlier in this session are still open\n", told)
	}
	return text
}

func withNote(found review.Findings, key, note string) review.Findings {
	add := func(text string) string {
		if text == "" {
			text = "\n" + governanceHeader + "\n"
		}
		return text + note
	}
	news := found.News
	found.Text = add(found.Text)
	found.Total++
	found.News = func(isNew func(key string) bool) string {
		text := news(isNew)
		if !isNew(key) {
			return text
		}
		return add(text)
	}
	return found
}
