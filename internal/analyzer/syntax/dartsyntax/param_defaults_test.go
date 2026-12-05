package dartsyntax

import (
	"slices"
	"testing"
)

func TestSummarizeParamDefaults(t *testing.T) {
	t.Parallel()
	const text = `class Box {
  int size([int count = _limit]) => count;
  int named({int a = _first, int b = _second + _third}) => a;
  int plain(int _limit) => 1;
  int text({String a = 'limit (x)'}) => 1;
}
int top([int count = _limit]) => count;
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": text})["lib/a.dart"]
	if file == nil || file.ParseError != "" {
		t.Fatalf("file = %+v", file)
	}
	testCases := []struct {
		name string
		want []string
	}{
		{"size", []string{"_limit"}},
		{"named", []string{"_first", "_second", "_third"}},
		{"plain", nil},
		{"text", nil},
		{"top", []string{"_limit"}},
	}
	for _, testCase := range testCases {
		got := functionNamed(t, file, testCase.name).ParamDefaults
		if !slices.Equal(got, testCase.want) {
			t.Errorf("%s ParamDefaults = %v, want %v", testCase.name, got, testCase.want)
		}
	}
}
