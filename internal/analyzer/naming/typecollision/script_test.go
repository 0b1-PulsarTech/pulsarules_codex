package typecollision

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

func TestAnalyzeScriptLanguages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name: "typescript exported types",
			files: map[string]string{
				"src/users/list.ts":    "export interface ListResponse {}\nexport class Widget {}\n",
				"src/orders/list.ts":   "export type ListResponse = {};\n",
				"src/invoices/list.ts": "export class ListResponse {}\ninterface HiddenRow {}\n",
				"src/ship/list.ts":     "interface HiddenRow {}\n",
				"src/bill/list.ts":     "interface HiddenRow {}\n",
			},
			want: []string{"src/invoices/list.ts", "src/orders/list.ts", "src/users/list.ts"},
		},
		{
			name: "python public classes",
			files: map[string]string{
				"app/users/list.py":    "class ListResponse:\n    pass\n",
				"app/orders/list.py":   "class ListResponse:\n    pass\n",
				"app/invoices/list.py": "class ListResponse:\n    pass\nclass _HiddenRow:\n    pass\n",
				"app/ship/list.py":     "class _HiddenRow:\n    pass\n",
				"app/bill/list.py":     "class _HiddenRow:\n    pass\n",
			},
			want: []string{"app/invoices/list.py", "app/orders/list.py", "app/users/list.py"},
		},
		{
			name: "two packages stay under the threshold",
			files: map[string]string{
				"src/a/list.ts": "export class ListResponse {}\n",
				"src/b/list.ts": "export class ListResponse {}\n",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, hit := range NewAnalyzer().Analyze(scriptfixture.Context(t, testCase.files)) {
				got = append(got, hit.File)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("files = %q, want %q", got, testCase.want)
			}
		})
	}
}
