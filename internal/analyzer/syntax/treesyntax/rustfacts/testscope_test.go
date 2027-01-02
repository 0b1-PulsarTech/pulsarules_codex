package rustfacts

import (
	"slices"
	"testing"
)

func TestCollect_TestScope(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []string
	}{
		{
			name:  "a test function",
			lines: []string{"#[test]", "fn a() {}", "fn b() {}"},
			want:  []string{"b"},
		},
		{
			name:  "a runtime test attribute",
			lines: []string{"#[tokio::test]", "async fn a() {}"},
		},
		{
			name: "attributes and comments stay attached",
			lines: []string{
				"#[test]", "// why", "#[should_panic]", "fn a() {}", "fn b() {}",
			},
			want: []string{"b"},
		},
		{
			name:  "a test module",
			lines: []string{"#[cfg(test)]", "mod tests {", "    fn a() {}", "}", "fn b() {}"},
			want:  []string{"b"},
		},
		{
			name:  "test combined with another predicate",
			lines: []string{"#[cfg(all(unix, test))]", "fn a() {}"},
		},
		{name: "a file that is all test", lines: []string{"#![cfg(test)]", "fn a() {}"}},
		{
			name:  "not test is production",
			lines: []string{"#[cfg(not(test))]", "fn a() {}"},
			want:  []string{"a"},
		},
		{
			name:  "any may be production",
			lines: []string{`#[cfg(any(test, feature = "x"))]`, "fn a() {}"},
			want:  []string{"a"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := names(collect(t, testCase.lines...)); !slices.Equal(got, testCase.want) {
				t.Fatalf("functions %v, want %v", got, testCase.want)
			}
		})
	}
}
