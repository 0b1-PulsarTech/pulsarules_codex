package baseline

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func TestSince(t *testing.T) {
	t.Parallel()

	oldSource := fakeSource{"a.go": {"one()", "two()"}, "old.go": {"one()"}}
	newSource := fakeSource{"a.go": {"", "one()", "two(edited)", "one()"}, "new.go": {"", "one()"}}
	magic := func(line int, message string) finding.Finding {
		return finding.Finding{
			AnalyzerID: "magic-number", File: "a.go", Line: line, Message: message,
		}
	}
	broken := ctxHit("a.go", 2)
	broken.IsBuildError = true
	stale := ctxHit("a.go", 0)
	stale.IsAboutChange = true
	testCases := []struct {
		name    string
		past    []finding.Finding
		renames map[string]string
		hits    []finding.Finding
		want    []finding.Finding
	}{
		{
			name: "a moved line is known", past: []finding.Finding{ctxHit("a.go", 1)},
			hits: []finding.Finding{ctxHit("a.go", 2)},
		},
		{
			name: "an edited line with the same message is known",
			past: []finding.Finding{ctxHit("a.go", 2)},
			hits: []finding.Finding{ctxHit("a.go", 3)},
		},
		{
			name: "one more of the same is new, on the line that has no match",
			past: []finding.Finding{ctxHit("a.go", 1)},
			hits: []finding.Finding{ctxHit("a.go", 3), ctxHit("a.go", 2)},
			want: []finding.Finding{ctxHit("a.go", 3)},
		},
		{
			name: "another number on an edited line is new",
			past: []finding.Finding{magic(2, "magic number 5")},
			hits: []finding.Finding{magic(3, "magic number 7")},
			want: []finding.Finding{magic(3, "magic number 7")},
		},
		{
			name: "a finding about the change is never an old one",
			past: []finding.Finding{stale}, hits: []finding.Finding{stale},
			want: []finding.Finding{stale},
		},
		{
			name: "a renamed file keeps its findings", past: []finding.Finding{ctxHit("old.go", 1)},
			renames: map[string]string{"old.go": "new.go"},
			hits:    []finding.Finding{ctxHit("new.go", 2)},
		},
		{
			name: "another file does not lend its findings",
			past: []finding.Finding{ctxHit("old.go", 1)},
			hits: []finding.Finding{ctxHit("new.go", 2)},
			want: []finding.Finding{ctxHit("new.go", 2)},
		},
		{
			name: "code that does not compile is always reported",
			past: []finding.Finding{broken}, hits: []finding.Finding{broken},
			want: []finding.Finding{broken},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			past := Past{
				Hits: testCase.past, Source: oldSource, Renames: testCase.renames,
			}
			got := Since(past, Side{Hits: testCase.hits, Source: newSource})
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Since() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
