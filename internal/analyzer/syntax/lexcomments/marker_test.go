package lexcomments

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func TestMarkerAt(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		comments []syntax.Comment
		line     int
		want     Marker
		wantOK   bool
	}{
		{
			name: "own line above",
			comments: []syntax.Comment{
				{Line: 4, EndLine: 4, Text: "// pulsarules:streaming sse feed", Own: true},
			},
			line: 5, want: Marker{Line: 4, Reason: "sse feed"}, wantOK: true,
		},
		{
			name: "trailing on the same line",
			comments: []syntax.Comment{
				{Line: 5, EndLine: 5, Text: "// pulsarules:streaming sse feed"},
			},
			line: 5, want: Marker{Line: 5, Reason: "sse feed"}, wantOK: true,
		},
		{
			name: "marker without a reason",
			comments: []syntax.Comment{
				{Line: 4, EndLine: 4, Text: "// pulsarules:streaming", Own: true},
			},
			line: 5, want: Marker{Line: 4}, wantOK: true,
		},
		{
			name: "another marker name",
			comments: []syntax.Comment{
				{Line: 4, EndLine: 4, Text: "// pulsarules:process-lifetime x", Own: true},
			},
			line: 5,
		},
		{
			name: "own line two above",
			comments: []syntax.Comment{
				{Line: 3, EndLine: 3, Text: "// pulsarules:streaming sse feed", Own: true},
			},
			line: 5,
		},
		{
			name: "trailing on the line above",
			comments: []syntax.Comment{
				{Line: 4, EndLine: 4, Text: "// pulsarules:streaming sse feed"},
			},
			line: 5,
		},
	}
	spec := language.ForExtension(".go").Comments
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, ok := MarkerAt(testCase.comments, spec, lexer.MarkerStreaming, testCase.line)
			if ok != testCase.wantOK || got != testCase.want {
				t.Fatalf(
					"MarkerAt = %+v, %v; want %+v, %v",
					got,
					ok,
					testCase.want,
					testCase.wantOK,
				)
			}
		})
	}
}
