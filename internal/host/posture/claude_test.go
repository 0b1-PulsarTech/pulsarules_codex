package posture

import (
	"testing"
)

func TestReader_Claude(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  bool
	}{
		{
			name: "claude memory",
			files: map[string]string{
				".claude/CLAUDE.md": "# me\nDo the right\nthing. Push to   the limits.\nMeasure first.\n",
			},
			want: true,
		},
		{
			name: "an import",
			files: map[string]string{
				".claude/CLAUDE.md": "@AGENTS.md\n", ".claude/AGENTS.md": text,
			},
			want: true,
		},
		{
			name: "an import from home, four deep",
			files: map[string]string{
				".claude/CLAUDE.md": "see @~/one.md", "one.md": "@two.md", "two.md": "@three.md",
				"three.md": "@four.md", "four.md": text,
			},
			want: true,
		},
		{
			name: "five deep is not read",
			files: map[string]string{
				".claude/CLAUDE.md": "@~/one.md", "one.md": "@two.md", "two.md": "@three.md",
				"three.md": "@four.md", "four.md": "@five.md", "five.md": text,
			},
		},
		{
			name: "an import quoted in code or in a comment is not read",
			files: map[string]string{
				".claude/CLAUDE.md": "`@~/one.md`\n```\n@~/one.md\n```\n<!-- " + text + " -->\n",
				"one.md":            text,
			},
		},
		{
			name: "an import in other kinds of code is not read",
			files: map[string]string{
				".claude/CLAUDE.md": "~~~\n@~/one.md\n~~~\n````\n```\n@~/one.md\n```\n@~/one.md\n````\n\n    @~/one.md\n",
				"one.md":            text,
			},
		},
		{
			name: "an import before punctuation",
			files: map[string]string{
				".claude/CLAUDE.md": "see @~/one.md, then the rest\n", "one.md": text,
			},
			want: true,
		},
		{
			name: "an import of one heading",
			files: map[string]string{
				".claude/CLAUDE.md": "@~/one.md#laws\n", "one.md": text,
			},
			want: true,
		},
		{
			name: "an import with a space in its name",
			files: map[string]string{
				".claude/CLAUDE.md": "@~/my\\ notes.md\n", "my notes.md": text,
			},
			want: true,
		},
		{
			name: "a rule in a folder and one in a linked folder",
			files: map[string]string{
				".claude/rules/go/mine.md": "other", ".claude/rules/ln": "-> ../../shared",
				"shared/a.md": text,
			},
			want: true,
		},
		{
			name: "a rule",
			files: map[string]string{
				".claude/rules/mine.md": text,
			},
			want: true,
		},
		{
			name: "a rule for some paths only",
			files: map[string]string{
				".claude/rules/mine.md": "---\npaths:\n - a\n---\n" + text,
			},
		},
		{
			name: "the AGENTS file alone is never read",
			files: map[string]string{
				".claude/AGENTS.md": text,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := presentFor(t, HostClaude, testCase.files); got != testCase.want {
				t.Errorf("present = %t, want %t", got, testCase.want)
			}
		})
	}
}
