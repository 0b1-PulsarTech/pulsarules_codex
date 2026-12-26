package dartsyntax

import "testing"

func TestSummarizeReturns(t *testing.T) {
	t.Parallel()
	const text = `class Box {
  Future<Map<String, dynamic>> load(String id) async => {};
  untyped() => 1;
}
Map<String, Object?> top() => {};
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": text})["lib/a.dart"]
	if file == nil || file.ParseError != "" {
		t.Fatalf("file = %+v", file)
	}
	testCases := []struct {
		name string
		want string
	}{
		{"load", "Future<Map<String, dynamic>>"},
		{"untyped", ""},
		{"top", "Map<String, Object?>"},
	}
	for _, testCase := range testCases {
		if got := functionNamed(t, file, testCase.name).Returns; got != testCase.want {
			t.Errorf("%s Returns = %q, want %q", testCase.name, got, testCase.want)
		}
	}
}
