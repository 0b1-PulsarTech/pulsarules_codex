package skillrank

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func fixtureRanker(t *testing.T) *Ranker {
	t.Helper()
	index, err := knowledge.NewIndex([]knowledge.Skill{
		{ID: "go-style", AlwaysLoad: true, Triggers: []string{"writing a commit message"}},
		{ID: "project-router", Triggers: []string{"any code change"}},
		{
			ID: "commits", Order: 1, Description: "Emoji prefixed commit subjects",
			Triggers: []string{"writing a commit message", "documenting a breaking change"},
		},
		{
			ID:       "git-history",
			Order:    2,
			Triggers: []string{"rebuilding a squashed commit into clean history"},
		},
		{
			ID: "svelte-reactivity", Order: 3, Languages: []string{"svelte"},
			Triggers: []string{"writing a .svelte component with runes"},
		},
		{
			ID: "dart-style", Order: 4, Languages: []string{"dart"},
			Triggers: []string{"writing any .dart file"},
		},
		{ID: "integration-tests", Order: 5},
		{ID: "build", Order: 6, Triggers: []string{"building a container image"}},
	})
	if err != nil {
		t.Fatalf("NewIndex: %v", err)
	}
	index.Router.Baseline.Always = []knowledge.RouterBaselineEntry{{Skill: "go-style"}}
	index.Router.Dispatch = []knowledge.RouterDispatchRow{
		{Signal: "Any test work", Skills: []string{"integration-tests"}},
		{Signal: "Build tooling and codegen", Skills: []string{"build"}},
	}
	return New(index)
}

func skillIDs(picks []Pick) []string {
	ids := make([]string, 0, len(picks))
	for _, pick := range picks {
		ids = append(ids, pick.Skill)
	}
	return ids
}

func TestRank(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name    string
		signals Signals
		options Options
		want    []string
	}{
		{
			name:    "prompt names a trigger",
			signals: Signals{Prompt: "please write a commit message"},
			options: Options{},
			want:    []string{"commits"},
		},
		{
			name:    "baseline and router never listed",
			signals: Signals{Prompt: "writing a commit message for any code change"},
			options: Options{},
			want:    []string{"commits"},
		},
		{
			name:    "unrelated prompt falls under the floor",
			signals: Signals{Prompt: "what is the weather"},
			options: Options{},
			want:    []string{},
		},
		{
			name: "dispatch signal", signals: Signals{Prompt: "we need some test work today"},
			options: Options{}, want: []string{"integration-tests"},
		},
		{
			name: "extension alone", signals: Signals{Files: []string{"/work/acme/lib/view.dart"}},
			options: Options{Languages: []string{"dart"}}, want: []string{"dart-style"},
		},
		{
			name:    "no language suggests no language skill",
			signals: Signals{Files: []string{"/work/acme/view.dart"}},
			options: Options{}, want: []string{},
		},
		{
			name:    "language filter drops other languages",
			signals: Signals{Files: []string{"/work/acme/view.dart"}},
			options: Options{Languages: []string{"go"}},
			want:    []string{},
		},
		{
			name:    "installed filter",
			signals: Signals{Prompt: "writing a commit message"},
			options: Options{
				Installed: func(id string) bool { return id != "commits" },
			},
			want: []string{},
		},
		{
			name: "recent turn counts when prompt is silent", signals: Signals{
				Prompt: "go on",
				Turns:  []string{"rebuilding a squashed commit into clean history"},
			}, options: Options{},
			want: []string{"git-history"},
		},
		{
			name: "thinking and tools contribute", signals: Signals{
				Prompt:   "continue",
				Thinking: "I should be building a container image", Tools: []string{"Bash"},
			},
			options: Options{}, want: []string{"build"},
		},
	}
	ranker := fixtureRanker(t)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := skillIDs(ranker.Rank(testCase.signals, testCase.options))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Rank() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestRankLimitKeepsTheBest(t *testing.T) {
	t.Parallel()
	ranker := fixtureRanker(t)
	signals := Signals{Prompt: "writing a commit message and building a container image"}
	all := ranker.Rank(signals, Options{})
	one := ranker.Rank(signals, Options{Limit: 1})
	if len(all) != 2 || len(one) != 1 || one[0].Skill != all[0].Skill {
		t.Fatalf("all %q, limited %q", skillIDs(all), skillIDs(one))
	}
}

func TestRankPromptOutweighsOlderTurn(t *testing.T) {
	t.Parallel()
	ranker := fixtureRanker(t)
	direct := ranker.Rank(Signals{Prompt: "writing a commit message"}, Options{})
	older := ranker.Rank(
		Signals{Prompt: "go on", Turns: []string{"writing a commit message"}},
		Options{},
	)
	if len(direct) != 1 || len(older) != 1 {
		t.Fatalf("direct %v older %v, want one pick each", direct, older)
	}
	if older[0].Score >= direct[0].Score {
		t.Fatalf("turn score %v not below prompt score %v", older[0].Score, direct[0].Score)
	}
}

func TestRankIsDeterministicAndExplains(t *testing.T) {
	t.Parallel()
	ranker := fixtureRanker(t)
	signals := Signals{Prompt: "writing a commit message", Files: []string{"a.dart"}}
	first := ranker.Rank(signals, Options{})
	second := ranker.Rank(signals, Options{})
	if !slices.EqualFunc(
		first,
		second,
		func(left, right Pick) bool { return left.Skill == right.Skill && left.Score == right.Score },
	) {
		t.Fatalf("two runs differ: %v vs %v", first, second)
	}
	for _, pick := range first {
		if len(pick.Evidence) == 0 {
			t.Fatalf("pick %q has no evidence", pick.Skill)
		}
	}
}
