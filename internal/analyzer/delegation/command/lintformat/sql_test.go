package lintformat

import (
	"os"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func TestDecodeSquawk(t *testing.T) {
	t.Parallel()

	runDecodeCases(t, []moreDecodeCase{
		{
			"squawk-json",
			"squawk.json",
			[]Diagnostic{
				{
					Code: "require_lock_timeout", Severity: finding.SeverityWarning,
					File: "migrations/001_users.sql", Line: 2,
					Message: "missing `set lock_timeout` before potentially slow " +
						"`access exclusive` lock operations",
					Suggestion: "configure a `lock_timeout` before this statement",
				},
				{
					Code:       "require_statement_timeout",
					Severity:   finding.SeverityWarning,
					File:       "migrations/001_users.sql",
					Line:       2,
					Message:    "missing `set statement_timeout` before potentially slow operations",
					Suggestion: "configure a `statement_timeout` before this statement",
				},
				{
					Code: "adding_required_field", Severity: finding.SeverityWarning,
					File: "migrations/001_users.sql", Line: 2,
					Message: "adding a new column that is `not null` and has no default value " +
						"to an existing table effectively makes it required",
					Suggestion: "make the field nullable or add a non-volatile default",
				},
				{
					Code:       "require_concurrent_index_creation",
					Severity:   finding.SeverityWarning,
					File:       "migrations/001_users.sql",
					Line:       3,
					Message:    "during normal index creation, table updates are blocked, but reads are still allowed",
					Suggestion: "use `concurrently` to avoid blocking writes",
				},
			},
		},
	})
}

func TestSquawkSeverity(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		item squawkViolation
		want finding.Severity
	}{
		{
			"error level",
			squawkViolation{Level: "Error", RuleName: "ban-drop-column"},
			finding.SeverityError,
		},
		{"warning level", squawkViolation{Level: "Warning"}, finding.SeverityWarning},
		{"unknown level", squawkViolation{}, finding.SeverityInfo},
		{
			"parse error is a warning",
			squawkViolation{Level: "Error", RuleName: "syntax-error"},
			finding.SeverityWarning,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := squawkSeverity(testCase.item); got != testCase.want {
				t.Fatalf("got %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestDecodeSquawk_OtherDialect(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("../testdata/squawk_mysql.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	got, err := DecodeSquawk(raw)
	if err != nil || len(got) != 14 {
		t.Fatalf("got %d diagnostics, %v, want 14", len(got), err)
	}
	for _, hit := range got {
		want := Diagnostic{
			Code: "syntax_error", Severity: finding.SeverityWarning,
			File: "migrations/002_mysql.sql", Line: hit.Line, Message: hit.Message,
		}
		if hit != want {
			t.Fatalf("got %+v, want %+v", hit, want)
		}
	}
}
