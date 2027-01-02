package skillrank

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type corpusCase struct {
	Split    string   `yaml:"split"`
	Prompt   string   `yaml:"prompt"`
	Turns    []string `yaml:"turns"`
	Tools    []string `yaml:"tools"`
	Files    []string `yaml:"files"`
	Thinking string   `yaml:"thinking"`
	Expect   []string `yaml:"expect"`
}

type corpusFile struct {
	Cases []corpusCase `yaml:"cases"`
}

type metrics struct {
	precision float64
	recall    float64
	scored    int
	silent    int
	silentBad int
	misses    []string
}

func loadCorpus(tb testing.TB) []corpusCase {
	tb.Helper()
	raw, err := os.ReadFile("testdata/corpus.yaml")
	if err != nil {
		tb.Fatalf("read corpus: %v", err)
	}
	var file corpusFile
	if err = safeyaml.UnmarshalStrict(raw, &file); err != nil {
		tb.Fatalf("parse corpus: %v", err)
	}
	return file.Cases
}

func realRanker(tb testing.TB) *Ranker {
	tb.Helper()
	index, _, err := knowledge.Load("")
	if err != nil {
		tb.Fatalf("load embedded knowledge: %v", err)
	}
	return New(index)
}

func (ranker *Ranker) everyLanguage() []string {
	var found []string
	for _, skill := range ranker.catalog.index.Skills {
		found = append(found, skill.Languages...)
	}
	return found
}

func evaluate(ranker *Ranker, cases []corpusCase, limit int) metrics {
	var result metrics
	for _, testCase := range cases {
		picks := ranker.Rank(Signals{
			Prompt: testCase.Prompt, Turns: testCase.Turns, Tools: testCase.Tools,
			Files: testCase.Files, Thinking: testCase.Thinking,
		}, Options{Limit: limit, Languages: ranker.everyLanguage()})
		if len(testCase.Expect) == 0 {
			result.silent++
			if len(picks) > 0 {
				result.silentBad++
			}
			continue
		}
		hits := 0
		for _, pick := range picks {
			if slices.Contains(testCase.Expect, pick.Skill) {
				hits++
			}
		}
		result.scored++
		if hits == 0 {
			result.misses = append(
				result.misses,
				testCase.Prompt+" => "+strings.Join(skillIDs(picks), ","),
			)
		}
		if len(picks) > 0 {
			result.precision += float64(hits) / float64(len(picks))
		}
		result.recall += float64(hits) / float64(len(testCase.Expect))
	}
	result.precision /= float64(max(result.scored, 1))
	result.recall /= float64(max(result.scored, 1))
	return result
}

func splitCases(cases []corpusCase, split string) []corpusCase {
	return slices.DeleteFunc(
		slices.Clone(cases),
		func(item corpusCase) bool { return item.Split != split },
	)
}

func TestCorpusShape(t *testing.T) {
	t.Parallel()
	cases := loadCorpus(t)
	if len(cases) < 120 {
		t.Fatalf("corpus has %d cases, want at least 120", len(cases))
	}
	if paraphrase := len(splitCases(cases, "paraphrase")); paraphrase*2 < len(cases) {
		t.Fatalf("only %d of %d cases are paraphrases, want at least half", paraphrase, len(cases))
	}
	index, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	for _, testCase := range cases {
		for _, id := range testCase.Expect {
			if !index.SkillExists(id) {
				t.Fatalf("corpus expects unknown skill %q", id)
			}
		}
	}
}

func TestRealIndexTopPick(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		prompt string
		want   string
	}{
		{prompt: "rebuild a squashed commit into clean incremental history", want: "git-history"},
		{prompt: "add tracing spans around the checkout use case", want: "observability"},
		{
			prompt: "the provider returns 503 now and then, retry with backoff",
			want:   "retry-backoff",
		},
		{
			prompt: "write a SvelteKit load and an enhanced form action",
			want:   "sveltekit-ssr-hydration",
		},
		{
			prompt: "implement the relay worker that publishes outbox events",
			want:   "eventing-outbox",
		},
	}
	ranker := realRanker(t)
	for _, testCase := range testCases {
		t.Run(testCase.want, func(t *testing.T) {
			t.Parallel()
			picks := ranker.Rank(
				Signals{Prompt: testCase.prompt}, Options{Languages: ranker.everyLanguage()},
			)
			t.Logf("%q => %v", testCase.prompt, skillIDs(picks))
			if len(picks) == 0 || picks[0].Skill != testCase.want {
				t.Fatalf(
					"top pick of %q = %v, want %q",
					testCase.prompt,
					skillIDs(picks),
					testCase.want,
				)
			}
		})
	}
}

func TestEvalGate(t *testing.T) {
	t.Parallel()
	const tolerance = 0.05
	baseline := struct{ topOneRecall, topThreePrecision, topThreeRecall float64 }{
		0.831,
		0.566,
		0.898,
	}
	ranker := realRanker(t)
	cases := loadCorpus(t)
	topOne := evaluate(ranker, cases, 1)
	topThree := evaluate(ranker, cases, 3)
	held := evaluate(ranker, splitCases(cases, "paraphrase"), 3)
	t.Logf("P@1=%.3f R@1=%.3f P@3=%.3f R@3=%.3f scored=%d", topOne.precision, topOne.recall,
		topThree.precision, topThree.recall, topThree.scored)
	t.Logf("paraphrase held-out P@3=%.3f R@3=%.3f", held.precision, held.recall)
	t.Logf("silent prompts=%d answered=%d", topThree.silent, topThree.silentBad)
	for _, miss := range topThree.misses {
		t.Logf("miss: %s", miss)
	}
	if topThree.precision < baseline.topThreePrecision-tolerance ||
		topThree.recall < baseline.topThreeRecall-tolerance ||
		topOne.recall < baseline.topOneRecall-tolerance {
		t.Fatalf("quality fell below baseline minus %.2f", tolerance)
	}
}
