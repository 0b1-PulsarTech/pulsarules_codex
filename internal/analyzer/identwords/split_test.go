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
		{"combining mark stays whole", "café", []string{"café"}},
		{"combining mark then camel", "caféDraft", []string{"café", "Draft"}},
		{"combining mark before upper", "CaféDraft", []string{"Café", "Draft"}},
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

func TestSplitLiteralLower(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		in   string
		want []string
	}{
		{"acronym end", "HTTPServerError", []string{"http", "server", "error"}},
		{"snake case", "load_alerts", []string{"load", "alerts"}},
		{"dots and dashes", "my-dir.v2", []string{"my", "dir", "v2"}},
		{"digit then upper", "abc2Def", []string{"abc2", "def"}},
		{"sigil file name", "+page.server.dart", []string{"page", "server", "dart"}},
		{"lower then acronym", "userID", []string{"user", "id"}},
		{"screaming snake", "MAX_DRAFT_COUNT", []string{"max", "draft", "count"}},
		{"lower prefix then upper", "iOS", []string{"i", "os"}},
		{"leading dollar", "$draft", []string{"draft"}},
		{"plural acronym splits the s", "URLs", []string{"ur", "ls"}},
		{"decomposed accent then camel", "caféDraft", []string{"café", "draft"}},
		{"only separators", "__--", nil},
		{"empty", "", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := SplitLiteralLower(testCase.in); !slices.Equal(got, testCase.want) {
				t.Fatalf("SplitLiteralLower(%q) = %q, want %q", testCase.in, got, testCase.want)
			}
		})
	}
}
