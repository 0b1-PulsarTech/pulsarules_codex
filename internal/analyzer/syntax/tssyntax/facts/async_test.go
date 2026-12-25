package facts

import (
	"slices"
	"testing"
)

type asyncFact struct {
	Name, Class     string
	Async, TopLevel bool
}

func TestFunctionAsync(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []asyncFact
	}{
		{
			name: "async modifier",
			text: "async function save() {}\n",
			want: []asyncFact{{Name: "save", Async: true, TopLevel: true}},
		},
		{
			name: "promise return type",
			text: "export function save(): Promise<void> { return store(); }\n",
			want: []asyncFact{{Name: "save", Async: true, TopLevel: true}},
		},
		{
			name: "async arrow bound to a constant",
			text: "const save = async () => {};\n",
			want: []asyncFact{{Name: "save", Async: true, TopLevel: true}},
		},
		{
			name: "async generator is not awaited",
			text: "async function* save() {}\n",
			want: []asyncFact{{Name: "save", TopLevel: true}},
		},
		{
			name: "union return is not certain",
			text: "function save(): Promise<void> | void {}\n",
			want: []asyncFact{{Name: "save", TopLevel: true}},
		},
		{
			name: "class method",
			text: "class Repo { async save() {} }\n",
			want: []asyncFact{{Name: "save", Class: "Repo", Async: true}},
		},
		{
			name: "nested function is not top level",
			text: "function outer() { async function save() {} }\n",
			want: []asyncFact{{Name: "outer", TopLevel: true}, {Name: "save", Async: true}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []asyncFact
			for _, fn := range functionsOf(t, testCase.text, Options{}).out {
				got = append(got, asyncFact{
					Name: fn.Name, Class: fn.Class, Async: fn.Async, TopLevel: fn.TopLevel,
				})
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("functions = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
