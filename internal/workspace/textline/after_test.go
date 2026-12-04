package textline

import "testing"

func TestAfter(t *testing.T) {
	t.Parallel()

	const src = "{\n  \"engines\": {\n    \"node\": \"20\"\n  },\n  \"node\": 1\n}\n"
	testCases := []struct {
		name    string
		anchors []string
		want    int
	}{
		{"no anchor starts at one", nil, 1},
		{"first anchor", []string{`"engines"`}, 2},
		{"anchors narrow in order", []string{`"engines"`, `"node"`}, 3},
		{"missing anchor keeps the last line found", []string{`"engines"`, `"absent"`}, 2},
		{"order matters", []string{`"node": 1`, `"engines"`}, 5},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := After([]byte(src), testCase.anchors...); got != testCase.want {
				t.Fatalf("After(%q) = %d, want %d", testCase.anchors, got, testCase.want)
			}
		})
	}
}
