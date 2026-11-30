package projectfile

import (
	"strings"
	"testing"
)

func TestValidatePolicy(t *testing.T) {
	t.Parallel()

	runValidateCases(t, []validateCase{
		{
			"every key valid",
			"version: 1\npolicy: {commit_gate: final-tree, generated_code: ci, tag_move: unconsumed}\n",
			"",
		},
		{
			"defaults spelled out",
			"version: 1\npolicy: {commit_gate: every-commit, generated_code: own-commit, tag_move: never}\n",
			"",
		},
		{"unset", "version: 1\n", ""},
		{
			"tag move always",
			"version: 1\npolicy: {tag_move: always}\n",
			`policy.tag_move: unknown tag_move "always" (want never|unconsumed)`,
		},
		{
			"commit gate",
			"version: 1\npolicy: {commit_gate: never}\n",
			`policy.commit_gate: unknown commit_gate "never" (want every-commit|final-tree)`,
		},
		{
			"generated code",
			"version: 1\npolicy: {generated_code: both}\n",
			`policy.generated_code: unknown generated_code "both" (want own-commit|ci)`,
		},
	})
}

func TestParsePolicyRejectsUnknownKey(t *testing.T) {
	t.Parallel()

	_, err := Parse(Name, []byte("version: 1\npolicy: {tag_moves: never}\n"), testRules())
	if err == nil || !strings.Contains(err.Error(), "tag_moves") {
		t.Fatalf("Parse() error = %v, want the unknown key named", err)
	}
}

func TestParseRejectsUnknownLayoutAndPolicy(t *testing.T) {
	t.Parallel()

	_, err := Parse(
		Name,
		[]byte("version: 1\nlayout: foo\npolicy: {tag_move: always}\n"),
		testRules(),
	)
	if err == nil {
		t.Fatalf("Parse() error = nil, want both problems")
	}
	for _, want := range []string{`unknown layout "foo"`, `unknown tag_move "always"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Parse() error = %v, want containing %q", err, want)
		}
	}
}

func TestValidateLayout(t *testing.T) {
	t.Parallel()

	runValidateCases(t, []validateCase{
		{"go-base", "version: 1\nlayout: go-base\n", ""},
		{"go-service", "version: 1\nlayout: go-service\n", ""},
		{"unset", "version: 1\n", ""},
		{
			"unknown layout",
			"version: 1\nlayout: foo\n",
			`layout: unknown layout "foo" (want go-base|go-service)`,
		},
		{
			"case differs",
			"version: 1\nlayout: Go-Base\n",
			`layout: unknown layout "Go-Base" (want go-base|go-service)`,
		},
	})
}
