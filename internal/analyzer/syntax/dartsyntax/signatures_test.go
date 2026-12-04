package dartsyntax

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarizeRecordResults(t *testing.T) {
	t.Parallel()
	const recordSource = `(int, String, bool, double) four() => throw 1;
Future<(int, int, int, int)> asyncFour() async => throw 1;
({int a, int b, int c, int d}) named() => throw 1;
(int, int) two() => (1, 2);
(int x, int y, int z) labeled() => throw 1;
abstract class Box {
  (A, B, C, D) pair();
  (A, B, C)? maybe(int value) => null;
}
typedef Maker = (int, int, int, int) Function();
int plain() => 1;
`
	file := summarizeInline(t, map[string]string{"lib/records.dart": recordSource})["lib/records.dart"]
	if file == nil || file.ParseError != "" {
		t.Fatalf("file = %+v", file)
	}
	got := map[string]int{}
	for _, signature := range file.Signatures {
		got[signature.Name] = len(signature.Results)
	}
	want := map[string]int{
		"four": 4, "asyncFour": 4, "two": 2, "labeled": 3, "pair": 4, "maybe": 3, "Maker": 4,
	}
	if len(got) != len(want) {
		t.Fatalf("signatures = %v, want %v", got, want)
	}
	for name, count := range want {
		if got[name] != count {
			t.Errorf("%s results = %d, want %d", name, got[name], count)
		}
	}
	for _, signature := range file.Signatures {
		if signature.Name == "labeled" &&
			signature.Results[1] != (syntax.Result{Name: "y", Type: "int"}) {
			t.Errorf("labeled second result = %+v", signature.Results[1])
		}
	}
}

func TestSummarizeTestFunctions(t *testing.T) {
	t.Parallel()
	text := `void main() {
  group('outer', () {
    test('inner', () {
      expect(1, 1);
    });
  });
  final helper = () => 1;
}
void other() {}
`
	files := summarizeInline(t, map[string]string{"test/a_test.dart": text, "lib/a.dart": text})
	testCases := []struct {
		name string
		path string
		want []bool
	}{
		{"test file", "test/a_test.dart", []bool{false, true, true, false, false}},
		{"library file", "lib/a.dart", []bool{false, false, false, false, false}},
	}
	for _, testCase := range testCases {
		var got []bool
		for _, fn := range files[testCase.path].Functions {
			got = append(got, fn.Test)
		}
		if len(got) != len(testCase.want) {
			t.Fatalf("%s flags = %v, want %v", testCase.name, got, testCase.want)
		}
		for idx := range got {
			if got[idx] != testCase.want[idx] {
				t.Errorf("%s flags = %v, want %v", testCase.name, got, testCase.want)
				break
			}
		}
	}
}
