package calls

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollectFields(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.Field
	}{
		{
			name: "class level annotation with and without a value",
			lines: []string{
				"class Clocked:",
				"    now: Callable[[], datetime]",
				"    span: int = 0",
			},
			want: []syntax.Field{
				{Name: "now", Line: 2, Type: "Callable[[],datetime]"},
				{Name: "span", Line: 3, Type: "int"},
			},
		},
		{
			name: "annotated self attribute",
			lines: []string{
				"class Clocked:",
				"    def __init__(self, now):",
				"        self.now: Callable[[], datetime] = now",
			},
			want: []syntax.Field{{Name: "now", Line: 3, Type: "Callable[[],datetime]"}},
		},
		{
			name:  "local annotation and plain assignment are not fields",
			lines: []string{"def run():", "    now: int = 1", "    other = 2"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := collect(t, testCase.lines...).Fields; !slices.Equal(got, testCase.want) {
				t.Fatalf("fields = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
