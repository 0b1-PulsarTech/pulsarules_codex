package gosyntax

import "testing"

func TestSummarizeFileEntry(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		want    bool
	}{
		{name: "package main is an entry", content: "package main\n", want: true},
		{name: "library package is not", content: "package acme\n", want: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := summarizeSource(t, testCase.content, plainSource(), "")
			if file.Entry != testCase.want {
				t.Fatalf("Entry = %v, want %v", file.Entry, testCase.want)
			}
		})
	}
}
