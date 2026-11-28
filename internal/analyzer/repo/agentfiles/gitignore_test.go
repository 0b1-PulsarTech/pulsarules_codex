package agentfiles

import (
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestIgnoresAgentName(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		pattern string
		want    bool
	}{
		{"claude dir", ".claude/", true},
		{"rooted claude dir", "/.claude", true},
		{"claude contents", ".claude/*", true},
		{"recursive claude contents", ".claude/**", true},
		{"any depth", "**/CLAUDE.md", true},
		{"nested path", "docs/AGENTS.md", true},
		{"mcp json", ".mcp.json", true},
		{"mixed case", ".MCP.json", true},
		{"pulsarules glob is meant to be committed", ".pulsarules*", false},
		{"pulsarules file is meant to be committed", ".pulsarules.yaml", false},
		{"languages file is meant to be committed", ".pulsarules-languages.json", false},
		{"settings file under the dir", ".claude/settings.local.json", true},
		{"json glob under the dir", ".claude/*.json", true},
		{"recursive dir glob", ".claude/**/", true},
		{"name with a trailing glob", ".claude*", true},
		{"trailing spaces", ".claude/   ", true},
		{"crlf line ending", ".claude/\r", true},
		{"mixed case dir", ".Claude/", true},
		{"codex dir", ".codex/", true},
		{"opencode dir", "/.opencode/", true},
		{"agents dir", ".agents/", true},
		{"cursor dir", ".cursor/rules", true},
		{"opencode json", "opencode.json", true},
		{"rooted mcp json with spaces", "/.mcp.json  ", true},
		{"negated file under the dir", "!/.claude/keep", false},
		{"similar dir name", "/.claude-cache/", false},
		{"backup of an agent file", "CLAUDE.md.bak", false},
		{"escaped trailing space", ".claude\\ ", false},
		{"negation", "!.claude/", false},
		{"comment", "# .claude", false},
		{"blank", "   ", false},
		{"build dir", "dist/", false},
		{"template", "AGENTS.md.tmpl", false},
		{"wildcard only", "*.md", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if _, got := agentNameIn(testCase.pattern); got != testCase.want {
				t.Errorf("agentNameIn(%q) = %v, want %v", testCase.pattern, got, testCase.want)
			}
		})
	}
}

func TestGitignoreFindings(t *testing.T) {
	t.Parallel()

	files := fstest.MapFS{
		".gitignore":       {Data: []byte("dist/\n.claude/\n")},
		"sub/.gitignore":   {Data: []byte("# c\nCLAUDE.md\n.mcp.json\n")},
		"clean/.gitignore": {Data: []byte("dist/\n")},
		"tmpl/.gitignore":  {Data: []byte(".claude/\n")},
	}
	testCases := []struct {
		name      string
		tracked   []string
		params    map[string]any
		noSources bool
		want      []string
	}{
		{
			"root and nested",
			[]string{".gitignore", "sub/.gitignore"},
			nil, false,
			[]string{".gitignore:2", "sub/.gitignore:2", "sub/.gitignore:3"},
		},
		{"clean file", []string{"clean/.gitignore"}, nil, false, nil},
		{"untracked gitignore is not read", []string{"main.go"}, nil, false, nil},
		{
			"allow glob",
			[]string{".gitignore", "tmpl/.gitignore"},
			map[string]any{"allow": []any{"tmpl/**"}},
			false,
			[]string{".gitignore:2"},
		},
		{"unreadable file", []string{"gone/.gitignore"}, nil, false, nil},
		{"no sources", []string{".gitignore"}, nil, true, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := contextWith(testCase.params)
			if !testCase.noSources {
				ctx.Sources = source.NewFSProvider(files, "", source.SkipSet{})
			}
			allow, _ := ctx.Params(ID).Globs(ParamAllow)
			got := gitignoreFindings(ctx, testCase.tracked, allow)
			if len(got) != len(testCase.want) {
				t.Fatalf("findings = %+v, want %v", got, testCase.want)
			}
			for idx, want := range testCase.want {
				hit := got[idx]
				if hit.File+":"+strconv.Itoa(hit.Line) != want ||
					hit.Severity != finding.SeverityWarning ||
					hit.AnalyzerID != GitignoreID {
					t.Errorf("finding %d = %+v, want warning at %s", idx, hit, want)
				}
			}
		})
	}
}

func TestAnalyzeReportsGitignore(t *testing.T) {
	t.Parallel()

	ctx := contextWith(nil)
	ctx.Sources = source.NewFSProvider(
		fstest.MapFS{".gitignore": {Data: []byte(".mcp.json\n")}}, "", source.SkipSet{},
	)
	got := NewAnalyzer(&listerStub{files: []string{".gitignore", ".claude/a"}}).Analyze(ctx)
	if len(got) != 2 || got[0].AnalyzerID != ID || got[1].AnalyzerID != GitignoreID {
		t.Fatalf("findings = %+v, want the tracked agent file then the gitignore line", got)
	}
}

func TestAgentNameAdvice(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		pattern string
		want    string
	}{
		{"install writes the dir", ".claude/", "info/exclude"},
		{"install writes the mcp file", ".mcp.json", "info/exclude"},
		{"install writes opencode json", "opencode.json", "info/exclude"},
		{"install never writes CLAUDE.md", "CLAUDE.md", "does not write"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			name, found := agentNameIn(testCase.pattern)
			if !found {
				t.Fatalf("agentNameIn(%q) found nothing", testCase.pattern)
			}
			if got := gitignoreAdvice(name); !strings.Contains(got, testCase.want) {
				t.Errorf(
					"gitignoreAdvice(%q) = %q, want it to contain %q",
					name,
					got,
					testCase.want,
				)
			}
		})
	}
}
