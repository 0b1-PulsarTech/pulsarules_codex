package facts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func exportNameCases() []nameCase {
	return []nameCase{
		{
			name: "namespace members are not exported",
			text: "export namespace Ns {\n  export function inner() {}\n  export const value = " +
				"1;\n}\n",
			want: []syntax.Name{
				{Name: "Ns", Kind: syntax.NameType, Line: 1, Exported: true},
				{Name: "inner", Kind: syntax.NameFunction, Line: 2},
				{Name: "value", Kind: syntax.NameConstant, Line: 3},
			},
		},
		{
			name: "export list marks local names",
			text: "function a() {}\nconst b = 1;\nconst c = 2;\nclass D {}\nexport { a, b as " +
				"renamed };\n",
			want: []syntax.Name{
				{Name: "a", Kind: syntax.NameFunction, Line: 1, Exported: true},
				{Name: "b", Kind: syntax.NameConstant, Line: 2, Exported: true},
				{Name: "c", Kind: syntax.NameConstant, Line: 3},
				{Name: "D", Kind: syntax.NameType, Line: 4},
			},
		},
		{
			name: "props rune is not exported",
			text: "let { label } = $props();\n",
			want: []syntax.Name{
				{Name: "label", Kind: syntax.NameVariable, Line: 1},
			},
		},
		{
			name: "re-export does not mark locals",
			text: "function a() {}\nexport { a } from './other';\n",
			want: []syntax.Name{
				{Name: "a", Kind: syntax.NameFunction, Line: 1},
			},
		},
		{
			name: "exported destructuring and nested local",
			text: "export const { first, second } = pair;\nfunction f() { const inner = 1; }\n" +
				"export { inner };\n",
			want: []syntax.Name{
				{Name: "first", Kind: syntax.NameConstant, Line: 1, Exported: true},
				{Name: "second", Kind: syntax.NameConstant, Line: 1, Exported: true},
				{Name: "f", Kind: syntax.NameFunction, Line: 2},
				{Name: "inner", Kind: syntax.NameConstant, Line: 2},
			},
		},
	}
}

func TestExportedNames(t *testing.T) {
	t.Parallel()

	testCases := exportNameCases()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := namesOf(t, testCase.text)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("names\n got %+v\nwant %+v", got, testCase.want)
			}
		})
	}
}

func TestExports_Implicit(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		text   string
		target string
		want   bool
	}{
		{
			name:   "decorated exported class",
			text:   "@Component({}) export class Panel {}\n",
			target: "Panel",
			want:   true,
		},
		{
			name:   "plain exported class",
			text:   "export class Plain {}\n",
			target: "Plain",
			want:   false,
		},
		{
			name:   "default function",
			text:   "export default function run() {}\n",
			target: "run",
			want:   true,
		},
		{
			name:   "default class",
			text:   "export default class Plain {}\n",
			target: "Plain",
			want:   true,
		},
		{
			name:   "exported function",
			text:   "export function run() {}\n",
			target: "run",
			want:   false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			found := false
			for _, name := range namesOf(t, testCase.text) {
				if name.Name != testCase.target {
					continue
				}
				found = true
				if !name.Exported || name.Implicit != testCase.want {
					t.Fatalf("%s = %+v, want exported Implicit=%v",
						testCase.target, name, testCase.want)
				}
			}
			if !found {
				t.Fatalf("name %q not collected", testCase.target)
			}
		})
	}
}
