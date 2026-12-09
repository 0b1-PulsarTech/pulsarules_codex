package digest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func fixtureIndex(tb testing.TB, skillsYAML string) *knowledge.Index {
	tb.Helper()
	const fixtureRule = `---
id: fixture-style
name: Fixture style
description: fixture rule
tags: [go]
---

# Fixture style

> Fixture summary.

{{define "must"}}
1. Name things well. More words here.
2. Keep files short.
{{end}}
`

	root := tb.TempDir()
	standards := filepath.Join(root, "knowledge", "standards")
	for _, dir := range []string{"rules/style", "patterns", "workflows"} {
		if err := os.MkdirAll(filepath.Join(standards, dir), 0o755); err != nil {
			tb.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	files := map[string]string{
		"skills.yaml":                  skillsYAML,
		"rules/style/fixture-style.md": fixtureRule,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(standards, name), []byte(body), 0o644); err != nil {
			tb.Fatalf("write %s: %v", name, err)
		}
	}
	idx, _, err := knowledge.Load(root)
	if err != nil {
		tb.Fatalf("load fixture: %v", err)
	}
	return idx
}

const fixtureSkills = `skills:
  - id: fix-style
    name: Fix style
    description: fixture
    languages: [go]
    compose_rules: [fixture-style]
    digest: [fixture-style#2, fixture-style#1]
  - id: other-style
    name: Other style
    description: fixture
    languages: [dart]
    compose_rules: [fixture-style]
    digest: [fixture-style#1]
`

func TestRender(t *testing.T) {
	t.Parallel()

	idx := fixtureIndex(t, fixtureSkills)
	testCases := []struct {
		name      string
		request   Request
		wantLangs []string
		wantText  string
	}{
		{
			name:      "one language",
			request:   Request{Languages: []string{"go"}},
			wantLangs: []string{"go"},
			wantText: "fix-style:\n- Keep files short. [fixture-style#2]\n" +
				"- Name things well. [fixture-style#1]\n",
		},
		{
			name:      "language with no digest skill",
			request:   Request{Languages: []string{"python"}},
			wantLangs: []string{},
		},
		{
			name:      "skill not installed",
			request:   Request{Languages: []string{"go", "dart"}, Installed: isID("other-style")},
			wantLangs: []string{"dart"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			sections, err := Render(idx, testCase.request)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			langs := []string{}
			for _, section := range sections {
				langs = append(langs, section.Language)
			}
			if !slices.Equal(langs, testCase.wantLangs) {
				t.Fatalf("languages = %q, want %q", langs, testCase.wantLangs)
			}
			if testCase.wantText != "" && !strings.HasSuffix(sections[0].Text, testCase.wantText) {
				t.Fatalf("text = %q, want suffix %q", sections[0].Text, testCase.wantText)
			}
		})
	}
}

func isID(want string) func(string) bool {
	return func(id string) bool { return id == want }
}

func TestRender_Errors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		digest  string
		wantErr error
	}{
		{"unknown anchor", "fixture-style#9", ErrUnknownClause},
		{"no anchor", "fixture-style", ErrUnknownClause},
		{"rule not composed", "ghost-rule#1", ErrNotComposed},
		{"sentence count not a number", `"fixture-style#1:x"`, ErrBadCount},
		{"sentence count zero", `"fixture-style#1:0"`, ErrBadCount},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			idx := fixtureIndex(t, "skills:\n  - id: fix-style\n    name: F\n    description: f\n"+
				"    languages: [go]\n    compose_rules: [fixture-style]\n    digest: ["+
				testCase.digest+"]\n")
			if _, err := Render(idx, Request{Languages: []string{"go"}}); !errors.Is(
				err, testCase.wantErr,
			) {
				t.Fatalf("Render() error = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestRender_SentenceCount(t *testing.T) {
	t.Parallel()

	idx := fixtureIndex(t, "skills:\n  - id: fix-style\n    name: F\n    description: f\n"+
		"    languages: [go]\n    compose_rules: [fixture-style]\n"+
		"    digest: [\"fixture-style#1:2\", \"fixture-style#2:5\"]\n")
	sections, err := Render(idx, Request{Languages: []string{"go"}})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	want := "fix-style:\n- Name things well. More words here. [fixture-style#1]\n" +
		"- Keep files short. [fixture-style#2]\n"
	if !strings.HasSuffix(sections[0].Text, want) {
		t.Fatalf("text = %q, want suffix %q", sections[0].Text, want)
	}
}

func TestLanguages(t *testing.T) {
	t.Parallel()

	got := Languages(fixtureIndex(t, fixtureSkills))
	if want := []string{"dart", "go"}; !slices.Equal(got, want) {
		t.Fatalf("Languages() = %q, want %q", got, want)
	}
}

func TestFit(t *testing.T) {
	t.Parallel()

	goText := "Rules digest for go code\ngo-style:\n- one\n"
	dartText := "Rules digest for dart code\ndart-style:\n"
	for number := range 5 {
		dartText += fmt.Sprintf("- clause number %d\n", number+1)
	}
	sections := []Section{
		{Language: "go", Skills: []string{"go-style"}, Text: goText},
		{Language: "dart", Skills: []string{"dart-style"}, Text: dartText},
	}
	testCases := []struct {
		name     string
		budget   int
		want     []string
		wantMiss []string
		wantRest []string
	}{
		{name: "both fit", budget: 200, want: []string{goText + "\n\n" + dartText}},
		{
			name: "the larger section is cut to its share", budget: 163,
			want:     []string{goText + "\n\n", "clause number 1", "(cut at the size limit"},
			wantMiss: []string{"clause number 2"},
			wantRest: []string{
				"the clauses the session start left out", "dart-style:\n- clause number 2",
				"clause number 5",
			},
		},
		{
			name:   "no room for a line makes a pointer",
			budget: 90,
			want: []string{
				"Rules digest for dart left out (size limit); load skills: dart-style.",
			},
			wantRest: []string{dartText},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := Fit(sections, testCase.budget)
			for _, want := range testCase.want {
				if !strings.Contains(got.Text, want) {
					t.Errorf("Fit().Text = %q, missing %q", got.Text, want)
				}
			}
			for _, miss := range testCase.wantMiss {
				if strings.Contains(got.Text, miss) {
					t.Errorf("Fit().Text = %q, holds %q", got.Text, miss)
				}
			}
			for _, want := range testCase.wantRest {
				if !strings.Contains(got.Rest["dart"], want) {
					t.Errorf("Fit().Rest[dart] = %q, missing %q", got.Rest["dart"], want)
				}
			}
			if len(testCase.wantRest) == 0 && got.Rest["dart"] != "" || got.Rest["go"] != "" {
				t.Errorf("Fit().Rest = %q, want rest only for a cut dart section", got.Rest)
			}
		})
	}
}

func TestEmbeddedDigestsFitTheCeiling(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load embedded knowledge: %v", err)
	}
	for _, lang := range Languages(idx) {
		sections, renderErr := Render(idx, Request{Languages: []string{lang}})
		if renderErr != nil {
			t.Fatalf("Render(%s) error = %v", lang, renderErr)
		}
		if len(sections) != 1 || len(sections[0].Text) > MaxBytes {
			t.Fatalf("digest for %s: %d sections, want one of at most %d bytes", lang,
				len(sections), MaxBytes)
		}
	}
}
