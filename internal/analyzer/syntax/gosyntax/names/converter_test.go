package names

import (
	"slices"
	"testing"
)

func TestCollect_ConverterIsImplicit(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []string
	}{
		{"bare directive", "//goverter:converter\ntype Conv interface{ Do() }\n", []string{"Conv"}},
		{
			"spaced directive in a longer comment",
			"// goverter:converter\n// goverter:output:file x.go\ntype Conv interface{ Do() }\n",
			[]string{"Conv"},
		},
		{"detached directive", "//goverter:converter\n\ntype Conv interface{ Do() }\n", nil},
		{"other directive", "//goverter:output:file x.go\ntype Conv interface{ Do() }\n", nil},
		{"struct", "//goverter:converter\ntype Conv struct{}\n", nil},
		{
			"block with one interface",
			"//goverter:converter\ntype (\n\tRow struct{}\n\tConv interface{ Do() }\n)\n",
			[]string{"Conv"},
		},
		{
			"block with two interfaces",
			"//goverter:converter\ntype (\n\tConv interface{ Do() }\n\tStore interface{ Load() }\n)\n",
			nil,
		},
		{
			"directive inside a block",
			"type (\n\t//goverter:converter\n\tConv interface{ Do() }\n\tStore interface{ Load() }\n)\n",
			[]string{"Conv"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, name := range collectNames(t, "package pkg\n\n"+testCase.body) {
				if name.Implicit {
					got = append(got, name.Name)
				}
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("implicit names = %v, want %v", got, testCase.want)
			}
		})
	}
}
