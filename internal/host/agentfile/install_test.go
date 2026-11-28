package agentfile

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func request(tb testing.TB, ids ...string) Request {
	tb.Helper()
	idx, templates, err := knowledge.Load("")
	if err != nil {
		tb.Fatalf("load knowledge: %v", err)
	}
	rnd, err := render.NewRenderer(templates)
	if err != nil {
		tb.Fatalf("new renderer: %v", err)
	}
	return Request{Index: idx, Renderer: rnd, IDs: ids}
}

func seedFile(tb testing.TB, path, content string) {
	tb.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		tb.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		tb.Fatalf("seed %q: %v", path, err)
	}
}

func assertPresent(tb testing.TB, path string) {
	tb.Helper()
	if _, err := os.Stat(path); err != nil {
		tb.Errorf("expected %q to exist: %v", path, err)
	}
}

func assertMissing(tb testing.TB, path string) {
	tb.Helper()
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		tb.Errorf("expected %q to be absent, stat err = %v", path, err)
	}
}

func assertNote(tb testing.TB, entries []string, substr string) {
	tb.Helper()
	if !strings.Contains(strings.Join(entries, "\n"), substr) {
		tb.Errorf("entries = %v, want one containing %q", entries, substr)
	}
}

func readAll(tb testing.TB, path string) string {
	tb.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		tb.Fatalf("read %q: %v", path, err)
	}
	return string(content)
}

func TestInstall_WritesOwnedFilePerHost(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		host subagent.Host
		dir  string
		file string
	}{
		{"claude", subagent.HostClaude, ".claude/agents", "scout.md"},
		{"codex", subagent.HostCodex, ".codex/agents", "scout.toml"},
		{"opencode", subagent.HostOpencode, ".opencode/agents", "scout.md"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			req := request(t, "scout")
			dir := filepath.Join(base, testCase.dir)
			var rep report.Report
			if err := Install(req, Dest{testCase.host, dir}, &rep); err != nil {
				t.Fatalf("Install: %v", err)
			}
			path := filepath.Join(dir, testCase.file)
			if !strings.Contains(readAll(t, path), ownedfile.Marker) {
				t.Errorf("%s lacks the ownership marker", path)
			}
			assertNote(t, rep.Notes, "installed subagent: "+path)
			if got := readAll(
				t,
				filepath.Join(dir, ".gitignore"),
			); !strings.Contains(
				got,
				testCase.file,
			) ||
				!strings.Contains(got, ".gitignore") {
				t.Errorf("project .gitignore = %q, want the agent and itself", got)
			}
		})
	}
}

func TestInstall_EmptySelectionCreatesNothing(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	var rep report.Report
	err := Install(
		request(t), Dest{subagent.HostClaude, dir}, &rep,
	)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	assertMissing(t, dir)
	if len(rep.Notes)+len(rep.Warnings) != 0 {
		t.Errorf("report = %+v, want empty", rep)
	}
}

func TestInstall_KeepsForeignFileOfTheSameName(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	foreign := filepath.Join(dir, "scout.md")
	seedFile(t, foreign, "my own scout\n")
	var rep report.Report
	err := Install(
		request(t, "scout"), Dest{subagent.HostClaude, dir}, &rep,
	)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if got := readAll(t, foreign); got != "my own scout\n" {
		t.Errorf("foreign file was changed: %q", got)
	}
	assertNote(t, rep.Warnings, "left "+foreign+" alone: not written by pulsarules")
	if len(rep.Notes) != 0 {
		t.Errorf("notes = %v, want none for a kept file", rep.Notes)
	}
	assertMissing(t, filepath.Join(dir, ".gitignore"))
}

func TestInstall_ReinstallIsIdempotent(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	req := request(t, "scout", "reviewer")
	var firstRep report.Report
	if err := Install(req, Dest{subagent.HostCodex, dir}, &firstRep); err != nil {
		t.Fatalf("first install: %v", err)
	}
	before := readAll(t, filepath.Join(dir, "scout.toml"))
	ignore := readAll(t, filepath.Join(dir, ".gitignore"))
	var secondRep report.Report
	if err := Install(req, Dest{subagent.HostCodex, dir}, &secondRep); err != nil {
		t.Fatalf("second install: %v", err)
	}
	if got := readAll(t, filepath.Join(dir, "scout.toml")); got != before {
		t.Errorf("reinstall changed scout.toml")
	}
	if got := readAll(t, filepath.Join(dir, ".gitignore")); got != ignore {
		t.Errorf("reinstall changed .gitignore: %q", got)
	}
	if len(secondRep.Warnings) != 0 {
		t.Errorf("warnings on reinstall: %v", secondRep.Warnings)
	}
}

func TestInstall_EditedOwnedFileIsBackedUp(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	req := request(t, "scout")
	var rep report.Report
	if err := Install(req, Dest{subagent.HostClaude, dir}, &rep); err != nil {
		t.Fatalf("install: %v", err)
	}
	path := filepath.Join(dir, "scout.md")
	if err := os.WriteFile(path, []byte(readAll(t, path)+"\nmy edit\n"), 0o600); err != nil {
		t.Fatalf("edit: %v", err)
	}
	var againRep report.Report
	if err := Install(req, Dest{subagent.HostClaude, dir}, &againRep); err != nil {
		t.Fatalf("reinstall: %v", err)
	}
	assertNote(t, againRep.Warnings, ".pulsarules-backup")
	if strings.Contains(readAll(t, path), "my edit") {
		t.Errorf("edit survived in the live file")
	}
}

func TestInstall_UnknownIDIsSkipped(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	var rep report.Report
	err := Install(
		request(t, "no-such-agent"),
		Dest{subagent.HostClaude, dir},
		&rep,
	)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	assertNote(t, rep.Warnings, "skipped subagent (unknown): no-such-agent")
}

func TestInstall_WriteFailure(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	blocker := filepath.Join(base, "agents")
	seedFile(t, blocker, "a file where the directory should be")
	var rep report.Report
	err := Install(
		request(t, "scout"), Dest{subagent.HostClaude, blocker}, &rep,
	)
	if err == nil {
		t.Fatal("expected an error when the agents dir is a file")
	}
}

const (
	mentionBody = "---\nname: mine\n---\nIgnore files carrying the line " +
		ownedfile.Marker + "; they are generated.\n"
	unhashedBody = "<!-- " + ownedfile.Marker + "; re-run install -->\nmine\n"
	badHashBody  = "<!-- " + ownedfile.Marker + " sha256=deadbeef; x -->\nmine\n"
	codexMention = "name = \"mine\"\n# " + ownedfile.Marker + " is what we skip\n"
)

func TestInstall_NeverOverwritesFilesThatOnlyMentionTheMarker(t *testing.T) {
	t.Parallel()

	const codexBadStamp = "# " + ownedfile.Marker + " sha256=nothex; x\nname = \"mine\"\n"

	testCases := []struct {
		name string
		host subagent.Host
		file string
		seed string
	}{
		{"mention in body", subagent.HostClaude, "scout.md", mentionBody},
		{"marker without hash", subagent.HostClaude, "scout.md", unhashedBody},
		{"marker with a wrong hash", subagent.HostClaude, "scout.md", badHashBody},
		{"opencode mention", subagent.HostOpencode, "scout.md", mentionBody},
		{"codex mention", subagent.HostCodex, "scout.toml", codexMention},
		{"codex wrong hash", subagent.HostCodex, "scout.toml", codexBadStamp},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := filepath.Join(t.TempDir(), "agents")
			path := filepath.Join(dir, testCase.file)
			seedFile(t, path, testCase.seed)
			var rep report.Report
			if err := Install(request(t, "scout"), Dest{testCase.host, dir}, &rep); err != nil {
				t.Fatalf("Install: %v", err)
			}
			if got := readAll(t, path); got != testCase.seed {
				t.Errorf("user file changed: %q", got)
			}
			assertNote(t, rep.Warnings, "left "+path+" alone")
			assertMissing(t, path+ownedfile.BackupSuffix)
			assertMissing(t, filepath.Join(dir, ".gitignore"))
		})
	}
}

func customRequest(tb testing.TB, agentDoc string) Request {
	tb.Helper()
	const rule = "---\nid: honesty\nname: Honesty\n---\n\n> Be honest.\n\n" +
		`{{define "must"}}` + "\n1. Label every claim.\n{{end}}\n\n" +
		`{{define "examples"}}` + "\nx\n{{end}}\n\n" + `{{define "forbidden"}}` + "\n- y\n{{end}}\n"
	root := tb.TempDir()
	standards := filepath.Join(root, "knowledge", "standards")
	files := map[string]string{
		"skills.yaml":         "skills:\n  - id: project-router\n    name: R\n    description: d\n",
		"rules/honesty.md":    rule,
		"patterns/README.md":  "# p\n",
		"workflows/README.md": "# w\n",
		"subagents/agent.md":  agentDoc,
	}
	for name, content := range files {
		seedFile(tb, filepath.Join(standards, name), content)
	}
	idx, _, err := knowledge.Load(root)
	if err != nil {
		tb.Fatalf("Load: %v", err)
	}
	base := request(tb)
	base.Index = idx
	base.IDs = []string{"agent"}
	return base
}

func TestInstall_RenderFailures(t *testing.T) {
	t.Parallel()

	const front = "---\nid: agent\nname: Agent\ndescription: Does work.\ntier: fast\n"
	testCases := []struct {
		name string
		doc  string
	}{
		{
			name: "unknown access is rejected by the host renderer",
			doc:  front + "access: bogus\n---\n\nDo it.\n",
		},
		{
			name: "unreadable rule composition",
			doc:  front + "access: read-only\ncompose_rules:\n  - no-such-rule\n---\n\nDo it.\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			req := customRequest(t, testCase.doc)
			dir := filepath.Join(t.TempDir(), "agents")
			var rep report.Report
			if err := Install(req, Dest{subagent.HostClaude, dir}, &rep); err == nil {
				t.Fatal("Install must report the render failure")
			}
			assertMissing(t, dir)
		})
	}
}

func TestInstall_DirectoryFailure(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	parent := t.TempDir()
	if err := os.Chmod(parent, 0o500); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o700) })
	var rep report.Report
	err := Install(
		request(t, "scout"), Dest{subagent.HostClaude, filepath.Join(parent, "agents")}, &rep,
	)
	if err == nil {
		t.Fatal("Install must report a directory it cannot create")
	}
}

func TestInstall_ExcludeModeWritesNoGitignore(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	req := request(t, "scout")
	req.Ignore = gitignore.ModeExclude
	var rep report.Report
	if err := Install(req, Dest{subagent.HostClaude, dir}, &rep); err != nil {
		t.Fatalf("Install: %v", err)
	}
	assertMissing(t, filepath.Join(dir, ".gitignore"))
	assertPresent(t, filepath.Join(dir, "scout.md"))
}
