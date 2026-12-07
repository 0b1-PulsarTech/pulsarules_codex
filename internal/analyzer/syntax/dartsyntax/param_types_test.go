package dartsyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarizeParamTypes(t *testing.T) {
	t.Parallel()
	const text = `class Box {
  Future<int> load(String id, CancelToken token) async => 1;
  Future<int> tail(String id, [CancelToken? token]) async => 1;
  Future<int> named(String id, {CancelToken? token, required int limit}) async => 1;
}
Future<void> top(CancelToken token, List<int> ids) async {}
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": text})["lib/a.dart"]
	if file == nil || file.ParseError != "" {
		t.Fatalf("file = %+v", file)
	}
	testCases := []struct {
		name string
		want []syntax.ParamType
	}{
		{
			"load",
			[]syntax.ParamType{{Name: "id", Type: "String"}, {Name: "token", Type: "CancelToken"}},
		},
		{"tail", []syntax.ParamType{
			{Name: "id", Type: "String"},
			{Name: "token", Type: "CancelToken?", Optional: true},
		}},
		{"named", []syntax.ParamType{
			{Name: "id", Type: "String"},
			{Name: "token", Type: "CancelToken?", Optional: true},
			{Name: "limit", Type: "int"},
		}},
		{"top", []syntax.ParamType{
			{Name: "token", Type: "CancelToken"}, {Name: "ids", Type: "List<int>"},
		}},
	}
	for _, testCase := range testCases {
		got := functionNamed(t, file, testCase.name).ParamTypes
		if !slices.Equal(got, testCase.want) {
			t.Errorf("%s ParamTypes = %v, want %v", testCase.name, got, testCase.want)
		}
	}
}
