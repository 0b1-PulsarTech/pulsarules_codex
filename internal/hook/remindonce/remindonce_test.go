package remindonce

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/steer"
)

func TestSpans(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		req   steer.EditRequest
		after string
		want  []Span
	}{
		{
			name:  "a write covers the whole file",
			req:   steer.EditRequest{IsWrite: true},
			after: "one\ntwo\nthree",
			want:  []Span{{Start: 1, End: 3}},
		},
		{
			name: "a single changed line",
			req: steer.EditRequest{Replacements: []steer.Replacement{{
				Old: "package a\nfunc Old() {}\n",
				New: "package a\nfunc New() {}\n",
			}}},
			after: "package a\nfunc New() {}\n",
			want:  []Span{{Start: 2, End: 2}},
		},
		{
			name: "a changed block of two lines",
			req: steer.EditRequest{Replacements: []steer.Replacement{{
				Old: "a\nb\nc\n",
				New: "a\nx\ny\nc\n",
			}}},
			after: "a\nx\ny\nc\n",
			want:  []Span{{Start: 2, End: 3}},
		},
		{
			name: "the new text matches every occurrence",
			req: steer.EditRequest{Replacements: []steer.Replacement{{
				Old: "return 2", New: "return 1",
			}}},
			after: "func F() {\n\treturn 1\n}\nfunc G() {\n\treturn 1\n}\n",
			want:  []Span{{Start: 2, End: 2}, {Start: 5, End: 5}},
		},
		{
			name: "a deletion has no span",
			req: steer.EditRequest{Replacements: []steer.Replacement{{
				Old: "a\nb\n", New: "",
			}}},
			after: "a\n",
		},
		{
			name: "an unchanged replacement has no span",
			req: steer.EditRequest{Replacements: []steer.Replacement{{
				Old: "a\n", New: "a\n",
			}}},
			after: "a\n",
		},
		{
			name: "a changed block in a CRLF file",
			req: steer.EditRequest{Replacements: []steer.Replacement{{
				Old: "a\nb\nc\n",
				New: "a\nx\ny\nc\n",
			}}},
			after: "a\r\nx\r\ny\r\nc\r\n",
			want:  []Span{{Start: 2, End: 3}},
		},
		{
			name: "a CRLF replacement in an LF file",
			req: steer.EditRequest{Replacements: []steer.Replacement{{
				Old: "a\r\nb\r\nc\r\n",
				New: "a\r\nx\r\ny\r\nc\r\n",
			}}},
			after: "a\nx\ny\nc\n",
			want:  []Span{{Start: 2, End: 3}},
		},
		{
			name: "multiple replacements keep their order",
			req: steer.EditRequest{Replacements: []steer.Replacement{
				{Old: "first\n", New: "one\n"},
				{Old: "second\n", New: "two\n"},
			}},
			after: "one\ntwo\n",
			want:  []Span{{Start: 1, End: 1}, {Start: 2, End: 2}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := Spans(testCase.req, testCase.after)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Spans() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func reminder(rule, file, scope string, line int) review.Reminder {
	return review.Reminder{
		Analyzer: rule, FilePath: file, Scope: scope, LineNumber: line,
		Text: "message", Hint: "hint",
	}
}

func TestPick(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		found      []review.Reminder
		spans      []Span
		want       []review.Reminder
		wantClaims []string
	}{
		{
			name:  "nothing found",
			spans: []Span{{Start: 3, End: 5}},
		},
		{
			name:  "a finding outside the changed span does not claim",
			found: []review.Reminder{reminder("loose-dict", "a.go", "Fetch", 2)},
			spans: []Span{{Start: 3, End: 5}},
		},
		{
			name: "span edges are included",
			found: []review.Reminder{
				reminder("loose-dict", "a.go", "Fetch", 3),
				reminder("loose-dict", "a.go", "Fetch", 5),
			},
			spans: []Span{{Start: 3, End: 5}},
			want: []review.Reminder{
				reminder("loose-dict", "a.go", "Fetch", 3),
				reminder("loose-dict", "a.go", "Fetch", 5),
			},
			wantClaims: []string{"loose-dict\x00a.go\x00Fetch"},
		},
		{
			name: "two points of one function share one claim",
			found: []review.Reminder{
				reminder("loose-dict", "a.go", "Fetch", 3),
				reminder("loose-dict", "a.go", "Fetch", 4),
			},
			spans: []Span{{Start: 3, End: 5}},
			want: []review.Reminder{
				reminder("loose-dict", "a.go", "Fetch", 3),
				reminder("loose-dict", "a.go", "Fetch", 4),
			},
			wantClaims: []string{"loose-dict\x00a.go\x00Fetch"},
		},
		{
			name: "different rule file or scope claim separately",
			found: []review.Reminder{
				reminder("loose-dict", "a.go", "Fetch", 3),
				reminder("field-shape", "a.go", "Fetch", 4),
				reminder("loose-dict", "b.go", "Fetch", 4),
				reminder("loose-dict", "a.go", "Other", 4),
			},
			spans: []Span{{Start: 3, End: 5}},
			want: []review.Reminder{
				reminder("loose-dict", "a.go", "Fetch", 3),
				reminder("field-shape", "a.go", "Fetch", 4),
				reminder("loose-dict", "b.go", "Fetch", 4),
				reminder("loose-dict", "a.go", "Other", 4),
			},
			wantClaims: []string{
				"loose-dict\x00a.go\x00Fetch",
				"field-shape\x00a.go\x00Fetch",
				"loose-dict\x00b.go\x00Fetch",
				"loose-dict\x00a.go\x00Other",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			claimed := map[string]bool{}
			var keys []string
			claim := func(key string) bool {
				keys = append(keys, key)
				if claimed[key] {
					return false
				}
				claimed[key] = true
				return true
			}
			got := Pick(testCase.found, testCase.spans, claim)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Pick() = %+v, want %+v", got, testCase.want)
			}
			if !slices.Equal(keys, testCase.wantClaims) {
				t.Fatalf("claim keys = %q, want %q", keys, testCase.wantClaims)
			}
			if len(testCase.found) > 0 &&
				testCase.name == "two points of one function share one claim" {
				if again := Pick(testCase.found, testCase.spans, claim); len(again) != 0 {
					t.Fatalf("second Pick() = %+v, want none", again)
				}
			}
		})
	}
}

func TestNotice(t *testing.T) {
	t.Parallel()

	if got := Notice(nil); got != "" {
		t.Fatalf("Notice(nil) = %q, want empty", got)
	}
	first := review.Reminder{
		Analyzer: "loose-dict", FilePath: "pkg/a.go", Scope: "Fetch", LineNumber: 9,
		Text: "public Fetch takes or returns map[string]any",
		Hint: "name the fields in a type and pass that; an untyped map stays at the I/O edge",
	}
	four := make([]review.Reminder, 0, 4)
	for line := 1; line <= 4; line++ {
		hit := first
		hit.LineNumber = line
		four = append(four, hit)
	}
	one := "Said once, about the lines you just changed in pkg/a.go:\n" +
		"  line 9, loose-dict: public Fetch takes or returns map[string]any\n" +
		"    clean way: " +
		"name the fields in a type and pass that; an untyped map stays at the I/O edge\n" +
		"If it is on purpose, leave it as it is: nothing fails and it is not repeated."
	capped := "Said once, about the lines you just changed in pkg/a.go:\n" +
		"  line 1, loose-dict: public Fetch takes or returns map[string]any\n" +
		"    clean way: " +
		"name the fields in a type and pass that; an untyped map stays at the I/O edge\n" +
		"  line 2, loose-dict: public Fetch takes or returns map[string]any\n" +
		"    clean way: " +
		"name the fields in a type and pass that; an untyped map stays at the I/O edge\n" +
		"  line 3, loose-dict: public Fetch takes or returns map[string]any\n" +
		"    clean way: " +
		"name the fields in a type and pass that; an untyped map stays at the I/O edge\n" +
		"  ... and 1 more\n" +
		"If it is on purpose, leave it as it is: nothing fails and it is not repeated."
	testCases := []struct {
		name string
		hits []review.Reminder
		want string
	}{
		{name: "one finding", hits: []review.Reminder{first}, want: one},
		{name: "more than three are counted", hits: four, want: capped},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := Notice(testCase.hits)
			if got != testCase.want {
				t.Fatalf("Notice() = %q, want %q", got, testCase.want)
			}
			if strings.Contains(got, "line 4") {
				t.Fatalf("Notice() listed past the cap: %q", got)
			}
		})
	}
}
