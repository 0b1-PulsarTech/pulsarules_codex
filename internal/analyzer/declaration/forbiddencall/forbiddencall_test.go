package forbiddencall

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func entries(t *testing.T, raw ...any) []banlist.Entry {
	t.Helper()

	got, problem := banlist.Decode(raw, "callee")
	if problem != "" {
		t.Fatal(problem)
	}
	return got
}

func TestCheckFile_Matching(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		lang   language.ID
		call   syntax.Call
		callee string
		want   int
	}{
		{"bare name", language.TypeScript, syntax.Call{Name: "setTimeout"}, "setTimeout", 1},
		{
			"bare name on a global", language.TypeScript,
			syntax.Call{Receiver: "window", Name: "setTimeout"},
			"setTimeout", 1,
		},
		{
			"bare name on an object", language.TypeScript,
			syntax.Call{Receiver: "queue", Name: "setTimeout"},
			"setTimeout", 0,
		},
		{
			"go qualified", language.Go,
			syntax.Call{Package: "time", Receiver: "time", Name: "Sleep"},
			"time.Sleep", 1,
		},
		{
			"go other package", language.Go,
			syntax.Call{Package: "clock", Receiver: "clock", Name: "Sleep"},
			"time.Sleep", 0,
		},
		{
			"go qualified is not bare", language.Go,
			syntax.Call{Package: "time", Receiver: "time", Name: "Sleep"},
			"Sleep", 0,
		},
		{
			"python qualified", language.Python,
			syntax.Call{Package: "time", Receiver: "time", Name: "sleep"},
			"time.sleep", 1,
		},
		{
			"dart static member", language.Dart,
			syntax.Call{Receiver: "Timer", Name: "periodic"},
			"Timer.periodic", 1,
		},
		{
			"namespace covers its members", language.Svelte,
			syntax.Call{Receiver: "$effect", Name: "pre"},
			"$effect", 1,
		},
		{"rune call", language.Svelte, syntax.Call{Name: "$effect"}, "$effect", 1},
		{"unrelated call", language.Svelte, syntax.Call{Name: "$derived"}, "$effect", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := &syntax.File{
				Language: testCase.lang, Caps: syntax.CapCalls,
				Calls: []syntax.Call{testCase.call},
			}
			got := NewAnalyzer().checkFile(
				pass.FileChange{Path: "src/a"}, file, entries(t, testCase.callee),
			)
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
		})
	}
}

func TestCheckFile_AllowAndMessage(t *testing.T) {
	t.Parallel()

	ban := map[string]any{
		"callee": "$effect", "message": "use $derived", "allow": []any{"src/lib/framework/**"},
	}
	file := &syntax.File{
		Language: language.Svelte, Caps: syntax.CapCalls,
		Calls: []syntax.Call{{Name: "$effect", Line: 4}},
	}
	testCases := []struct {
		name           string
		path           string
		entries        []banlist.Entry
		want           int
		wantSuggestion string
	}{
		{"message names the replacement", "src/a.svelte", entries(t, ban), 1, "use $derived"},
		{"allowed path", "src/lib/framework/a.svelte", entries(t, ban), 0, ""},
		{"default message", "src/a.svelte", entries(t, "$effect"), 1, defaultSuggestion},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := NewAnalyzer().checkFile(pass.FileChange{Path: testCase.path}, file, testCase.entries)
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
			if testCase.want == 0 {
				return
			}
			want := NewAnalyzer().reporter.At(
				testCase.path,
				4,
				"call to $effect is forbidden in this project",
				testCase.wantSuggestion,
			)
			if got[0] != want {
				t.Fatalf("finding = %+v, want %+v", got[0], want)
			}
		})
	}
}
