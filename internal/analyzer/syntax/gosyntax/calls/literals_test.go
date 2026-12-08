package calls

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollectConstructions(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []syntax.Call
	}{
		{
			name: "package literal carries import path and keys",
			body: "package p\n\nimport \"net/http\"\n\nvar c = http.Client{Timeout: 1, Transport: t}\n",
			want: []syntax.Call{{
				Line: 5, EndLine: 5, Package: "net/http", Name: "Client", Receiver: "http",
				Keys: []string{"Timeout", "Transport"},
			}},
		},
		{
			name: "empty literal has no keys and pointer literal counts",
			body: "package p\n\nimport \"net/http\"\n\nvar c = &http.Client{}\n",
			want: []syntax.Call{{
				Line: 5, EndLine: 5, Package: "net/http", Name: "Client", Receiver: "http",
			}},
		},
		{
			name: "local type and unkeyed element are marked",
			body: "package p\n\nvar a = box{n: 1}\nvar b = box{1}\nvar c = []int{1}\n",
			want: []syntax.Call{
				{Line: 3, EndLine: 3, Name: "box", Keys: []string{"n"}},
				{Line: 4, EndLine: 4, Name: "box", Keys: []string{"*"}},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := collect(t, testCase.body).Constructions
			for idx := range got {
				got[idx].Args = nil
			}
			if !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("constructions = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
