package mirror

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestAdvice(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		lang    language.ID
		embed   string
		extract string
		stamp   string
	}{
		{
			"go", language.Go, "embed Small in Big and Wide",
			"extract the shared fields into one type and embed it in each",
			"extract them into one struct such as Timestamps and embed it in each shape",
		},
		{
			"typescript", language.TypeScript,
			"include Small in Big and Wide with an & intersection or extends",
			"extract the shared fields into one type and use it in each with & or extends",
			"extract type Timestamps = {...} and intersect it with & in each shape",
		},
		{
			"python", language.Python, "hold a Small dataclass field in Big and Wide",
			"extract the shared fields into one dataclass and hold it as a field in each",
			"extract a frozen dataclass Timestamps and hold it as a field in each shape",
		},
		{
			"dart", language.Dart, "hold a final Small field in Big and Wide",
			"extract the shared fields into one class and hold it as a final field in each",
			"extract a Timestamps class and hold it as a final field in each shape",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := [3]string{
				EmbedAdvice(testCase.lang, "Small", []string{"Big", "Wide"}),
				ExtractAdvice(testCase.lang), StampAdvice(testCase.lang),
			}
			if got != [3]string{testCase.embed, testCase.extract, testCase.stamp} {
				t.Fatalf("advice = %q", got)
			}
		})
	}
}
