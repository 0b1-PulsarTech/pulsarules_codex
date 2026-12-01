package agentcheck

import (
	"strings"
	"testing"
)

func TestSubagents_Identity(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		mutate      func(*agentSpec)
		wantProblem string
	}{
		{"valid agent", func(*agentSpec) {}, ""},
		{
			"id differs from stem",
			func(spec *agentSpec) { spec.id = "other" },
			"does not match file name",
		},
		{
			"id shape",
			func(spec *agentSpec) { spec.stem, spec.id = "Scribe", "Scribe" },
			"id must start with",
		},
		{
			"id too short",
			func(spec *agentSpec) { spec.stem, spec.id = "a", "a" },
			"id must start with",
		},
		{
			"host built-in id",
			func(spec *agentSpec) { spec.stem, spec.id = "explore", "explore" },
			"host built-in",
		},
		{
			"host built-in id any case",
			func(spec *agentSpec) { spec.stem, spec.id = "worker", "worker" },
			"host built-in",
		},
		{
			"claude code guide id",
			func(spec *agentSpec) { spec.stem, spec.id = "claude-code-guide", "claude-code-guide" },
			"host built-in",
		},
		{"empty name", func(spec *agentSpec) { spec.name = "" }, "has no name"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			spec := validAgent()
			testCase.mutate(&spec)
			assertSingleProblem(t, Subagents, agentIndex(t, spec), testCase.wantProblem)
		})
	}
}

func TestSubagents_Description(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		mutate      func(*agentSpec)
		wantProblem string
	}{
		{
			"empty description",
			func(spec *agentSpec) { spec.description = "" },
			"has no description",
		},
		{
			"long description",
			func(spec *agentSpec) { spec.description = strings.Repeat("a", 301) },
			"300",
		},
		{"non-ascii description", func(spec *agentSpec) { spec.description = "café" }, "ASCII"},
		{
			"tab in description",
			func(spec *agentSpec) { spec.description = `"a\tb"` },
			"control character",
		},
		{
			"escape in description",
			func(spec *agentSpec) { spec.description = `"a\x1bb"` },
			"control character",
		},
		{
			"delete in description",
			func(spec *agentSpec) { spec.description = `"a\x7fb"` },
			"control character",
		},
		{
			"newline in description",
			func(spec *agentSpec) { spec.description = `"a\nb"` },
			"one line",
		},
		{
			"quote in description",
			func(spec *agentSpec) { spec.description = `'say "hi"'` },
			"quote or backslash",
		},
		{
			"backslash in description",
			func(spec *agentSpec) { spec.description = `'a\b'` },
			"quote or backslash",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			spec := validAgent()
			testCase.mutate(&spec)
			assertSingleProblem(t, Subagents, agentIndex(t, spec), testCase.wantProblem)
		})
	}
}

func TestSubagents_EnumsAndSkills(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		mutate      func(*agentSpec)
		wantProblem string
	}{
		{"bad tier", func(spec *agentSpec) { spec.tier = "huge" }, `tier "huge"`},
		{"missing tier", func(spec *agentSpec) { spec.tier = "" }, `tier ""`},
		{"bad access", func(spec *agentSpec) { spec.access = "root" }, `access "root"`},
		{
			"bad deny tool",
			func(spec *agentSpec) { spec.extra = "deny_tools: [net]\n" },
			`deny_tools "net"`,
		},
		{
			"good deny tools",
			func(spec *agentSpec) { spec.extra = "deny_tools: [shell, web]\n" },
			"",
		},
		{
			"unknown preload skill",
			func(spec *agentSpec) { spec.extra = "preload_skills: [ghost]\n" },
			`unknown skill "ghost"`,
		},
		{
			"unknown load skill",
			func(spec *agentSpec) { spec.extra = "load_skills: [ghost]\n" },
			`unknown skill "ghost"`,
		},
		{
			"known skills",
			func(spec *agentSpec) { spec.extra = "preload_skills: [s1]\nload_skills: [project-router]\n" },
			"",
		},
		{
			"preload router",
			func(spec *agentSpec) { spec.extra = "preload_skills: [project-router]\n" },
			"project-router",
		},
		{
			"unknown preload role",
			func(spec *agentSpec) { spec.extra = "preload_roles: [ghost]\n" },
			`preload_roles "ghost"`,
		},
		{
			"known preload roles",
			func(spec *agentSpec) { spec.extra = "preload_roles: [navigation, style]\n" },
			"",
		},
		{
			"role preloads are outside the cap",
			func(spec *agentSpec) {
				spec.extra = "preload_skills: [s1, s1, s1]\npreload_roles: [navigation, style]\n"
			},
			"",
		},
		{
			"too many preloads",
			func(spec *agentSpec) { spec.extra = "preload_skills: [s1, s1, s1, s1]\n" },
			"at most 3",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			spec := validAgent()
			testCase.mutate(&spec)
			assertSingleProblem(t, Subagents, agentIndex(t, spec), testCase.wantProblem)
		})
	}
}
