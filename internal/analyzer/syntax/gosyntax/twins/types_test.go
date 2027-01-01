package twins

import (
	"maps"
	"testing"
)

func TestCollect_Types(t *testing.T) {
	t.Parallel()

	const pair = "\n\tif ok {\n\t\tuse(a)\n\t} else {\n\t\tuse(b)\n\t}\n}\n"
	testCases := []struct {
		name string
		body string
		want map[string]string
	}{
		{
			name: "receiver, parameters and results",
			body: "func (a *node) run(b []string) {" + pair,
			want: map[string]string{"a": "*node", "b": "[]string"},
		},
		{
			name: "var with a type and with a value",
			body: "func run() {\n\tvar a uint8\n\tvar b = 1.5" + pair,
			want: map[string]string{"a": "uint8", "b": "float64"},
		},
		{
			name: "short declarations",
			body: "func run() {\n\ta := &node{}\n\tb := make(map[string]int)" + pair,
			want: map[string]string{"a": "*node", "b": "map[string]int"},
		},
		{
			name: "literals",
			body: "func run() {\n\ta, b := \"x\", false" + pair,
			want: map[string]string{"a": "string", "b": "bool"},
		},
		{
			name: "a type that is not written stays declared",
			body: "func run() {\n\ta, b := get()" + pair,
			want: map[string]string{"a": "", "b": ""},
		},
		{
			name: "declared twice with one type",
			body: "func run() {\n\t{\n\t\tvar a int\n\t}\n\tvar a int\n\tvar b int" + pair,
			want: map[string]string{"a": "int", "b": "int"},
		},
		{
			name: "declared twice with two types",
			body: "func run() {\n\t{\n\t\tvar a int\n\t}\n\tvar a string\n\tvar b int" + pair,
			want: map[string]string{"a": "", "b": "int"},
		},
		{
			name: "a name an anonymous function uses lives in memory",
			body: "func run() {\n\tvar a, b int\n\tf(func() { a++ })" + pair,
			want: map[string]string{"b": "int"},
		},
		{
			name: "a name whose address is taken lives in memory",
			body: "func run() {\n\tvar a, b int\n\tf(&a)" + pair,
			want: map[string]string{"b": "int"},
		},
		{
			name: "a deferred call may read a named result",
			body: "func run() (a int) {\n\tdefer f()\n\tvar b int" + pair,
			want: map[string]string{"b": "int"},
		},
		{
			name: "a package name is not a local",
			body: "var a int\n\nfunc run() {\n\tvar b int" + pair,
			want: map[string]string{"b": "int"},
		},
		{
			name: "the locals of an anonymous function are its own",
			body: "func run() {\n\tvar a int\n\tf(func(b int) {" + pair[:len(pair)-1] + ")\n}\n",
			want: map[string]string{"b": "int"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got map[string]string
			if found := collected(t, testCase.body); len(found) == 1 {
				got = found[0].Types
			}
			if !maps.Equal(got, testCase.want) {
				t.Errorf("Twins types = %v, want %v", got, testCase.want)
			}
		})
	}
}
