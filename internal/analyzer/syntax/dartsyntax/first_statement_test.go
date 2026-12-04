package dartsyntax

import "testing"

func TestSummarizeFirstStatement(t *testing.T) {
	t.Parallel()
	const source = `void block() {
  // note
  final a = 1;
}
void empty() {}
int arrow() => 1;
void host() {
  final f = () {
    // inside
    return 1;
  };
}
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	testCases := []struct {
		name string
		want int
	}{
		{"block", 3}, {"empty", 0}, {"arrow", 6}, {"host", 8}, {"f", 10},
	}
	for _, testCase := range testCases {
		got := functionNamed(t, file, testCase.name).FirstStatement
		if got != testCase.want {
			t.Errorf("%s FirstStatement = %d, want %d", testCase.name, got, testCase.want)
		}
	}
}
