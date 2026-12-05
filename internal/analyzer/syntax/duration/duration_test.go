package duration

import (
	"go/parser"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestGo(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		expr string
		want Measure
	}{
		{name: "a unit alone", expr: "time.Second", want: Measure{1000, 1000, true}},
		{name: "a literal times a unit", expr: "5 * time.Second", want: Measure{5000, 1000, true}},
		{
			name: "a unit times a literal",
			expr: "(time.Minute * 2)",
			want: Measure{120000, 60000, true},
		},
		{
			name: "a fractional unit",
			expr: "250 * time.Microsecond",
			want: Measure{0.25, 0.001, true},
		},
		{
			name: "a variable count keeps only the unit",
			expr: "n * time.Second",
			want: Measure{Unit: 1000},
		},
		{name: "a bare literal is no duration", expr: "5", want: Measure{}},
		{name: "two units are no duration", expr: "time.Second * time.Second", want: Measure{}},
		{name: "a sum is no duration", expr: "time.Second + time.Minute", want: Measure{}},
		{name: "an unknown selector is no duration", expr: "cfg.Timeout", want: Measure{}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			expr, err := parser.ParseExpr(testCase.expr)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if got := Go(expr); got != testCase.want {
				t.Fatalf("Go(%s) = %+v, want %+v", testCase.expr, got, testCase.want)
			}
		})
	}
}

func TestScalar(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		lang language.ID
		text string
		want Measure
	}{
		{
			name: "typescript reads milliseconds",
			lang: language.TypeScript,
			text: "60_000",
			want: Measure{Millis: 60000, HasMillis: true},
		},
		{
			name: "python reads seconds",
			lang: language.Python,
			text: "0.5",
			want: Measure{Millis: 500, HasMillis: true},
		},
		{name: "a non-number has no millis", lang: language.Python, text: "0x1f", want: Measure{}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Scalar(testCase.lang, testCase.text); got != testCase.want {
				t.Fatalf("Scalar(%s) = %+v, want %+v", testCase.text, got, testCase.want)
			}
		})
	}
}
