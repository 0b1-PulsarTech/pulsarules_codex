package filerole

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

func TestAnalyzePortsScriptLanguages(t *testing.T) {
	t.Parallel()

	ports := pass.ParamSet{"roles": []any{"ports"}}
	testCases := []struct {
		name   string
		files  map[string]string
		params pass.ParamSet
		want   []string
	}{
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

func TestAnalyzePortsDart(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"lib/src/users/service.dart": "abstract interface class Store {}\nabstract class Base {}\n",
		"lib/src/users/ports.dart":   "abstract interface class Sender {}\n",
		"lib/src/users/other.dart":   "class Plain {}\n",
	}
	ctx := withRoles(dartfixture.Context(t, files), files, pass.ParamSet{"roles": []any{"ports"}})
	want := []string{"lib/src/users/service.dart"}
	if got := hitFiles(ctx); !slices.Equal(got, want) {
		t.Fatalf("files = %q, want %q", got, want)
	}
}

func TestAnalyzeConverterSpecIsNotAPort(t *testing.T) {
	t.Parallel()

	const (
		marked   = "// goverter:output:file x_gen.go\ntype converter interface{ Convert(string) string }\n"
		unmarked = "type store interface{ Load() }\n"
		head     = "package svc\n\n"
		flagged  = "interface converter is declared outside ports.go"
		storeHit = "interface store is declared outside ports.go"
	)
	testCases := []struct {
		name   string
		source string
		want   string
	}{
		{name: "a marked converter is silent", source: head + "//goverter:converter\n" + marked},
		{name: "a spaced directive counts", source: head + "// goverter:converter\n" + marked},
		{
			name:   "an unmarked interface is reported",
			source: head + marked,
			want:   flagged,
		},
		{
			name:   "only the unmarked one of two is reported",
			source: head + "//goverter:converter\n" + marked + "\n" + unmarked,
			want:   storeHit,
		},
		{
			name:   "a directive above a block with one interface marks it",
			source: head + "//goverter:converter\ntype (\n\tconverter interface{ Convert() }\n)\n",
		},
		{
			name: "other types in the block do not count as interfaces",
			source: head + "//goverter:converter\ntype (\n\trow struct{}\n\n" +
				"\tconverter interface{ Convert() }\n)\n",
		},
		{
			name: "a directive above a block with two interfaces marks neither",
			source: head + "//goverter:converter\ntype (\n\tconverter interface{ Convert() }\n" +
				"\tstore interface{ Load() }\n)\n",
			want: flagged + "; " + storeHit,
		},
		{
			name:   "a blank line detaches the directive",
			source: head + "//goverter:converter\n\n" + marked,
			want:   flagged,
		},
		{
			name:   "prose naming the directive is not the directive",
			source: head + "// Not a goverter:converter spec.\n" + marked,
			want:   flagged,
		},
		{
			name:   "a trailing comment of the line above does not mark",
			source: head + "var _ = 0 //goverter:converter\n" + marked,
			want:   flagged,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := map[string]string{"svc/a.go": testCase.source, "svc/b.go": "package svc\n"}
			var messages []string
			for _, found := range analyze(t, files, "svc/a.go", pass.ParamSet{"roles": "ports"}) {
				messages = append(messages, found.Message)
			}
			if got := strings.Join(messages, "; "); got != testCase.want {
				t.Fatalf("messages = %q, want %q", got, testCase.want)
			}
		})
	}
}
