package names

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type interfaceSite struct {
	Name       string
	Interface  bool
	Constraint bool
	Embeds     string
}

func TestCollect_InterfaceFacts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []interfaceSite
	}{
		{
			name: "method interface",
			body: "package pkg\n\ntype Store interface{ Get() }\n",
			want: []interfaceSite{{Name: "Store", Interface: true}},
		},
		{
			name: "struct is not an interface",
			body: "package pkg\n\ntype Reply struct{}\n",
			want: []interfaceSite{{Name: "Reply"}},
		},
		{
			name: "union element is a constraint",
			body: "package pkg\n\ntype Number interface{ ~int | ~int64 }\n",
			want: []interfaceSite{{Name: "Number", Interface: true, Constraint: true}},
		},
		{
			name: "comparable and builtin types are constraints",
			body: "package pkg\n\ntype Key interface{ comparable }\n\ntype Num interface{ int }\n",
			want: []interfaceSite{
				{Name: "Key", Interface: true, Constraint: true},
				{Name: "Num", Interface: true, Constraint: true},
			},
		},
		{
			name: "qualified ordered element is a constraint",
			body: "package pkg\n\ntype Ord interface{ cmp.Ordered }\n",
			want: []interfaceSite{{Name: "Ord", Interface: true, Constraint: true}},
		},
		{
			name: "embedded names are kept for the package fixpoint",
			body: "package pkg\n\ntype Top interface{ Mid; io.Reader; Get() }\n",
			want: []interfaceSite{{Name: "Top", Interface: true, Embeds: "Mid"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []interfaceSite
			for _, name := range collectNames(t, testCase.body) {
				if name.Kind == syntax.NameType {
					got = append(got, interfaceSite{
						name.Name, name.Interface, name.Constraint, name.Embeds,
					})
				}
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("interfaces = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
