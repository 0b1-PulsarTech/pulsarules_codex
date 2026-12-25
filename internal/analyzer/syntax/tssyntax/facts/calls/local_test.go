package calls

import (
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

type rootFact struct {
	Name, Local string
	IsStatement bool
}

func TestCollect_Local(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []rootFact
	}{
		{
			name: "bare statement",
			text: "save();\n",
			want: []rootFact{{Name: "save", IsStatement: true}},
		},
		{
			name: "renamed import keeps the local name",
			text: "import { save as keep } from './repo';\nkeep();\n",
			want: []rootFact{{Name: "save", Local: "keep", IsStatement: true}},
		},
		{
			name: "method on this",
			text: "this.save();\n",
			want: []rootFact{{Name: "save", IsStatement: true}},
		},
		{name: "awaited", text: "await save();\n", want: []rootFact{{Name: "save"}}},
		{name: "voided", text: "void save();\n", want: []rootFact{{Name: "save"}}},
		{
			name: "yielded",
			text: "function* run() { yield save(); }\n",
			want: []rootFact{{Name: "save"}},
		},
		{name: "stored", text: "const one = save();\n", want: []rootFact{{Name: "save"}}},
		{name: "listed", text: "const all = [save()];\n", want: []rootFact{{Name: "save"}}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := tsparse.Parse(testCase.text, core.ScriptKindTS)
			var got []rootFact
			for _, call := range Collect(file, testCase.text).Calls {
				got = append(got, rootFact{
					Name: call.Name, Local: call.Local, IsStatement: call.IsStatement,
				})
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("calls = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
