package filerole

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

type portCase struct {
	name   string
	files  map[string]string
	params pass.ParamSet
	want   []string
}

func TestAnalyzePortsScriptLanguages(t *testing.T) {
	t.Parallel()

	runPortCases(t, typescriptPortCases())
	runPortCases(t, pythonPortCases())
}

func runPortCases(t *testing.T, testCases []portCase) {
	t.Helper()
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

func typescriptPortCases() []portCase {
	ports := pass.ParamSet{"roles": []any{"ports"}}
	return []portCase{
		{
			name: "typescript interface with methods outside ports",
			files: map[string]string{
				"src/users/service.ts": "export interface Store { load(id: string): void }\n",
				"src/users/ports.ts":   "export interface Sender { send(): void }\n",
				"src/users/other.ts":   "export interface Props { size: number }\n",
			},
			params: ports,
			want:   []string{"src/users/service.ts"},
		},
		{
			name: "a test file is exempt",
			files: map[string]string{
				"src/users/service.test.ts": "interface Fake { run(): void }\n",
				"src/users/other.ts":        "export class Plain {}\n",
			},
			params: ports,
		},
		{
			name: "the models role alone leaves interfaces alone",
			files: map[string]string{
				"src/users/service.ts": "export interface Store { load(): void }\n",
				"src/users/other.ts":   "export class Plain {}\n",
			},
			params: pass.ParamSet{"roles": []any{"models"}},
		},
		{
			name: "typescript default interface outside ports",
			files: map[string]string{
				"src/users/service.ts": "export default interface Repo { find(): string }\n",
				"src/users/other.ts":   "export class Plain {}\n",
			},
			params: ports,
			want:   []string{"src/users/service.ts"},
		},
	}
}

func pythonPortCases() []portCase {
	ports := pass.ParamSet{"roles": []any{"ports"}}
	return []portCase{
		{
			name: "python protocol and abc outside ports",
			files: map[string]string{
				"app/users/service.py": "class Store(Protocol):\n    pass\nclass Repo(ABC):\n    pass\n",
				"app/users/ports.py":   "class Sender(Protocol):\n    pass\n",
				"app/users/other.py":   "class Plain:\n    pass\n",
			},
			params: ports,
			want:   []string{"app/users/service.py", "app/users/service.py"},
		},
		{
			name: "a lone file is below min_files",
			files: map[string]string{
				"app/users/service.py": "class Store(Protocol):\n    pass\n",
			},
			params: ports,
		},
		{
			name: "python decorated protocol outside ports",
			files: map[string]string{
				"app/users/service.py": "@component\nclass Store(Protocol):\n    pass\n",
				"app/users/other.py":   "class Plain:\n    pass\n",
			},
			params: ports,
			want:   []string{"app/users/service.py"},
		},
	}
}

func TestAnalyzePortsDart(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"lib/src/users/service.dart": "abstract interface class Store {}\nabstract class Base {}\n",
		"lib/src/users/ports.dart":   "abstract interface class Sender {}\n",
		"lib/src/users/other.dart":   "class Plain {}\n",
		"lib/src/users/entry.dart": "@pragma('vm:entry-point')\n" +
			"abstract interface class Repo {}\n",
	}
	ctx := withRoles(dartfixture.Context(t, files), files, pass.ParamSet{"roles": []any{"ports"}})
	want := []string{"lib/src/users/entry.dart", "lib/src/users/service.dart"}
	if got := hitFiles(ctx); !slices.Equal(got, want) {
		t.Fatalf("files = %q, want %q", got, want)
	}
}
