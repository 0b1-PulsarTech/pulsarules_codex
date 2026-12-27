package lexcomments

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func TestWaiver_At(t *testing.T) {
	t.Parallel()

	const (
		line    = 8
		farLine = 5
	)
	above := func(text string) syntax.Comment {
		return syntax.Comment{Line: line - 1, EndLine: line - 1, Text: text, Own: true}
	}
	testCases := []struct {
		name    string
		comment syntax.Comment
		reach   []syntax.Waiver
		want    Marker
		wantOK  bool
	}{
		{
			name:    "marker",
			comment: above("// pulsarules:unverified-tls lab host"),
			want:    Marker{Line: line - 1, Reason: "lab host"}, wantOK: true,
		},
		{
			name:    "marker without a reason",
			comment: above("// pulsarules:unverified-tls"),
			want:    Marker{Line: line - 1}, wantOK: true,
		},
		{
			name:    "twin with a reason",
			comment: above("//nolint:errcheck, gosec // lab host"),
			want:    Marker{Line: line - 1, Reason: "lab host"}, wantOK: true,
		},
		{name: "twin without a reason", comment: above("//nolint:gosec")},
		{name: "another linter", comment: above("//nolint:errcheck // lab host")},
		{name: "directive quoted in prose", comment: above("// see //nolint:gosec // lab host")},
		{
			name:    "trailing on the line",
			comment: syntax.Comment{Line: line, EndLine: line, Text: "//nolint:gosec // lab host"},
			want:    Marker{Line: line, Reason: "lab host"}, wantOK: true,
		},
		{
			name: "trailing on the line above",
			comment: syntax.Comment{
				Line:    line - 1,
				EndLine: line - 1,
				Text:    "//nolint:gosec // lab host",
			},
		},
		{
			name: "directive above the statement",
			comment: syntax.Comment{
				Line: farLine, EndLine: farLine, Text: "//nolint:gosec // lab host", Own: true,
			},
			reach: []syntax.Waiver{{Line: farLine, EndLine: line}},
			want:  Marker{Line: farLine, Reason: "lab host"}, wantOK: true,
		},
		{
			name: "directive above another statement",
			comment: syntax.Comment{
				Line: farLine, EndLine: farLine, Text: "//nolint:gosec // lab host", Own: true,
			},
			reach: []syntax.Waiver{{Line: farLine, EndLine: line - 1}},
		},
	}
	waiver := Waiver{Marker: lexer.MarkerUnverifiedTLS, Twins: []string{"gosec"}}
	spec := language.ForExtension(".go").Comments
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := &syntax.File{
				Comments: []syntax.Comment{testCase.comment}, Waivers: testCase.reach,
			}
			got, ok := waiver.At(file, spec, line)
			if ok != testCase.wantOK || got != testCase.want {
				t.Fatalf("At() = %+v, %v; want %+v, %v", got, ok, testCase.want, testCase.wantOK)
			}
		})
	}
}
