package posture

import (
	"path/filepath"
	"testing"
)

func TestReader_Opencode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  bool
	}{
		{
			name:  "the claude memory when there is no global file",
			files: map[string]string{".claude/CLAUDE.md": text},
			want:  true,
		},
		{
			name: "a claude import, which opencode does not expand",
			files: map[string]string{
				".claude/CLAUDE.md": "@AGENTS.md\n", ".claude/AGENTS.md": text,
			},
		},
		{
			name: "the global file hides the claude one",
			files: map[string]string{
				".claude/CLAUDE.md": text, ".config/opencode/AGENTS.md": "other",
			},
		},
		{
			name: "instructions",
			files: map[string]string{
				".config/opencode/opencode.json": `{"instructions": ["~/notes/*.md"]}`,
				"notes/a.md":                     text,
			},
			want: true,
		},
		{
			name: "instructions of the config that ranks lower",
			files: map[string]string{
				".config/opencode/opencode.jsonc": `{"instructions": ["other.md"]}`,
				".config/opencode/opencode.json":  `{"instructions": ["~/notes/a.md"]}`,
				"notes/a.md":                      text,
			},
			want: true,
		},
		{
			name: "a config.json, which opencode does not read",
			files: map[string]string{
				".config/opencode/config.json": `{"instructions": ["~/notes/a.md"]}`,
				"notes/a.md":                   text,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := presentFor(t, HostOpencode, testCase.files); got != testCase.want {
				t.Errorf("present = %t, want %t", got, testCase.want)
			}
		})
	}
}

func TestWiring(t *testing.T) {
	t.Parallel()

	const (
		wrote   = "opencode write"
		stopped = "opencode blocked"
		byHand  = `"instructions": ["`
	)
	testCases := []blockedCase{
		{
			name:   "a config that does not parse",
			files:  map[string]string{".config/opencode/opencode.json": "{oops"},
			want:   []string{wrote, stopped},
			detail: byHand,
		},
		{
			name:   "a config with no write permission",
			files:  map[string]string{".config/opencode/opencode.json": "{}\n"},
			lock:   ".config/opencode/opencode.json",
			want:   []string{wrote, stopped},
			detail: "read-only",
		},
		{
			name: "a broken config that outranks a good one",
			files: map[string]string{
				".config/opencode/opencode.jsonc": "{oops",
				".config/opencode/opencode.json":  `{"instructions": []}`,
			},
			want:   []string{wrote, stopped},
			detail: "not valid JSON",
		},
		{
			name:   "an instructions value that is no list",
			files:  map[string]string{".config/opencode/opencode.json": `{"instructions": "a.md"}`},
			want:   []string{wrote, stopped},
			detail: byHand,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			checkBlocked(t, testCase)
		})
	}
}

func TestApplyConfig_RoundTrip(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
	}{
		{name: "an empty home", files: map[string]string{}},
		{
			name:  "an empty config",
			files: map[string]string{".config/opencode/opencode.json": "{}\n"},
		},
		{
			name:  "a blank config",
			files: map[string]string{".config/opencode/opencode.json": ""},
		},
		{
			name: "a config with no list",
			files: map[string]string{
				".config/opencode/opencode.json": "{\n  \"a\": 1\n}\n",
				".config/opencode/config.json":   "{}",
			},
		},
		{
			name: "a commented config",
			files: map[string]string{
				".config/opencode/opencode.jsonc": "// mine\n{\n  \"instructions\": [\n    \"a.md\" // keep\n  ],\n  \"z\": 1,\n}\n",
			},
		},
		{
			name: "a linked config",
			files: map[string]string{
				"dots/oc.json":                   "{\"instructions\": []}",
				".config/opencode/opencode.json": "-> ../../dots/oc.json",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := checkRoundTrip(t, testCase.files); !sameTree(got, testCase.files) {
				t.Errorf("tree = %q, want %q", got, testCase.files)
			}
		})
	}
}

func TestRemoval_Opencode(t *testing.T) {
	t.Parallel()

	const ownPath = ".config/opencode/" + ownName
	testCases := []struct {
		name  string
		files func(own string) map[string]string
		want  map[string]string
	}{
		{
			name: "an entry written from home",
			files: func(string) map[string]string {
				return map[string]string{
					".config/opencode/opencode.json": `{"instructions": ["a.md", "~/` + ownPath + `"]}`,
				}
			},
			want: map[string]string{
				".config/opencode/opencode.json": `{"instructions": ["a.md"]}`,
			},
		},
		{
			name: "an entry in each config",
			files: func(own string) map[string]string {
				return map[string]string{
					".config/opencode/opencode.jsonc": `{"instructions": ["a.md", "` + own + `"]}`,
					".config/opencode/opencode.json":  `{"b": 1, "instructions": ["` + own + `"]}`,
				}
			},
			want: map[string]string{
				".config/opencode/opencode.jsonc": `{"instructions": ["a.md"]}`,
				".config/opencode/opencode.json":  `{"b": 1}`,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			seed(t, root, testCase.files(filepath.Join(root, ownPath)))
			apply(t, homesIn(root), IntentRemove)
			if got := treeOf(t, root); !sameTree(got, testCase.want) {
				t.Errorf("tree = %q, want %q", got, testCase.want)
			}
		})
	}
}
