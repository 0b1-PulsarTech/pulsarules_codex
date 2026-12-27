package message

import (
	"errors"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type historyStub struct {
	messages []vcs.Message
	err      error
}

var _ historyReader = historyStub{}

func (stub historyStub) RangeMessages(string) ([]vcs.Message, error) {
	return stub.messages, stub.err
}

func chained(texts ...string) []vcs.Message {
	messages := make([]vcs.Message, len(texts))
	for idx, text := range texts {
		messages[idx] = vcs.Message{Hash: hashAt(idx), Parent: "base", Text: text}
		if idx > 0 {
			messages[idx].Parent = hashAt(idx - 1)
		}
	}
	return messages
}

func hashAt(idx int) string { return "abcdef" + string(rune('0'+idx)) + "99" }

func TestAnalyzer_AnalyzeRange(t *testing.T) {
	t.Parallel()

	merged := chained(":bug: fix: One", "Merge pull request #1 from side", ":bug: fix: Two")
	merged[1].IsMerge = true
	testCases := []struct {
		name string
		repo historyStub
		want []string
	}{
		{
			"clean commits",
			historyStub{messages: chained(":bug: fix: One", ":memo: docs: Two")},
			nil,
		},
		{
			"a bad subject names its commit",
			historyStub{messages: chained(":memo: docs: Good", ":bug: fix: bad.")},
			[]string{
				"commit-desc-capitalize: commit abcdef1: description must start with a capital letter",
				"commit-desc-no-period: commit abcdef1: description must not end with a period",
			},
		},
		{
			"an emoji repeated inside the range",
			historyStub{messages: chained(":bug: fix: One", ":bug: fix: Two")},
			[]string{
				"commit-emoji-repeat: commit abcdef1: emoji :bug: already appears in the last 5 " +
					"commits; every commit in that window needs a distinct emoji",
			},
		},
		{
			"a merge is not judged and its successor starts a new window",
			historyStub{messages: merged},
			nil,
		},
		{
			"commits of two interleaved branches do not share a window",
			historyStub{messages: []vcs.Message{
				{Hash: hashAt(0), Parent: "base", Text: ":bug: fix: One"},
				{Hash: hashAt(1), Parent: "other", Text: ":bug: fix: Two"},
			}},
			nil,
		},
		{
			"an unreadable range",
			historyStub{err: errors.New("git failed")},
			[]string{`commit-lint: cannot read the history range "base..HEAD" (git failed)`},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			analyzer := newTestAnalyzer(t).WithRange(testCase.repo, "base..HEAD")
			var got []string
			for _, hit := range analyzer.Analyze(&pass.Context{}) {
				got = append(got, hit.AnalyzerID+": "+hit.Message)
				if hit.RuleID != commitRule {
					t.Errorf("rule = %q, want %q", hit.RuleID, commitRule)
				}
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}
