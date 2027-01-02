package hook

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/baseline"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
)

type hitID struct {
	analyzer, file, message string
	line                    int
}

func idOf(hit finding.Finding) hitID {
	return hitID{analyzer: hit.AnalyzerID, file: hit.File, message: hit.Message, line: hit.Line}
}

type numbering struct {
	root   string
	owners map[string]string
	lines  *baseline.DirSource
	seen   map[marker.Mark]int
	known  map[hitID][]marker.Mark
	every  []marker.Mark
}

func numbered(root string, report findings.Report) *numbering {
	marks := &numbering{
		root: root, owners: report.Judged.Owners, lines: baseline.NewDirSource(root, report.Staged),
		seen: map[marker.Mark]int{}, known: map[hitID][]marker.Mark{},
	}
	// Numbering all findings, not the listed ones, gives every run the same ordinals.
	for _, hit := range report.Judged.All {
		if hit.Severity != finding.SeverityReminder {
			mark := marks.next(hit)
			marks.known[idOf(hit)] = append(marks.known[idOf(hit)], mark)
			marks.every = append(marks.every, mark)
		}
	}
	return marks
}

func (marks *numbering) next(hit finding.Finding) marker.Mark {
	entry := baseline.Fingerprint(hit, marks.lines)
	mark := marker.Mark{
		Root: marks.root, File: entry.File,
		Analyzer: cmp.Or(marks.owners[entry.Analyzer], entry.Analyzer),
		Rest:     entry.Analyzer + "\x00" + entry.Message + "\x00" + entry.Hash,
	}
	marks.seen[mark]++
	mark.Rest += "\x00" + strconv.Itoa(marks.seen[mark])
	return mark
}

func twinsOf(mark marker.Mark) marker.Mark {
	mark.Rest = mark.Rest[:strings.LastIndexByte(mark.Rest, 0)]
	return mark
}

func (marks *numbering) take(hit finding.Finding) marker.Mark {
	queue := marks.known[idOf(hit)]
	if len(queue) == 0 {
		return marks.next(hit)
	}
	marks.known[idOf(hit)] = queue[1:]
	return queue[0]
}

func unsaid(
	hits []finding.Finding, marks *numbering, isTold func(marker.Mark) bool,
) ([]finding.Finding, map[hitID][]marker.Mark) {
	var fresh, told []finding.Finding
	var toldMarks []marker.Mark
	untold, grown := map[hitID][]marker.Mark{}, map[marker.Mark]bool{}
	add := func(hit finding.Finding, mark marker.Mark) {
		fresh = append(fresh, hit)
		untold[idOf(hit)] = append(untold[idOf(hit)], mark)
	}
	for _, hit := range hits {
		mark := marks.take(hit)
		if isTold(mark) {
			told, toldMarks = append(told, hit), append(toldMarks, mark)
			continue
		}
		grown[twinsOf(mark)] = true
		add(hit, mark)
	}
	// Twins differ only by position, so nothing says which one is new: all of them are listed.
	for idx, hit := range told {
		if grown[twinsOf(toldMarks[idx])] {
			add(hit, toldMarks[idx])
		}
	}
	return fresh, untold
}

func judgedScopes(root string, report findings.Report) []marker.Scope {
	// A partial run cannot say that a finding is gone.
	isBroken := func(hit finding.Finding) bool { return hit.IsBuildError }
	if len(report.Gaps) > 0 || slices.ContainsFunc(report.Judged.All, isBroken) {
		return nil
	}
	var scopes []marker.Scope
	for _, file := range report.Judged.Files {
		for _, analyzer := range report.Judged.Analyzers {
			scopes = append(scopes, marker.Scope{Root: root, File: file, Analyzer: analyzer})
		}
	}
	return scopes
}
