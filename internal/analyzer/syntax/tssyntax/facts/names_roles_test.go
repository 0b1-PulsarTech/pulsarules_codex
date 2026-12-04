package facts

import (
	"slices"
	"testing"
)

type roleWant struct {
	Name                     string
	Judged, Sibling, Derived bool
}

func TestNameRoles(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []roleWant
	}{
		{
			name: "declarations are judged and members are not",
			text: "function run(a: Foo) {}\nclass Box { size = 1; grow(by: number) {} }\n" +
				"interface Shape { area(w: number): void }\nconst limit = 1;\n",
			want: []roleWant{
				{"run", true, true, false},
				{"a", true, true, false},
				{"Box", true, true, false},
				{"size", false, false, false},
				{"grow", true, true, false},
				{"by", true, true, false},
				{"Shape", true, true, false},
				{"area", false, false, false},
				{"w", false, false, false},
				{"limit", true, true, false},
			},
		},
		{
			name: "closures and function expressions are not judged",
			text: "const fn = (value: Foo) => value;\n" +
				"function outer() { items.map(function named(item) { return item }); }\n",
			want: []roleWant{
				{"fn", true, true, false},
				{"value", false, false, false},
				{"outer", true, true, false},
				{"named", false, false, false},
				{"item", false, false, false},
			},
		},
		{
			name: "a binding named after its type is derived",
			text: "const user: User = load();\nconst config = new Config();\n" +
				"const box = new ns.Box();\nlet other = make();\n" +
				"function f(user: User, item: Item[], count: number) {}\n",
			want: []roleWant{
				{"user", true, true, true},
				{"config", true, true, true},
				{"box", true, true, true},
				{"other", true, true, false},
				{"f", true, true, false},
				{"user", true, true, true},
				{"item", true, true, true},
				{"count", true, true, false},
			},
		},
		{
			name: "loop variables and catch parameters are judged",
			text: "for (const entry of list) {}\ntry {} catch (err) {}\n",
			want: []roleWant{{"entry", true, true, false}, {"err", true, true, false}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []roleWant
			for _, found := range roleNamesOf(t, testCase.text) {
				got = append(got, roleWant{
					found.Name, found.Judged, found.Sibling, found.TypeDerived,
				})
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("roles\n got %+v\nwant %+v", got, testCase.want)
			}
		})
	}
}
