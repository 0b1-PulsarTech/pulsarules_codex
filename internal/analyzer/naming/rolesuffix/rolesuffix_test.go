package rolesuffix

import (
	"slices"
	"testing"
)

func TestDefault(t *testing.T) {
	t.Parallel()

	want := []string{"Request", "Response", "Query", "Result", "Row", "Item", "Entry"}
	if got := Default(); !slices.Equal(got, want) {
		t.Fatalf("Default() = %q, want %q", got, want)
	}
}

func TestQualifies(t *testing.T) {
	t.Parallel()

	roles := Default()
	testCases := []struct {
		name     string
		value    string
		suffixes []string
		want     bool
	}{
		{"qualified response", "InvoiceResponse", roles, true},
		{"qualified entry", "InvoiceEntry", roles, true},
		{"bare role", "Response", roles, false},
		{"unsuffixed", "Invoice", roles, false},
		{"custom suffix", "InvoicePayload", []string{"Payload"}, true},
		{"custom suffix absent", "InvoiceResponse", []string{"Payload"}, false},
		{"empty suffixes", "InvoiceResponse", nil, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Qualifies(testCase.value, testCase.suffixes)
			if got != testCase.want {
				t.Fatalf("Qualifies(%q) = %v, want %v", testCase.value, got, testCase.want)
			}
		})
	}
}
