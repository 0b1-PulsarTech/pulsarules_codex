package tlsverify

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyze_WaivedGo(t *testing.T) {
	t.Parallel()

	const (
		head   = "package a\n\nimport \"crypto/tls\"\n\nfunc open() *tls.Config {\n\t"
		unsafe = "\n\treturn &tls.Config{InsecureSkipVerify: true}\n}\n"
		split  = "\n\treturn &tls.Config{\n\t\tMinVersion: 1,\n\t\tInsecureSkipVerify: true,\n\t}\n}\n"
	)
	flagged := []string{"a.go:7"}
	testCases := []struct {
		name      string
		directive string
		body      string
		want      []string
	}{
		{"plain comment", "// sslmode only encrypts", unsafe, flagged},
		{"reason above", "//nolint:gosec // sslmode only encrypts", unsafe, nil},
		{"reason above a split literal", "//nolint:gosec // sslmode only encrypts", split, nil},
		{"twin in a list", "//nolint:gosec,errcheck // sslmode only encrypts", unsafe, nil},
		{"list with no reason", "//nolint:gosec,errcheck", unsafe, flagged},
		{"no reason", "//nolint:gosec", unsafe, flagged},
		{"blank reason", "//nolint:gosec //", unsafe, flagged},
		{"no linter named", "//nolint // sslmode only encrypts", unsafe, flagged},
		{"every linter", "//nolint:all // sslmode only encrypts", unsafe, flagged},
		{"another linter", "//nolint:errcheck // sslmode only encrypts", unsafe, flagged},
		{"nosec reason", "// #nosec G402 -- sslmode only encrypts", unsafe, nil},
		{"nosec colon reason", "// #nosec G402: sslmode only encrypts", unsafe, nil},
		{"nosec no reason", "// #nosec G402", unsafe, flagged},
		{"nosec another rule", "// #nosec G101 -- sslmode only encrypts", unsafe, flagged},
		{"marker", "// pulsarules:unverified-tls sslmode only encrypts", unsafe, nil},
		{"marker no reason", "// pulsarules:unverified-tls", unsafe, []string{"a.go:6"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := head + testCase.directive + testCase.body
			assertSpots(t, "a.go", source, testCase.want)
		})
	}
}

func TestAnalyze_WaivedOtherLanguages(t *testing.T) {
	t.Parallel()

	const (
		python = "import requests\nrequests.get(url, verify=False)"
		script = "new Agent({ rejectUnauthorized: false });"
		marker = "// pulsarules:unverified-tls lab host\n"
	)
	testCases := []struct {
		name    string
		path    string
		content string
		want    []string
	}{
		{"python reason", "a.py", python + "  # noqa: S501  # lab host\n", nil},
		{"python no reason", "a.py", python + "  # noqa: S501\n", []string{"a.py:2"}},
		{
			"python reason after a dash",
			"a.py",
			python + "  # noqa: S501 - lab host\n",
			[]string{"a.py:2"},
		},
		{"python no code", "a.py", python + "  # noqa  # lab host\n", []string{"a.py:2"}},
		{
			"python unverified context", "a.py",
			"import ssl\nssl._create_unverified_context()  # noqa: S323  # lab host\n", nil,
		},
		{"python marker", "a.py", python + "  # pulsarules:unverified-tls lab host\n", nil},
		{
			"python marker no reason",
			"a.py",
			python + "  # pulsarules:unverified-tls\n",
			[]string{"a.py:2"},
		},
		{"typescript marker", "a.ts", marker + script + "\n", nil},
		{
			"typescript marker two lines above",
			"a.ts",
			marker + "\n" + script + "\n",
			[]string{"a.ts:3"},
		},
		{"javascript trailing marker", "a.js", script + " " + marker, nil},
		{"svelte marker", "a.svelte", "<script>\n" + marker + script + "\n</script>\n", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertSpots(t, testCase.path, testCase.content, testCase.want)
		})
	}
}

func assertSpots(t *testing.T, path, content string, want []string) {
	t.Helper()

	ctx := langfixture.Context(t, map[string]string{path: content})
	if got := langfixture.Spots(NewAnalyzer().Analyze(ctx)); !slices.Equal(got, want) {
		t.Fatalf("Analyze() = %v, want %v", got, want)
	}
}

func TestAnalyze_WaivedDart(t *testing.T) {
	t.Parallel()

	const source = `void run(HttpClient client) {
  // pulsarules:unverified-tls lab host
  client.badCertificateCallback = (cert, host, port) => true;
  // pulsarules:unverified-tls
  client.badCertificateCallback = (cert, host, port) => true;
}
`
	ctx := dartfixture.Context(t, map[string]string{"lib/a.dart": source})
	want := []string{"lib/a.dart:4"}
	if got := langfixture.Spots(NewAnalyzer().Analyze(ctx)); !slices.Equal(got, want) {
		t.Fatalf("Analyze() = %v, want %v", got, want)
	}
}
