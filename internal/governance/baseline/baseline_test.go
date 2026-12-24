package baseline

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

type fakeSource map[string][]string

func (src fakeSource) Line(file string, line int) string {
	lines := src[file]
	if line < 1 || line > len(lines) {
		return ""
	}
	return lines[line-1]
}

func ctxHit(file string, line int) finding.Finding {
	return finding.Finding{
		AnalyzerID: "context-background", File: file, Line: line,
		Message: "context.Background() inside a function that already has a ctx",
	}
}

func TestFingerprint_SurvivesLineShiftAndTracksCode(t *testing.T) {
	t.Parallel()

	before := fakeSource{"/work/acme/a.go": {"package a", "", "\tctx := context.Background()"}}
	shifted := fakeSource{
		"/work/acme/a.go": {"", "", "package a", "", "\tctx := context.Background()"},
	}
	edited := fakeSource{"/work/acme/a.go": {"package a", "", "\tctx := context.TODO()"}}
	testCases := []struct {
		name      string
		src       fakeSource
		line      int
		wantEqual bool
	}{
		{name: "same code", src: before, line: 3, wantEqual: true},
		{name: "blank lines inserted above", src: shifted, line: 5, wantEqual: true},
		{name: "flagged code changed", src: edited, line: 3, wantEqual: false},
	}
	want := Fingerprint(ctxHit("/work/acme/a.go", 3), before)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Fingerprint(ctxHit("/work/acme/a.go", testCase.line), testCase.src)
			if (got == want) != testCase.wantEqual {
				t.Errorf("got %+v, want equal=%v to %+v", got, testCase.wantEqual, want)
			}
		})
	}
}

func TestFingerprint_NormalizesMessageNumbers(t *testing.T) {
	t.Parallel()

	src := fakeSource{}
	first := finding.Finding{AnalyzerID: "file-size", File: "a.go", Message: "file has 241  lines"}
	second := finding.Finding{AnalyzerID: "file-size", File: "a.go", Message: "file has 250 lines"}
	if Fingerprint(first, src) != Fingerprint(second, src) {
		t.Errorf(
			"fingerprints differ: %+v vs %+v",
			Fingerprint(first, src),
			Fingerprint(second, src),
		)
	}
}

func TestJudge(t *testing.T) {
	t.Parallel()

	src := fakeSource{"a.go": {"one()", "two()", "three()"}}
	known := ctxHit("a.go", 1)
	fresh := ctxHit("a.go", 3)
	gone := ctxHit("a.go", 2)
	broken := known
	broken.IsBuildError = true
	base := Build([]finding.Finding{known, gone}, src)
	testCases := []struct {
		name      string
		hits      []finding.Finding
		wantNew   int
		wantKept  int
		wantStale int
	}{
		{name: "all known", hits: []finding.Finding{known, gone}, wantKept: 2},
		{
			name: "a compile error is never known",
			hits: []finding.Finding{broken, gone}, wantNew: 1, wantKept: 1, wantStale: 1,
		},
		{name: "one new", hits: []finding.Finding{known, gone, fresh}, wantNew: 1, wantKept: 2},
		{name: "one fixed", hits: []finding.Finding{known}, wantKept: 1, wantStale: 1},
		{name: "fixed and new", hits: []finding.Finding{fresh}, wantNew: 1, wantStale: 2},
		{
			name:     "duplicate beyond baseline",
			hits:     []finding.Finding{known, known, gone},
			wantNew:  1,
			wantKept: 2,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Judge(base, testCase.hits, src)
			if len(got.New) != testCase.wantNew || len(got.Added) != testCase.wantNew ||
				len(got.Kept) != testCase.wantKept || len(got.Stale) != testCase.wantStale {
				t.Errorf("new=%d kept=%d stale=%d, want %d/%d/%d",
					len(got.New), len(got.Kept), len(got.Stale),
					testCase.wantNew, testCase.wantKept, testCase.wantStale)
			}
		})
	}
}

func TestEncodeDecode_SortedCountedRoundTrip(t *testing.T) {
	t.Parallel()

	entries := []Entry{
		{Analyzer: "b", File: "z.go", Message: "m", Hash: "2"},
		{Analyzer: "a", File: "z.go", Message: "m", Hash: "1"},
		{Analyzer: "a", File: "a.go", Message: "m", Hash: "1"},
	}
	encoded, err := Encode(entries)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if !strings.Contains(string(encoded), `"count": 3`) {
		t.Errorf("no count in %s", encoded)
	}
	got, err := Decode(encoded)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	want := []Entry{entries[2], entries[1], entries[0]}
	if !slices.Equal(got.Entries, want) {
		t.Errorf("entries = %+v, want %+v", got.Entries, want)
	}
	again, _ := Encode(got.Entries)
	if string(again) != string(encoded) {
		t.Errorf("encoding is not deterministic")
	}
}

func TestDecode_RejectsCountMismatch(t *testing.T) {
	t.Parallel()

	if _, err := Decode([]byte(`{"count": 2, "entries": []}`)); err == nil {
		t.Error("Decode accepted a count that disagrees with the entries")
	}
}
