package agents

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
)

func TestShadows(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		link  string
		want  []Shadow
	}{
		{name: "no CLAUDE.md"},
		{name: "the user's own directory", files: map[string]string{".claude/CLAUDE.md": "mine\n"}},
		{name: "an empty file", files: map[string]string{"work/crab/CLAUDE.md": " \n\n"}},
		{
			name:  "an import of AGENTS.md",
			files: map[string]string{"work/crab/CLAUDE.md": "@AGENTS.md\n"},
			want:  []Shadow{{Path: "work/crab/CLAUDE.md", IsImportOnly: true}},
		},
		{
			name:  "an import from the dot directory",
			files: map[string]string{"work/crab/.claude/CLAUDE.md": "\n@../AGENTS.md\r\n"},
			want:  []Shadow{{Path: "work/crab/.claude/CLAUDE.md", IsImportOnly: true}},
		},
		{
			name: "own text in each place",
			files: map[string]string{
				"work/crab/CLAUDE.md":         "@AGENTS.md\nmine\n",
				"work/crab/.claude/CLAUDE.md": "mine\n",
				"work/crab/CLAUDE.local.md":   "mine\n",
			},
			want: []Shadow{
				{Path: "work/crab/CLAUDE.md"},
				{Path: "work/crab/.claude/CLAUDE.md"},
				{Path: "work/crab/CLAUDE.local.md"},
			},
		},
		{
			name:  "text in a parent directory",
			files: map[string]string{"work/CLAUDE.md": "mine\n"},
			want:  []Shadow{{Path: "work/CLAUDE.md", IsAbove: true}},
		},
		{
			name: "a link to AGENTS.md",
			link: "work/crab/CLAUDE.md",
			want: []Shadow{{Path: "work/crab/CLAUDE.md", IsImportOnly: true}},
		},
		{
			name:  "a file where a directory would be",
			files: map[string]string{"work/crab/.claude": "x"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			home := t.TempDir()
			dir := filepath.Join(home, "work", "crab")
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			overwrite(t, filepath.Join(dir, FileName), "# ours\n")
			for name, body := range testCase.files {
				path := filepath.Join(home, name)
				if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
				overwrite(t, path, body)
			}
			if testCase.link != "" {
				if err := os.Symlink(FileName, filepath.Join(home, testCase.link)); err != nil {
					t.Fatalf("symlink: %v", err)
				}
			}
			want := slices.Clone(testCase.want)
			for index := range want {
				want[index].Path = filepath.Join(home, want[index].Path)
			}
			got, err := Shadows(dir, filepath.Join(home, ".claude"))
			if err != nil || !slices.Equal(got, want) {
				t.Errorf("Shadows = %+v, %v, want %+v", got, err, want)
			}
		})
	}
}

func TestWarnShadows(t *testing.T) {
	t.Parallel()

	const above = ", above this project, hides its AGENTS.md from Claude Code; " +
		"it may serve other projects too"
	testCases := []struct {
		name string
		body string
		file string
		want string
	}{
		{name: "own text above", body: "mine\n", file: "../CLAUDE.md", want: above},
		{name: "an import above", body: "@AGENTS.md\n", file: "../CLAUDE.md", want: above},
		{
			name: "an import", body: "@AGENTS.md\n",
			want: " only imports AGENTS.md; delete it: Claude Code reads AGENTS.md alone, " +
				"and in a worktree this file hides the linked one",
		},
		{
			name: "own text", body: "mine\n",
			want: " hides AGENTS.md from Claude Code; " +
				"move its text into the project section and delete it",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := filepath.Join(t.TempDir(), "crab")
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			path := filepath.Join(dir, cmp.Or(testCase.file, "CLAUDE.md"))
			overwrite(t, path, testCase.body)
			var rpt report.Report
			WarnShadows(dir, "", &rpt)
			if want := []string{path + testCase.want}; !slices.Equal(rpt.Warnings, want) {
				t.Errorf("warnings = %q, want %q", rpt.Warnings, want)
			}
			if got := fileOf(t, path); got != testCase.body {
				t.Errorf("file = %q, want it untouched", got)
			}
		})
	}
}

func TestInstall_LinkToClaudeFile(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		file string
		text string
	}{
		{name: "the only copy of the text", file: "CLAUDE.md", text: "my only copy\n"},
		{
			name: "our page written through the link",
			file: "CLAUDE.md",
			text: "<!-- " + ownedfile.Marker + " -->\n",
		},
		{name: "a local file", file: "CLAUDE.local.md", text: "my only copy\n"},
		{name: "a file nobody wrote yet", file: "CLAUDE.md"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			path := filepath.Join(dir, testCase.file)
			if testCase.text != "" {
				overwrite(t, path, testCase.text)
			}
			if err := os.Symlink(testCase.file, filepath.Join(dir, FileName)); err != nil {
				t.Fatalf("symlink: %v", err)
			}
			var rpt report.Report
			if err := Install(request(t, dir), &rpt); err != nil {
				t.Fatalf("Install: %v", err)
			}
			if err := Remove(dir, &rpt); err != nil {
				t.Fatalf("Remove: %v", err)
			}
			WarnShadows(dir, "", &rpt)
			got, _ := os.ReadFile(path)
			if string(got) != testCase.text {
				t.Errorf("%s = %q, want %q", testCase.file, got, testCase.text)
			}
			warnings := strings.Join(rpt.Warnings, "\n")
			if strings.Contains(warnings, "delete it") ||
				!strings.Contains(warnings, "move that file over the link") {
				t.Errorf("warnings = %q, want the move and no delete", warnings)
			}
		})
	}
}

func TestShadows_SparesTheHomeDirectory(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "work")
	for _, folder := range []string{dir, filepath.Join(home, ".claude")} {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
	}
	overwrite(t, filepath.Join(home, ".claude", "CLAUDE.md"), "mine\n")
	t.Setenv("HOME", home)

	got, err := Shadows(dir, filepath.Join(home, "configured"))
	if err != nil || len(got) != 0 {
		t.Errorf("Shadows = %+v, %v, want the user's own files spared", got, err)
	}
}
