package filerole

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

func TestAnalyzeErrorsScriptLanguages(t *testing.T) {
	t.Parallel()

	errorsRole := pass.ParamSet{"roles": []any{"errors"}}
	testCases := []struct {
		name   string
		files  map[string]string
		params pass.ParamSet
		want   []string
	}{
		{
			name: "typescript sentinel outside errors",
			files: map[string]string{
				"src/users/service.ts": "export const ErrGone = new Error('gone');\n",
				"src/users/errors.ts":  "export const ErrHome = new Error('home');\n",
				"src/users/other.ts":   "export const ErrText = 'plain';\nexport const limit = 1;\n",
			},
			params: errorsRole,
			want:   []string{"src/users/service.ts"},
		},
		{
			name: "python sentinel outside errors",
			files: map[string]string{
				"app/users/service.py": "ErrGone = ValueError('gone')\nErrCall = make('x')\n",
				"app/users/errors.py":  "ErrHome = KeyError('home')\n",
				"app/users/other.py":   "ErrList = [1]\n",
			},
			params: errorsRole,
			want:   []string{"app/users/service.py"},
		},
		{
			name: "javascript sentinel outside errors",
			files: map[string]string{
				"src/users/service.js": "export const ErrGone = new Error('gone');\n",
				"src/users/errors.js":  "export const ErrHome = new Error('home');\n",
				"src/users/other.js":   "export const limit = 1;\n",
			},
			params: errorsRole,
			want:   []string{"src/users/service.js"},
		},
		{
			name: "a lowercase name is not a sentinel",
			files: map[string]string{
				"src/users/service.ts": "const errGone = new Error('gone');\n",
				"src/users/other.ts":   "export const limit = 1;\n",
			},
			params: errorsRole,
		},
		{
			name: "a lone file is below min_files",
			files: map[string]string{
				"src/users/service.ts": "export const ErrGone = new Error('gone');\n",
			},
			params: errorsRole,
		},
		{
			name: "the ports role alone leaves sentinels alone",
			files: map[string]string{
				"src/users/service.ts": "export const ErrGone = new Error('gone');\n",
				"src/users/other.ts":   "export const limit = 1;\n",
			},
			params: pass.ParamSet{"roles": []any{"ports"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := withRoles(
				scriptfixture.Context(t, testCase.files),
				testCase.files,
				testCase.params,
			)
			if got := hitFiles(ctx); !slices.Equal(got, testCase.want) {
				t.Fatalf("files = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyzeErrorsDart(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"lib/src/users/service.dart": "final ErrGone = NotFoundError('x');\nfinal ErrNum = limit(1);\n",
		"lib/src/users/errors.dart":  "final ErrHome = StateError('home');\n",
		"lib/src/users/other.dart":   "const ErrText = 'plain';\n",
	}
	ctx := withRoles(dartfixture.Context(t, files), files, pass.ParamSet{"roles": []any{"errors"}})
	want := []string{"lib/src/users/service.dart"}
	if got := hitFiles(ctx); !slices.Equal(got, want) {
		t.Fatalf("files = %q, want %q", got, want)
	}
}
