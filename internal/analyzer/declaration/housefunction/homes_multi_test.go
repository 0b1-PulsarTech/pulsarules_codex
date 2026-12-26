package housefunction

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func homesParam(homes ...string) pass.ParamSet {
	entries := make([]any, 0, len(homes))
	for _, home := range homes {
		entries = append(entries, map[string]any{"home": home})
	}
	return pass.ParamSet{paramHomes: entries}
}

func TestAnalyze_MultipleHomes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		files       map[string]string
		homes       []string
		want        []string
		wantMessage string
	}{
		{
			name: "two homes with the same export are silent",
			files: map[string]string{
				"web/one/wait.mjs": "export function waitFor() {}\n",
				"web/two/wait.mjs": "export function waitFor() {}\n",
			},
			homes: []string{"web/one/wait.mjs", "web/two/wait.mjs"},
		},
		{
			name: "third file cites the first entry once",
			files: map[string]string{
				"web/one/wait.mjs": "export function waitFor() {}\n",
				"web/two/wait.mjs": "export function waitFor() {}\n",
				"src/app.mjs":      "const waitFor = () => {};\n",
			},
			homes:       []string{"web/one/wait.mjs", "web/two/wait.mjs"},
			want:        []string{"src/app.mjs:1"},
			wantMessage: "func waitFor is already exported by web/one/wait.mjs",
		},
		{
			name: "file of one home repeating another home is silent",
			files: map[string]string{
				"web/one/wait.mjs": "export function sleep() {}\nconst waitFor = () => {};\n",
				"web/two/wait.mjs": "export function waitFor() {}\n",
			},
			homes: []string{"web/one/*.mjs", "web/two/wait.mjs"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := findingsOf(t, testCase.files, homesParam(testCase.homes...))
			fileSpots := spots(got)
			slices.Sort(fileSpots)
			if !slices.Equal(fileSpots, testCase.want) {
				t.Fatalf("findings = %v, want %v", fileSpots, testCase.want)
			}
			if testCase.wantMessage != "" && got[0].Message != testCase.wantMessage {
				t.Fatalf("message = %q, want %q", got[0].Message, testCase.wantMessage)
			}
		})
	}
}
