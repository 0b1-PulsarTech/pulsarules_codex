package arch

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestImportCycle_Hint(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		ctx  func(t *testing.T) *pass.Context
		want string
	}{
		{
			name: "file cycle",
			ctx: func(t *testing.T) *pass.Context {
				t.Helper()
				return scriptContext(t, map[string]string{
					"src/a.ts": "import { b } from './b';\n",
					"src/b.ts": "import { a } from './a.js';\n",
				})
			},
			want: "break the cycle between the files",
		},
		{
			name: "package cycle",
			ctx: func(t *testing.T) *pass.Context {
				t.Helper()
				return newContext(newBoundaryAndCycleFixture(t))
			},
			want: "extract the shared dependency into a new package",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := NewImportCycleAnalyzer().Analyze(testCase.ctx(t))
			if len(got) != 1 || got[0].Suggestion != testCase.want {
				t.Fatalf("findings = %+v, want one with hint %q", got, testCase.want)
			}
		})
	}
}
