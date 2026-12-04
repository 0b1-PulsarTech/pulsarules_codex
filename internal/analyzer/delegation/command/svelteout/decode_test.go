package svelteout

import (
	"os"
	"slices"
	"testing"
)

func TestDecode(t *testing.T) {
	t.Parallel()

	captured, err := os.ReadFile("testdata/machine_verbose.txt")
	if err != nil {
		t.Fatalf("read capture: %v", err)
	}
	testCases := []struct {
		name   string
		output string
		want   []Diagnostic
	}{
		{
			name:   "real svelte-check output",
			output: string(captured),
			want: []Diagnostic{
				{
					Level: "WARNING",
					Code:  "a11y_missing_attribute",
					File:  "src/App.svelte",
					Line:  5,
					Message: "`<img>` element should have an alt attribute\n" +
						"https://svelte.dev/e/a11y_missing_attribute",
				},
				{
					Level: "ERROR", Code: "2322", File: "src/App.svelte", Line: 2,
					Message: "Type 'string' is not assignable to type 'number'.",
				},
			},
		},
		{
			name: "hint level and a numeric code",
			output: `1 {"type":"HINT","filename":"a.ts","start":{"line":0,"character":0},` +
				`"message":"m","code":6133,"source":"ts"}` + "\n",
			want: []Diagnostic{{Level: "HINT", Code: "6133", File: "a.ts", Line: 1, Message: "m"}},
		},
		{name: "framing lines only", output: "1 START \"/work/acme/app\"\n1 COMPLETED 0 FILES\n"},
		{name: "a broken line is skipped", output: "1 {not json\n"},
		{name: "empty output", output: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Decode([]byte(testCase.output)); !slices.Equal(got, testCase.want) {
				t.Errorf("Decode() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
