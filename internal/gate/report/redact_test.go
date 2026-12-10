package report

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRedact(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want string
	}{
		{"token pair", "ACME_TOKEN=abc123 next", "ACME_TOKEN=[redacted] next"},
		{"flag pair", "--api-key=abc123", "--api-key=[redacted]"},
		{"password lower", "db_password=hunter2", "db_password=[redacted]"},
		{"auth and credential", "AUTH=x CREDENTIAL=y", "AUTH=[redacted] CREDENTIAL=[redacted]"},
		{"plain pair stays", "GOFLAGS=-race", "GOFLAGS=-race"},
		{"no pair stays", "exit status 1", "exit status 1"},
		{"keeps newlines", "a\nACME_KEY=z\nb", "a\nACME_KEY=[redacted]\nb"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := redact(testCase.text); got != testCase.want {
				t.Errorf("redact(%q) = %q, want %q", testCase.text, got, testCase.want)
			}
		})
	}
}

func leakyReport() Report {
	return Report{Steps: []Step{{
		ID: "go-test", Status: Fail, Exit: 1,
		Summary: "ACME_TOKEN=abc123", Tail: "boom\nACME_TOKEN=abc123",
	}}}
}

func TestReport_TextRedactsSecrets(t *testing.T) {
	t.Parallel()

	if got := leakyReport().Text(); strings.Contains(got, "abc123") {
		t.Errorf("Text() = %q, want the secret value redacted", got)
	}
}

func TestReport_JSONDropsTailAndRedactsSummary(t *testing.T) {
	t.Parallel()

	raw, err := leakyReport().JSON()
	if err != nil {
		t.Fatalf("JSON() error = %v", err)
	}
	var decoded struct {
		Steps []map[string]any `json:"steps"`
	}
	if decodeErr := json.Unmarshal(raw, &decoded); decodeErr != nil {
		t.Fatalf("decode: %v", decodeErr)
	}
	if _, has := decoded.Steps[0]["tail"]; has || strings.Contains(string(raw), "abc123") {
		t.Errorf("JSON() = %s, want no tail and no secret value", raw)
	}
}
