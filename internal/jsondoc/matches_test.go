package jsondoc

import "testing"

func TestDocument_Matches(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		other   string
		want    bool
	}{
		{
			name: "same content, other spacing", content: `{"a":{"b":1}}`,
			other: "{\n \"a\": {\"b\": 1}\n}", want: true,
		},
		{name: "different value", content: `{"a":1}`, other: `{"a":2}`},
		{name: "extra key", content: `{"a":1}`, other: `{"a":1,"b":2}`},
		{name: "not an object", content: `{"a":1}`, other: `[1]`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			doc, err := Load(seed(t, testCase.content))
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if got := doc.Matches([]byte(testCase.other)); got != testCase.want {
				t.Errorf("Matches(%q) = %v, want %v", testCase.other, got, testCase.want)
			}
		})
	}
}
