package dartlayout

import "testing"

func TestTestFileOf(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		want string
		ok   bool
	}{
		{"workspace package", "packages/p/lib/src/a/b.dart", "packages/p/test/a/b_test.dart", true},
		{"single package", "lib/src/b.dart", "test/b_test.dart", true},
		{"first lib/src wins", "p/lib/src/x/lib/src/y.dart", "p/test/x/lib/src/y_test.dart", true},
		{"public barrel is not under src", "packages/p/lib/p.dart", "", false},
		{"generated file", "packages/p/lib/src/b.g.dart", "", false},
		{"not dart", "packages/p/lib/src/b.ts", "", false},
		{"lib/src as a name suffix only", "packages/p/mylib/src/b.dart", "", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, ok := TestFileOf(testCase.path)
			if got != testCase.want || ok != testCase.ok {
				t.Fatalf("TestFileOf(%q) = %q, %v, want %q, %v",
					testCase.path, got, ok, testCase.want, testCase.ok)
			}
		})
	}
}

func TestSourceOfTestDir(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		dir  string
		want string
		ok   bool
	}{
		{
			"workspace package",
			"packages/p/test/shell/load_alerts",
			"packages/p/lib/src/shell/load_alerts.dart",
			true,
		},
		{"single package", "test/load_alerts", "lib/src/load_alerts.dart", true},
		{"outside a test tree", "packages/p/lib/src/shell", "", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, ok := SourceOfTestDir(testCase.dir)
			if got != testCase.want || ok != testCase.ok {
				t.Fatalf("SourceOfTestDir(%q) = %q, %v, want %q, %v",
					testCase.dir, got, ok, testCase.want, testCase.ok)
			}
		})
	}
}

func TestTestFileNames(t *testing.T) {
	t.Parallel()

	if !IsTestFile("a/b_test.dart") || IsTestFile("a/b.dart") {
		t.Fatal("IsTestFile misjudged a name")
	}
	if got := WithoutTestSuffix("a/b_test.dart"); got != "a/b" {
		t.Fatalf("WithoutTestSuffix = %q, want a/b", got)
	}
}
