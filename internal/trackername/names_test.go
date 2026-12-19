package trackername

import (
	"strings"
	"testing"
)

func TestNames_Resolved(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		in   Names
		want Names
	}{
		{"all empty", Names{}, Names{"tracker", "TRACKER_URL", "TRACKER_TOKEN"}},
		{
			"all set",
			Names{"acme-tracker", "ACME_TRACKER_URL", "ACME_TRACKER_TOKEN"},
			Names{"acme-tracker", "ACME_TRACKER_URL", "ACME_TRACKER_TOKEN"},
		},
		{
			"only the server",
			Names{Server: "acme-tracker"},
			Names{"acme-tracker", "TRACKER_URL", "TRACKER_TOKEN"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.in.Resolved(); got != testCase.want {
				t.Errorf("Resolved() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestValidServer(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		value string
		want  bool
	}{
		{"plain", "tracker", true},
		{"hyphen and digits", "acme-tracker2", true},
		{"single underscore", "acme_tracker", true},
		{"empty", "", false},
		{"leading hyphen", "-acme", false},
		{"leading underscore", "_acme", false},
		{"only hyphens", "---", false},
		{"only underscore", "_", false},
		{"space", "acme tracker", false},
		{"slash", "acme/tracker", false},
		{"dollar", "$acme", false},
		{"double underscore splits the tool name", "acme__tracker", false},
		{"non ascii", "trackér", false},
		{"too long", strings.Repeat("a", 65), false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := ValidServer(testCase.value); got != testCase.want {
				t.Errorf("ValidServer(%q) = %v, want %v", testCase.value, got, testCase.want)
			}
		})
	}
}

func TestValidEnv(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		value string
		want  bool
	}{
		{"upper", "ACME_TRACKER_URL", true},
		{"leading underscore", "_X1", true},
		{"empty", "", false},
		{"leading digit", "1X", false},
		{"hyphen", "ACME-URL", false},
		{"brace", "A}B", false},
		{"space", "A B", false},
		{"too long", strings.Repeat("A", 65), false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := ValidEnv(testCase.value); got != testCase.want {
				t.Errorf("ValidEnv(%q) = %v, want %v", testCase.value, got, testCase.want)
			}
		})
	}
}

func TestMatcher(t *testing.T) {
	t.Parallel()

	if got := Matcher("acme-tracker"); got != "mcp__acme-tracker__.*" {
		t.Errorf("Matcher() = %q", got)
	}
	if got := Matcher(DefaultServer); got != "mcp__tracker__.*" {
		t.Errorf("Matcher(default) = %q", got)
	}
}

func TestFamilyMatcher(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		server string
		base   string
		want   string
	}{
		{
			"default server and a family",
			"tracker",
			"acme",
			"mcp__(tracker|acme|acme-[A-Za-z0-9_-]+)__.*",
		},
		{"the base is the server", "acme", "acme", "mcp__(acme|acme-[A-Za-z0-9_-]+)__.*"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := FamilyMatcher(testCase.server, testCase.base); got != testCase.want {
				t.Fatalf("FamilyMatcher = %q, want %q", got, testCase.want)
			}
		})
	}
}
