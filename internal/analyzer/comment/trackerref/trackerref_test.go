package trackerref

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestAnalyze_Languages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		path    string
		content string
		want    []string
	}{
		{
			"go",
			"a.go",
			"package a\n\n// Retries twice, see ACME-42.\nvar x = 1\n",
			[]string{"a.go:3"},
		},
		{"go block", "a.go", "package a\n\n/* why\n   ACME-42 */\nvar x = 1\n", []string{"a.go:4"}},
		{"go trailing", "a.go", "package a\n\nvar x = 1 // PR 45\n", []string{"a.go:3"}},
		{"go test", "a_test.go", "package a\n\n// ACME-42\nvar x = 1\n", []string{"a_test.go:3"}},
		{"python", "a.py", "x = 1  # fixes #123\n", []string{"a.py:1"}},
		{"typescript", "a.ts", "// TODO(ACME-42): drop it\nconst x = 1;\n", []string{"a.ts:1"}},
		{"svelte", "a.svelte", "<!-- ACME-42 -->\n<p>a</p>\n", []string{"a.svelte:1"}},
		{"dart", "a.dart", "var x = 1; // ACME-42\n", []string{"a.dart:1"}},
		{"sql", "a.sql", "-- ACME-42\nselect 1;\n", []string{"a.sql:1"}},
		{"shell", "a.sh", "#!/bin/sh\n# ACME-42\nls\n", []string{"a.sh:2"}},
		{
			"workaround with a reason", "a.go",
			"package a\n\n// workaround because the client drops the header, ACME-42\nvar x = 1\n",
			[]string{"a.go:3"},
		},
		{
			"directive that carries an id", "a.go",
			"package a\n\nvar x = 1 //nolint:gosec // see ACME-42\n",
			[]string{"a.go:3"},
		},
		{
			"numbers that are no citation", "a.py",
			"# retry the request 30 seconds later\n# request 10 times\n# PKCS #11 token\n" +
				"# CRC-32 and AVX-512\n# WINDOWS-1252, GMT-3, TOP-10, RS-232, BASE-64\n",
			nil,
		},
		{
			"pull and merge requests", "a.py", "# see pull request 45\n# Merge request 46\n",
			[]string{"a.py:1", "a.py:2"},
		},
		{"string literal", "a.go", "package a\n\nvar x = \"ACME-42\"\n", nil},
		{"plain comment", "a.go", "package a\n\n// The client retries twice.\nvar x = 1\n", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{testCase.path: testCase.content})
			got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_SkipsGenerated(t *testing.T) {
	t.Parallel()

	ctx := langfixture.Context(t, map[string]string{"a.go": "package a\n\n// ACME-42\nvar x = 1\n"})
	ctx.ChangedFiles[0].Generated = true
	if got := NewAnalyzer().Analyze(ctx); len(got) != 0 {
		t.Fatalf("Analyze() = %+v, want none", got)
	}
}

func TestAnalyze_ConfiguredStandard(t *testing.T) {
	t.Parallel()

	ctx := langfixture.Context(t, map[string]string{
		"a.go": "package a\n\n// Encoded per ACME-42.\nvar x = 1\n",
	})
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: map[string]any{"standards": []string{"ACME"}}},
	}}
	if got := NewAnalyzer().Analyze(ctx); len(got) != 0 {
		t.Fatalf("Analyze() = %+v, want none", got)
	}
}
