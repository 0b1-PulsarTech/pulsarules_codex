package agentfile

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk/disktest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
)

func TestInstall_NameClash(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		host    subagent.Host
		file    string
		content string
		want    string
	}{
		{
			name: "claude frontmatter name", host: subagent.HostClaude, file: "mine.md",
			content: "---\nname: scout\ndescription: x\n---\nbody\n", want: "scout.md",
		},
		{
			name: "cursor frontmatter name", host: subagent.HostCursor, file: "mine.md",
			content: "---\nname: scout\ndescription: x\n---\nbody\n", want: "scout.md",
		},
		{
			name: "antigravity frontmatter name", host: subagent.HostAntigravity, file: "mine.md",
			content: "---\nname: scout\ndescription: x\n---\nbody\n", want: "scout.md",
		},
		{
			name: "codex toml name", host: subagent.HostCodex, file: "mine.toml",
			content: "name = \"scout\"\ndescription = \"x\"\n", want: "scout.toml",
		},
		{
			name: "claude trailing comment", host: subagent.HostClaude, file: "mine.md",
			content: "---\nname: scout # mine\n---\n", want: "scout.md",
		},
		{
			name: "claude space before colon", host: subagent.HostClaude, file: "mine.md",
			content: "---\nname : scout\n---\n", want: "scout.md",
		},
		{
			name: "claude quoted and crlf", host: subagent.HostClaude, file: "mine.md",
			content: "---\r\nname: \"scout\"\r\n---\r\n", want: "scout.md",
		},
		{
			name: "claude single quoted", host: subagent.HostClaude, file: "mine.md",
			content: "---\nname: 'scout'\n---\n", want: "scout.md",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertClashSkipped(t, testCase.host, testCase.file, testCase.content, testCase.want)
		})
	}
}

func TestInstall_NameClashSpellings(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		host    subagent.Host
		file    string
		content string
		want    string
	}{
		{
			name: "codex no spaces", host: subagent.HostCodex, file: "mine.toml",
			content: "name=\"scout\"\n", want: "scout.toml",
		},
		{
			name: "codex space after equals", host: subagent.HostCodex, file: "mine.toml",
			content: "name= \"scout\"\n", want: "scout.toml",
		},
		{
			name: "codex indented", host: subagent.HostCodex, file: "mine.toml",
			content: "  name = \"scout\"\n", want: "scout.toml",
		},
		{
			name: "codex wide spacing", host: subagent.HostCodex, file: "mine.toml",
			content: "name  =  \"scout\"\n", want: "scout.toml",
		},
		{
			name: "codex trailing comment", host: subagent.HostCodex, file: "mine.toml",
			content: "name = \"scout\" # mine\n", want: "scout.toml",
		},
		{
			name: "codex literal string", host: subagent.HostCodex, file: "mine.toml",
			content: "name = 'scout' # mine\n", want: "scout.toml",
		},
		{
			name: "codex name after other keys", host: subagent.HostCodex, file: "mine.toml",
			content: "description = \"x\"\nname = \"scout\"\n", want: "scout.toml",
		},
		{
			name: "marker mention still counts as foreign", host: subagent.HostCodex,
			file: "mine.toml", content: "# " + ownedfile.Marker + " is skipped\nname = \"scout\"\n",
			want: "scout.toml",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertClashSkipped(t, testCase.host, testCase.file, testCase.content, testCase.want)
		})
	}
}

func assertClashSkipped(tb testing.TB, host subagent.Host, file, content, want string) {
	tb.Helper()
	dir := filepath.Join(tb.TempDir(), "agents")
	seedFile(tb, filepath.Join(dir, file), content)
	var rep report.Report
	if err := Install(request(tb, "scout", "reviewer"), Dest{host, dir}, &rep); err != nil {
		tb.Fatalf("Install: %v", err)
	}
	disktest.AssertMissing(tb, filepath.Join(dir, want))
	assertNote(tb, rep.Warnings, "skipped subagent scout: "+file+" already defines that name")
	assertPresent(tb, filepath.Join(dir, strings.Replace(want, "scout", "reviewer", 1)))
}

func TestInstall_NoClashFromOtherNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		host    subagent.Host
		file    string
		content string
	}{
		{"claude other name", subagent.HostClaude, "a.md", "---\nname: other\n---\n"},
		{
			"claude name only in the body",
			subagent.HostClaude,
			"a.md",
			"---\nx: 1\n---\nname: scout\n",
		},
		{"claude no frontmatter", subagent.HostClaude, "a.md", "name: scout\n"},
		{"claude broken frontmatter", subagent.HostClaude, "a.md", "---\nname: [scout\n---\n"},
		{"claude unterminated", subagent.HostClaude, "a.md", "---\nname: scout\n"},
		{"codex other name", subagent.HostCodex, "a.toml", "name = \"other\"\n"},
		{"codex name in a table", subagent.HostCodex, "a.toml", "[t]\nname = \"scout\"\n"},
		{
			"codex name in a multiline string", subagent.HostCodex, "a.toml",
			"text = \"\"\"\nname = \"scout\"\n\"\"\"\n",
		},
		{"codex unquoted", subagent.HostCodex, "a.toml", "name = scout\n"},
		{"codex wrong key", subagent.HostCodex, "a.toml", "nickname = \"scout\"\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := filepath.Join(t.TempDir(), "agents")
			seedFile(t, filepath.Join(dir, testCase.file), testCase.content)
			var rep report.Report
			if err := Install(request(t, "scout"), Dest{testCase.host, dir}, &rep); err != nil {
				t.Fatalf("Install: %v", err)
			}
			assertPresent(t, filepath.Join(dir, "scout"+filepath.Ext(testCase.file)))
			if len(rep.Warnings) != 0 {
				t.Errorf("warnings = %v, want none", rep.Warnings)
			}
		})
	}
}

func TestInstall_NoClashFromUnrelatedFiles(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	seedFile(t, filepath.Join(dir, "other.md"), "---\nname: other\n---\nscout is mentioned\n")
	seedFile(t, filepath.Join(dir, "notes.txt"), "name: scout\n")
	var rep report.Report
	err := Install(
		request(t, "scout"), Dest{subagent.HostClaude, dir}, &rep,
	)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	assertPresent(t, filepath.Join(dir, "scout.md"))
	if len(rep.Warnings) != 0 {
		t.Errorf("warnings = %v, want none", rep.Warnings)
	}
}

func TestInstall_ClaudeUserOverrideAdvisory(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		seed        string
		projectSeed string
		global      bool
		want        bool
	}{
		{name: "foreign user agent is overridden", seed: "mine\n", want: true},
		{
			name: "owned user agent is not advised",
			seed: "<!-- " + ownedfile.Marker + " sha256=" + strings.Repeat("a", 64) + "; x -->\n",
		},
		{name: "no user agent", seed: ""},
		{name: "global install", seed: "mine\n", global: true},
		{name: "project file kept as foreign", seed: "mine\n", projectSeed: "mine too\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			userDir := filepath.Join(t.TempDir(), "user")
			if testCase.seed != "" {
				seedFile(t, filepath.Join(userDir, "agents", "scout.md"), testCase.seed)
			}
			req := request(t, "scout")
			req.Global = testCase.global
			req.UserClaudeDir = userDir
			dir := filepath.Join(base, ".claude", "agents")
			if testCase.projectSeed != "" {
				seedFile(t, filepath.Join(dir, "scout.md"), testCase.projectSeed)
			}
			var rep report.Report
			if err := Install(
				req,
				Dest{subagent.HostClaude, dir},
				&rep,
			); err != nil {
				t.Fatalf("Install: %v", err)
			}
			got := strings.Contains(
				strings.Join(rep.Warnings, "\n"),
				"overrides your user agent",
			)
			if got != testCase.want {
				t.Errorf(
					"advisory = %v, want %v (warnings %v)",
					got,
					testCase.want,
					rep.Warnings,
				)
			}
		})
	}
}
