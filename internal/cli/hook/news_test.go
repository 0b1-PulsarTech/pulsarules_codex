package hook

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
)

const newsSource = "package a\n\nif one {\n} else {\n}\nif two {\n} else if three {\n}\n"

func newsStore(t *testing.T) marker.Reminders {
	t.Helper()
	store := marker.Reminders{Session: "news-" + rand.Text()}
	t.Cleanup(func() {
		left, _ := filepath.Glob(filepath.Join(os.TempDir(), "*."+store.Session))
		for _, path := range left {
			_ = os.Remove(path)
		}
	})
	return store
}

func newsRoot(t *testing.T, source string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte(source), 0o600); err != nil {
		t.Fatalf("write source: %v", err)
	}
	return root
}

func deliver(store marker.Reminders, found review.Findings) string {
	var ledger review.Ledger
	text := ledger.Offer(store, "main", found.News)
	ledger.Settle(text)
	return text
}

func sizeHit(line int) finding.Finding {
	return finding.Finding{
		AnalyzerID: "size", Severity: finding.SeverityWarning,
		File: "a.go", Line: line, Message: "too big",
	}
}

func judged(hits ...finding.Finding) findings.Report {
	return findings.Report{Findings: hits, Judged: findings.Judged{
		All: hits, Analyzers: []string{"size"}, Files: []string{"a.go"},
	}}
}

func subID(isThere bool) findings.Report {
	if !isThere {
		return judged()
	}
	hit := sizeHit(4)
	hit.AnalyzerID = "size/long"
	report := judged(hit)
	report.Judged.Owners = map[string]string{"size/long": "size"}
	return report
}

func listed(lines ...int) string {
	text := fmt.Sprintf("\nGovernance checks:\n  [warning] size: %d finding(s)\n", len(lines))
	for _, line := range lines[:min(len(lines), 5)] {
		text += fmt.Sprintf("    a.go:%d too big\n", line)
	}
	if rest := len(lines) - 5; rest > 0 {
		text += fmt.Sprintf("    ... and %d more\n", rest)
	}
	return text
}

func TestNewsOf(t *testing.T) {
	t.Parallel()

	const stillOpen = "  %d finding(s) told earlier in this session are still open\n"
	numbered := strings.Repeat("x := 1\n", 3) + "a\nb\nc\nd\ne\nf\ng\n"
	seven := []finding.Finding{}
	for line := 4; line <= 10; line++ {
		seven = append(seven, sizeHit(line))
	}
	gap := findings.Report{Gaps: []string{"1 dart files could not be read: boom"}}
	withGap := judged()
	withGap.Gaps = gap.Gaps
	broken := judged()
	broken.Judged.All = []finding.Finding{{File: "b.go", IsBuildError: true}}
	onlyOther := findings.Report{Judged: findings.Judged{
		Analyzers: []string{"naming"}, Files: []string{"a.go"},
	}}
	testCases := []struct {
		name   string
		source string
		before []findings.Report
		last   findings.Report
		want   string
	}{
		{
			name:   "the same finding",
			before: []findings.Report{judged(sizeHit(4))},
			last:   judged(sizeHit(4)),
		},
		{
			name:   "M2 a different finding with the same words",
			before: []findings.Report{judged(sizeHit(4))},
			last:   judged(sizeHit(7)),
			want:   listed(7),
		},
		{
			name:   "M2 a new finding above an old one",
			before: []findings.Report{judged(sizeHit(7))},
			last:   judged(sizeHit(4), sizeHit(7)),
			want:   listed(4) + fmt.Sprintf(stillOpen, 1),
		},
		{
			name: "M2 a twin on an identical line", before: []findings.Report{judged(sizeHit(1))},
			source: numbered, last: judged(sizeHit(1), sizeHit(2)),
			want: listed(2, 1),
		},
		{
			name: "a group that grew is silent on the next equal run", source: numbered,
			before: []findings.Report{judged(sizeHit(1)), judged(sizeHit(1), sizeHit(2))},
			last:   judged(sizeHit(1), sizeHit(2)),
		},
		{
			name: "a group that shrinks says nothing", source: numbered,
			before: []findings.Report{judged(sizeHit(1), sizeHit(2))}, last: judged(sizeHit(1)),
		},
		{
			name:   "a finding of a sub-id that comes back",
			before: []findings.Report{subID(true), subID(false)}, last: subID(true),
			want: "\nGovernance checks:\n  [warning] size/long: 1 finding(s)\n    a.go:4 too big\n",
		},
		{
			name:   "M2 a finding that comes back",
			before: []findings.Report{judged(sizeHit(4)), judged()},
			last:   judged(sizeHit(4)),
			want:   listed(4),
		},
		{
			name:   "M2 an analyzer this run skipped keeps its markers",
			before: []findings.Report{judged(sizeHit(4)), onlyOther}, last: judged(sizeHit(4)),
		},
		{
			name:   "M2 a partial run releases nothing",
			before: []findings.Report{judged(sizeHit(4)), withGap},
			last:   judged(sizeHit(4)),
		},
		{
			name:   "M2 a build error releases nothing",
			before: []findings.Report{judged(sizeHit(4)), broken},
			last:   judged(sizeHit(4)),
		},
		{
			name: "M1 only what is listed is told", source: numbered,
			before: []findings.Report{judged(seven...)}, last: judged(seven[5:]...),
			want: listed(9, 10),
		},
		{
			name: "M1 the cap lists five", source: numbered, last: judged(seven...),
			want: listed(4, 5, 6, 7, 8, 9, 10),
		},
		{
			name: "a part that was not checked", last: gap,
			want: "\nGovernance checks:\n  not checked: 1 dart files could not be read: boom\n",
		},
		{name: "nothing found", last: judged()},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := testCase.source
			if source == "" {
				source = newsSource
			}
			root, store := newsRoot(t, source), newsStore(t)
			for _, report := range testCase.before {
				deliver(store, summarize(root, report))
			}
			if got := deliver(store, summarize(root, testCase.last)); got != testCase.want {
				t.Errorf("news = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestSummarize_KeysByRoot(t *testing.T) {
	t.Parallel()

	store := newsStore(t)
	first, second := newsRoot(t, newsSource), newsRoot(t, newsSource)
	report := judged(sizeHit(4))
	deliver(store, summarize(first, report))
	if got := deliver(store, summarize(second, report)); got != listed(4) {
		t.Errorf("the second worktree was told %q, want %q", got, listed(4))
	}
}

func TestWithFormat_ToldOnce(t *testing.T) {
	t.Parallel()

	const note = "  gofmt: a.go is not formatted; run gofmt -w\n"
	const want = "\nGovernance checks:\n" + note
	root, store := t.TempDir(), newsStore(t)
	scope := marker.Scope{Root: root, File: "a.go", Analyzer: "gofmt"}
	format := func(text string) review.Findings {
		return withFormat(summarize(root, findings.Report{}), scope, text)
	}
	found := format(note)
	if got := deliver(store, found); got != want || found.Text != want || found.Total != 1 {
		t.Fatalf("first = %q, found = %+v, want %q", got, found, want)
	}
	if got := deliver(store, format(note)); got != "" {
		t.Errorf("second = %q, want silence", got)
	}
	deliver(store, format(""))
	if got := deliver(store, format(note)); got != want {
		t.Errorf("after it was fixed = %q, want %q", got, want)
	}
}
