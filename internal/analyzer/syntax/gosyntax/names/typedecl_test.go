package names

import (
	"maps"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type typeSite struct {
	Name         string
	Alias, Local bool
	BlockLine    int
}

func TestCollect_TypeDecls(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []typeSite
	}{
		{
			name: "package level definition",
			body: "package pkg\n\ntype Reply struct{}\n",
			want: []typeSite{{Name: "Reply"}},
		},
		{
			name: "alias",
			body: "package pkg\n\ntype Reply = other.Reply\n",
			want: []typeSite{{Name: "Reply", Alias: true}},
		},
		{
			name: "grouped declaration",
			body: "package pkg\n\ntype (\n\tOne struct{}\n\tTwo = other.Two\n)\n",
			want: []typeSite{{Name: "One", BlockLine: 3}, {Name: "Two", Alias: true, BlockLine: 3}},
		},
		{
			name: "declared inside a function",
			body: "package pkg\n\nfunc run() {\n\ttype Reply struct{}\n}\n",
			want: []typeSite{{Name: "Reply", Local: true}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []typeSite
			for _, name := range collectNames(t, testCase.body) {
				if name.Kind == syntax.NameType {
					got = append(got, typeSite{name.Name, name.Alias, name.Local, name.BlockLine})
				}
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("types = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect_TypeTargets(t *testing.T) {
	t.Parallel()

	const source = "package pkg\n\ntype (\n\tBag map[string]any\n\tRows = []map[string]any\n" +
		"\tOrder struct{}\n\tPort interface{}\n)\n"
	got := map[string]string{}
	for _, name := range collectNames(t, source) {
		if name.Kind == syntax.NameType {
			got[name.Name] = name.Target
		}
	}
	want := map[string]string{
		"Bag": "map[string]any", "Rows": "[]map[string]any", "Order": "", "Port": "",
	}
	if !maps.Equal(got, want) {
		t.Fatalf("targets = %v, want %v", got, want)
	}
}
