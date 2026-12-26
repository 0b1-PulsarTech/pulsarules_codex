package messageshape

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

type parentCase struct {
	name  string
	files map[string]string
	want  []string
}

func classCallSource(declaration, call string) string {
	return declaration + "\nvoid run() {\n  " + call + ";\n}\n"
}

func runParentCases(t *testing.T, testCases []parentCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := dartfixture.Context(t, testCase.files)
			got := spotList(NewAnalyzer().Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestDartProjectClassParentsSilent(t *testing.T) {
	t.Parallel()

	runParentCases(t, []parentCase{
		{
			name: "stateless widget error class",
			files: map[string]string{
				"lib/a.dart": classCallSource(
					"class FormError extends StatelessWidget {}",
					`FormError("Invalid session")`,
				),
			},
		},
		{
			name: "component error class",
			files: map[string]string{
				"lib/a.dart": classCallSource(
					"class ShowError extends Component {}",
					`ShowError("Invalid session")`,
				),
			},
		},
		{
			name: "undeclared non error parent",
			files: map[string]string{
				"lib/a.dart": classCallSource(
					"class LoginError extends BaseIssue {}",
					`LoginError("Invalid session")`,
				),
			},
		},
		{
			name: "failure class with non error parent",
			files: map[string]string{
				"lib/a.dart": classCallSource(
					"class SaveFailure extends StatelessWidget {}",
					`SaveFailure("Invalid session")`,
				),
			},
		},
		{
			name: "deep chain reaches non error",
			files: map[string]string{
				"lib/a.dart": "class BaseIssue extends StatelessWidget {}\n" +
					"class LoginError extends BaseIssue {}\nvoid run() {\n" +
					"  LoginError(\"Invalid session\");\n}\n",
			},
		},
		{
			name: "child of non error suffix class",
			files: map[string]string{
				"lib/a.dart": "class FormError extends StatelessWidget {}\n" +
					"class ChildError extends FormError {}\nvoid run() {\n" +
					"  ChildError(\"Invalid session\");\n}\n",
			},
		},
		{
			name: "duplicate name every parent non error",
			files: map[string]string{
				"lib/a.dart": classCallSource(
					"class FormError extends StatelessWidget {}",
					`FormError("Invalid session")`,
				),
				"lib/b.dart": "class FormError extends Component {}\n",
			},
		},
	})
}
