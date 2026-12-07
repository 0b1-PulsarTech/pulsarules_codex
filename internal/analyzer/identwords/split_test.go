package identwords

import (
	"slices"
	"testing"
)

func TestSplit(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		in   string
		want []string
	}{
		{"camel", "lastMessageAt", []string{"last", "Message", "At"}},
		{"pascal", "ClosedAt", []string{"Closed", "At"}},
		{"snake", "closed_at", []string{"closed", "at"}},
		{"acronym end", "HTTPServer", []string{"HTTP", "Server"}},
		{"plural acronym", "UserIDs", []string{"User", "IDs"}},
		{"plural acronym then word", "IDsList", []string{"IDs", "List"}},
		{"trailing acronym", "DispositionCodeID", []string{"Disposition", "Code", "ID"}},
		{"digit then upper", "Oauth2Token", []string{"Oauth2", "Token"}},
		{"letters then digits", "base64", []string{"base64"}},
		{"leading underscore", "_privateName", []string{"private", "Name"}},
		{"leading hash", "#secret", []string{"secret"}},
		{"single word", "Name", []string{"Name"}},
		{"empty", "", nil},
		{"only separators", "__", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Split(testCase.in); !slices.Equal(got, testCase.want) {
				t.Fatalf("Split(%q) = %q, want %q", testCase.in, got, testCase.want)
			}
		})
	}
}
