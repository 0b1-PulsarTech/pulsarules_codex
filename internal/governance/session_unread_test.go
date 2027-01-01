package governance

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

type brokenDart struct{}

func (brokenDart) Languages() []language.ID { return []language.ID{language.Dart} }

func (brokenDart) Summarize(
	context.Context, syntax.Corpus,
) (map[string]*syntax.File, error) {
	return nil, errors.New("dart helper run: signal: killed")
}

func unreadSession(t *testing.T, cfg *config.GovernanceConfig) *Session {
	t.Helper()

	dir := t.TempDir()
	vcstest.Init(t, dir)
	if err := os.WriteFile(
		filepath.Join(dir, "a.dart"),
		[]byte("int a = 1;\n"),
		0o600,
	); err != nil {
		t.Fatalf("write: %v", err)
	}
	repo, err := vcs.Open(dir)
	if err != nil {
		t.Fatalf("vcs.Open: %v", err)
	}
	sess := NewSession(repo, nil, testCatalog(t), cfg)
	sess.providers = func() []syntax.Provider { return []syntax.Provider{brokenDart{}} }
	return sess
}

func onlyRule(id string) *config.GovernanceConfig {
	cfg := config.Defaults()
	cfg.Analyzers = map[string]pass.AnalyzerConfig{}
	for _, built := range registry.Analyzers(registry.Deps{}, registry.GateHistory) {
		cfg.Analyzers[built.ID] = pass.AnalyzerConfig{Enabled: built.ID == id}
	}
	return cfg
}

type brokenStatus struct{ Repository }

func (brokenStatus) WorktreeStatus() (vcs.Status, error) {
	return vcs.Status{}, errors.New("index file open failed")
}

func TestSession_Analyze_FailedStatusIsAGap(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		scope Scope
	}{
		{name: "changed scope", scope: ScopeChanged},
		{name: "commit scope", scope: ScopeCommit},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			sess := unreadSession(t, nil)
			sess.repo = brokenStatus{sess.repo}
			report := sess.Analyze(Request{Scope: testCase.scope})
			want := []string{"the changed files: git status failed"}
			if !slices.Equal(report.Gaps, want) {
				t.Errorf("Gaps = %q, want %q", report.Gaps, want)
			}
		})
	}
}

func lock(t *testing.T, path string) {
	t.Helper()

	stat, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if err = os.Chmod(path, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, stat.Mode().Perm()) })
}

func TestSession_Analyze_LinksAndClosedDirectories(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("root opens what has no permission")
	}
	testCases := []struct {
		name  string
		setUp func(t *testing.T, root string)
		want  []string
	}{
		{
			name: "a link to a file that does not open is all the commit takes",
			setUp: func(t *testing.T, root string) {
				t.Helper()
				target := filepath.Join(t.TempDir(), "far.dart")
				if err := os.WriteFile(target, nil, 0o600); err != nil {
					t.Fatalf("write: %v", err)
				}
				lock(t, target)
				if err := os.Symlink(target, filepath.Join(root, "link.dart")); err != nil {
					t.Fatalf("symlink: %v", err)
				}
			},
		},
		{
			name: "a file in a directory that cannot be entered",
			setUp: func(t *testing.T, root string) {
				t.Helper()
				dir := filepath.Join(root, "sub")
				if err := os.Mkdir(dir, 0o700); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
				if err := os.WriteFile(filepath.Join(dir, "b.md"), nil, 0o600); err != nil {
					t.Fatalf("write: %v", err)
				}
				vcstest.Git(t, root, "add", "sub")
				lock(t, dir)
			},
			want: []string{"1 files could not be read: sub/b.md: file could not be opened"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			sess := unreadSession(t, nil)
			sess.providers = func() []syntax.Provider { return nil }
			testCase.setUp(t, sess.repo.Root())
			report := sess.Analyze(Request{Files: FileSetAll})
			if !slices.Equal(report.Gaps, testCase.want) {
				t.Errorf("Gaps = %q, want %q", report.Gaps, testCase.want)
			}
		})
	}
}

func TestSession_Analyze_UnreadIsAGap(t *testing.T) {
	t.Parallel()

	syntaxOff := config.Defaults()
	syntaxOff.Analyzers = map[string]pass.AnalyzerConfig{"dart-syntax": {Enabled: false}}
	want := []string{"1 dart files could not be read: dart helper run: signal: killed"}

	testCases := []struct {
		name string
		cfg  *config.GovernanceConfig
		req  Request
	}{
		{name: "whole tree, syntax rule on", req: Request{Files: FileSetAll}},
		{name: "whole tree, syntax rule off", cfg: syntaxOff, req: Request{Files: FileSetAll}},
		{
			name: "changed files, syntax rule off", cfg: syntaxOff,
			req: Request{Scope: ScopeChanged},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			report := unreadSession(t, testCase.cfg).Analyze(testCase.req)
			if !slices.Equal(report.Gaps, want) {
				t.Errorf("Gaps = %q, want %q", report.Gaps, want)
			}
		})
	}
}

func TestSession_Analyze_UnopenedFileIsAGap(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("root opens a file with no read permission")
	}
	noSyntax, onlyLinks := onlyRule("typographic-markers"), onlyRule("markdown-link")
	testCases := []struct {
		name string
		cfg  *config.GovernanceConfig
		file string
		want []string
	}{
		{
			name: "a source file", file: "a.dart",
			want: []string{"1 files could not be read: a.dart: file could not be opened"},
		},
		{
			name: "a page only the text rules read", file: "b.md",
			want: []string{"1 files could not be read: b.md: file could not be opened"},
		},
		{
			name: "a source file with every syntax rule off", cfg: noSyntax, file: "a.dart",
			want: []string{"1 files could not be read: a.dart: file could not be opened"},
		},
		{
			name: "a page only a rule that reads on its own opens", cfg: onlyLinks, file: "b.md",
			want: []string{"1 files could not be read: b.md: file could not be opened"},
		},
		{name: "a file no rule reads", file: "c.bin"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			sess := unreadSession(t, testCase.cfg)
			sess.providers = func() []syntax.Provider { return nil }
			path := filepath.Join(sess.repo.Root(), testCase.file)
			if err := os.WriteFile(path, []byte("text\n"), 0o600); err != nil {
				t.Fatalf("write: %v", err)
			}
			if err := os.Chmod(path, 0o000); err != nil {
				t.Fatalf("chmod: %v", err)
			}
			report := sess.Analyze(Request{Files: FileSetAll})
			if !slices.Equal(report.Gaps, testCase.want) {
				t.Errorf("Gaps = %q, want %q", report.Gaps, testCase.want)
			}
		})
	}
}

func TestSession_Analyze_UnreadStagedContentIsAGap(t *testing.T) {
	t.Parallel()

	stagedThen := func(change func(path string) error) func(t *testing.T, root string) {
		return func(t *testing.T, root string) {
			t.Helper()
			vcstest.Git(t, root, "add", "a.dart")
			if err := change(filepath.Join(root, "a.dart")); err != nil {
				t.Fatalf("change: %v", err)
			}
		}
	}
	rewrite := func(path string) error { return os.WriteFile(path, []byte("int b = 1;\n"), 0o600) }
	becomeDir := func(path string) error {
		return errors.Join(os.Remove(path), os.Mkdir(path, 0o700))
	}
	missing := []string{"1 files could not be read: a.dart: staged content is missing from git"}
	testCases := []struct {
		name  string
		setUp func(t *testing.T, root string)
		want  []string
	}{
		{name: "changed again on disk", setUp: stagedThen(rewrite), want: missing},
		{name: "removed from disk", setUp: stagedThen(os.Remove), want: missing},
		{name: "turned into a directory", setUp: stagedThen(becomeDir), want: missing},
		{
			name: "a submodule has no content to take",
			setUp: func(t *testing.T, root string) {
				t.Helper()
				gitlink := "160000," + strings.Repeat("1", 40) + ",lib.dart"
				vcstest.Git(t, root, "update-index", "--add", "--cacheinfo", gitlink)
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			sess := unreadSession(t, nil)
			sess.providers = func() []syntax.Provider { return nil }
			root := sess.repo.Root()
			testCase.setUp(t, root)
			objects := filepath.Join(root, ".git", "objects")
			if err := os.RemoveAll(objects); err != nil {
				t.Fatalf("remove objects: %v", err)
			}
			if err := os.MkdirAll(objects, 0o700); err != nil {
				t.Fatalf("make objects: %v", err)
			}
			report := sess.Analyze(Request{Scope: ScopeCommit})
			if !slices.Equal(report.Gaps, testCase.want) {
				t.Errorf("Gaps = %q, want %q", report.Gaps, testCase.want)
			}
		})
	}
}

func TestSession_Analyze_UnreadNeighbourIsNotAGap(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("root opens what has no permission")
	}
	testCases := []struct {
		name   string
		locked string
	}{
		{name: "a file the commit does not take", locked: "far/b.py"},
		{name: "a directory the commit only links into", locked: "far"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			sess := unreadSession(t, nil)
			sess.providers = func() []syntax.Provider { return nil }
			var logged strings.Builder
			sess.logger = slog.New(slog.NewTextHandler(&logged, nil))
			root := sess.repo.Root()
			if err := os.Mkdir(filepath.Join(root, "far"), 0o700); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			files := map[string]string{
				"far/b.py": "x = 1\n",
				"run.py":   "def run():\n    return 1\n",
				"page.md":  "[gone](far/gone.md)\n",
			}
			for name, content := range files {
				if err := os.WriteFile(
					filepath.Join(root, name),
					[]byte(content),
					0o600,
				); err != nil {
					t.Fatalf("write: %v", err)
				}
			}
			vcstest.Git(t, root, "add", "run.py", "page.md")
			lock(t, filepath.Join(root, testCase.locked))
			report := sess.Analyze(Request{Scope: ScopeCommit})
			if len(report.Gaps) != 0 {
				t.Errorf("Gaps = %q, want none", report.Gaps)
			}
			if got := strings.Count(logged.String(), "could not be opened"); got != 1 {
				t.Errorf("warnings = %d, want 1:\n%s", got, logged.String())
			}
		})
	}
}
