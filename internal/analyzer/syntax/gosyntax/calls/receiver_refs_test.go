package calls

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollectReceiverRefs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []syntax.Ref
	}{
		{
			name: "package value used as a method receiver",
			body: "package p\n\nimport \"net/http\"\n\nfunc f() {\n\thttp.DefaultClient.Do(nil)\n}\n",
			want: []syntax.Ref{
				{Line: 6, Package: "net/http", Name: "DefaultClient", Produced: true},
			},
		},
		{
			name: "local value receiver is not a package ref",
			body: "package p\n\nfunc f() {\n\tsrv.client.Do(nil)\n}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var got []syntax.Ref
			for _, ref := range collect(t, testCase.body).Refs {
				if ref.Name != "" {
					got = append(got, ref)
				}
			}
			if !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("refs = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
