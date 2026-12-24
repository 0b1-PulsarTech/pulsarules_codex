package report

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRedactEnv(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		pair string
		want string
	}{
		{"a spaced secret goes whole", "API_TOKEN=first second", "API_TOKEN=[redacted]"},
		{
			"words of a plain value are judged one by one",
			"GOFLAGS=-trimpath --token=abc",
			"GOFLAGS=-trimpath --token=[redacted]",
		},
		{"a url password", "PROXY=http://u:pw@h", "PROXY=http://u:[redacted]@h"},
		{"not a pair", "exit", "exit"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := RedactEnv(testCase.pair); got != testCase.want {
				t.Errorf("RedactEnv(%q) = %q, want %q", testCase.pair, got, testCase.want)
			}
		})
	}
}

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
		{
			"url password under a plain name",
			"DATABASE_URL=postgres://u:pw@h/db",
			"DATABASE_URL=postgres://u:[redacted]@h/db",
		},
		{
			"url password without a user",
			"dial redis://:pw@h:6379 failed",
			"dial redis://:[redacted]@h:6379 failed",
		},
		{"at sign inside a url password", "https://u:p@ss@h/x", "https://u:[redacted]@h/x"},
		{"url without a password stays", "ssh://git@h/r", "ssh://git@h/r"},
		{"port and query stay", "http://h:80/a?to=x@y", "http://h:80/a?to=x@y"},
		{
			"pass names",
			"PGPASS=a SMTP_PASS=b SENHA=c",
			"PGPASS=[redacted] SMTP_PASS=[redacted] SENHA=[redacted]",
		},
		{
			"aws names",
			"AWS_SESSION=a AWS_PROFILE=b",
			"AWS_SESSION=[redacted] AWS_PROFILE=[redacted]",
		},
		{"pat as a whole segment", "GH_PAT=a PAT=b", "GH_PAT=[redacted] PAT=[redacted]"},
		{"pat inside a word stays", "PATH=/bin GOPATH=/go", "PATH=/bin GOPATH=/go"},
		{"dsn name", "SERVICE_DSN=x", "SERVICE_DSN=[redacted]"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Redact(testCase.text); got != testCase.want {
				t.Errorf("Redact(%q) = %q, want %q", testCase.text, got, testCase.want)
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
