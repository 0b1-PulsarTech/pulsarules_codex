package nolint

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestCanonicalLinter(t *testing.T) {
	t.Parallel()

	testCases := []struct{ name, input, want string }{
		{"current name", "gosec", "gosec"},
		{"gas", "gas", "gosec"},
		{"vet", "vet", "govet"},
		{"vetshadow", "vetshadow", "govet"},
		{"gosimple", "gosimple", "staticcheck"},
		{"stylecheck", "stylecheck", "staticcheck"},
		{"goerr113", "goerr113", "err113"},
		{"gomnd", "gomnd", "mnd"},
		{"logrlint", "logrlint", "loggercheck"},
		{"unknown name", "gosek", "gosek"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := canonicalLinter(testCase.input); got != testCase.want {
				t.Errorf("canonicalLinter(%q) = %q, want %q", testCase.input, got, testCase.want)
			}
		})
	}
}

func TestAllLinters(t *testing.T) {
	t.Parallel()

	listing, err := os.ReadFile("testdata/linters-2.16.txt")
	if err != nil {
		t.Fatal(err)
	}
	var linters, fast, formats []string
	for line := range strings.Lines(string(listing)) {
		fields := strings.Fields(line)
		if fields[0] == "formatter" {
			formats = append(formats, fields[1])
			continue
		}
		linters = append(linters, fields[1])
		if len(fields) == 3 {
			fast = append(fast, fields[1])
		}
	}
	testCases := []struct {
		name      string
		got, want []string
	}{
		{"every linter", allLinters(), linters},
		{"the fast ones", fastLinters(), fast},
		{"the formatters", formatters(), formats},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := slices.Compact(slices.Sorted(slices.Values(testCase.got)))
			want := slices.Compact(slices.Sorted(slices.Values(testCase.want)))
			if !slices.Equal(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}
