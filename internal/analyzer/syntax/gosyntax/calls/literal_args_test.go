package calls

import (
	"slices"
	"testing"
)

func TestCollectConstructionArgs(t *testing.T) {
	t.Parallel()

	type keyed struct{ key, text string }
	testCases := []struct {
		name string
		body string
		want []keyed
	}{
		{
			name: "keyed values carry key and source text",
			body: "package p\n\nimport \"net/url\"\n\nvar u = url.URL{Host: h, Path: \"/v1/\" + id}\n",
			want: []keyed{{"Host", "h"}, {"Path", "\"/v1/\" + id"}},
		},
		{
			name: "unkeyed element has no key",
			body: "package p\n\nvar b = box{1}\n",
			want: []keyed{{"", "1"}},
		},
		{
			name: "empty literal has no args",
			body: "package p\n\nvar b = box{}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var got []keyed
			for _, arg := range collect(t, testCase.body).Constructions[0].Args {
				got = append(got, keyed{arg.Key, arg.Text})
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("args = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestCollectGenericConstruction(t *testing.T) {
	t.Parallel()

	body := "package p\n\nvar a = cfg[any]{Path: \"/v1/\" + id}\nvar b = cfg[int, string]{Path: p}\n"
	got := collect(t, body).Constructions
	if len(got) != 2 || got[0].Name != "cfg" || got[1].Name != "cfg" || got[0].Keys[0] != "Path" {
		t.Fatalf("constructions = %+v", got)
	}
}
