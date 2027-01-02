package install

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/selection"
)

func TestNoteBare(t *testing.T) {
	t.Parallel()

	idx := subagentIndex(t)
	testCases := []struct {
		name     string
		files    []string
		override []string
		isAll    bool
		want     bool
		wantWarn string
	}{
		{
			name:     "terraform only",
			files:    []string{"main.tf"},
			isAll:    true,
			want:     true,
			wantWarn: "language-neutral",
		},
		{
			name:     "markdown only",
			files:    []string{"README.md"},
			isAll:    true,
			want:     true,
			wantWarn: "language-neutral",
		},
		{
			name:     "nix and terraform",
			files:    []string{"flake.nix", "infra/main.tf", "run.sh", "ci.yaml"},
			isAll:    true,
			want:     true,
			wantWarn: "language-neutral",
		},
		{
			name:  "explicit skills print no neutral note",
			files: []string{"main.tf"},
			want:  true,
		},
		{
			name:     "empty repo is neutral",
			isAll:    true,
			want:     true,
			wantWarn: "--languages",
		},
		{
			name:     "a language flag is not neutral only",
			files:    []string{"main.tf"},
			override: []string{"go"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			for _, name := range testCase.files {
				path := filepath.Join(dir, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte("x\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cmd := &Command{languages: testCase.override}
			cfg := installConfig{absBase: dir, isAll: testCase.isAll}
			facts := loadFacts(cmd, cfg, io.Discard)
			set, _, err := resolveLanguages(cfg, facts)
			if err != nil {
				t.Fatalf("resolveLanguages: %v", err)
			}
			var stderr bytes.Buffer
			if got := noteBare(cfg, idx, set, &stderr); got != testCase.want {
				t.Errorf("noteBare = %v, want %v", got, testCase.want)
			}
			assertFragment(t, "stderr", stderr.String(), testCase.wantWarn)
		})
	}
}

const rustManifest = "Cargo.toml"

func writeFiles(tb testing.TB, dir string, names []string) {
	tb.Helper()

	for _, name := range names {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			tb.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x\n"), 0o600); err != nil {
			tb.Fatal(err)
		}
	}
}

func installedFamilies(tb testing.TB, dir string) []string {
	tb.Helper()

	page, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if err != nil {
		tb.Fatal(err)
	}
	var found []string
	for _, family := range []string{"go", "dart", "py", "ts"} {
		id := family + "-style"
		isInstalled := exists(tb, dir, ".claude", "skills", id, "SKILL.md")
		if isListed := strings.Contains(string(page), "- `"+id+"` - "); isListed != isInstalled {
			tb.Errorf("%s: AGENTS.md lists it %v, installed %v", id, isListed, isInstalled)
		}
		if isInstalled {
			found = append(found, family)
		}
	}
	if !exists(tb, dir, ".claude", "skills", "commits", "SKILL.md") {
		tb.Error("the neutral commits skill is missing")
	}
	return found
}

func projectInstall(dir string) Command {
	return Command{
		project: dir, target: []string{"claude", "codex"}, all: true,
		noHooks: true, noMCP: true, noGitHooks: true,
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestRun_OnlyKnownLanguagesBringTheirSkills(t *testing.T) {
	testCases := []struct {
		name      string
		files     []string
		languages []string
		want      []string
		wantNote  string
	}{
		{name: "empty directory", wantNote: "--languages"},
		{
			name:     "only unknown files",
			files:    []string{"LICENSE", ".gitignore"},
			wantNote: "--languages",
		},
		{name: "rust manifest", files: []string{rustManifest}, wantNote: "--languages"},
		{name: "rust source", files: []string{"src/main.rs"}, wantNote: "--languages"},
		{name: "empty directory asking for go", languages: []string{"go"}, want: []string{"go"}},
		{name: "go source without a module", files: []string{"main.go"}, want: []string{"go"}},
		{
			name:  "go module below the depth limit",
			files: []string{"a/b/c/d/go.mod"},
			want:  []string{"go"},
		},
		{
			name:  "go module beside a rust manifest",
			files: []string{"go.mod", rustManifest},
			want:  []string{"go"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, testCase.files)
			cmd := projectInstall(dir)
			cmd.languages = testCase.languages
			_, stderr, err := runCommand(t, &cmd)
			if err != nil {
				t.Fatalf("install: %v", err)
			}
			if got := installedFamilies(t, dir); !slices.Equal(got, testCase.want) {
				t.Errorf("language skills = %v, want %v", got, testCase.want)
			}
			assertFragment(t, "stderr", stderr, testCase.wantNote)
		})
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestRun_ReinstallOnRustPrunesTheLanguageSkillsWeOwn(t *testing.T) {
	testCases := []struct {
		name  string
		files []string
	}{
		{name: "manifest alone", files: []string{rustManifest}},
		{name: "manifest and source", files: []string{rustManifest, "src/main.rs"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, testCase.files)
			first := projectInstall(dir)
			first.languages = []string{"go", "dart", "python", "typescript"}
			if _, _, err := runCommand(t, &first); err != nil {
				t.Fatalf("first install: %v", err)
			}
			own := filepath.Join(dir, ".claude", "skills", "dart-style", "SKILL.md")
			if err := os.WriteFile(own, []byte("mine\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			second := projectInstall(dir)
			if _, _, err := runCommand(t, &second); err != nil {
				t.Fatalf("second install: %v", err)
			}
			for _, id := range []string{"go-style", "py-style", "ts-style"} {
				if exists(t, dir, ".claude", "skills", id, "SKILL.md") {
					t.Errorf("%s survived the reinstall", id)
				}
			}
			if kept, readErr := os.ReadFile(own); readErr != nil || string(kept) != "mine\n" {
				t.Errorf("the dart-style written by the user = %q, %v", kept, readErr)
			}
		})
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestRun_OnlyACompleteDetectionPrunes(t *testing.T) {
	testCases := []struct {
		name     string
		isLocked bool
		isKept   bool
		wantWarn string
	}{
		{name: "the module is gone", wantWarn: "--languages"},
		{name: "the module cannot be read", isLocked: true, isKept: true, wantWarn: "not read"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, []string{"svc/go.mod"})
			first := projectInstall(dir)
			if _, _, err := runCommand(t, &first); err != nil {
				t.Fatalf("first install: %v", err)
			}
			module := filepath.Join(dir, "svc")
			if testCase.isLocked {
				if err := os.Chmod(module, 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(module, 0o700) })
			} else if err := os.RemoveAll(module); err != nil {
				t.Fatal(err)
			}
			second := projectInstall(dir)
			_, stderr, err := runCommand(t, &second)
			if err != nil {
				t.Fatalf("second install: %v", err)
			}
			if got := exists(
				t,
				dir,
				".claude",
				"skills",
				"go-style",
				"SKILL.md",
			); got != testCase.isKept {
				t.Errorf("go-style installed = %v, want %v", got, testCase.isKept)
			}
			assertFragment(t, "stderr", stderr, testCase.wantWarn)
		})
	}
}

func TestResolveLanguages_GlobalBringsEveryLanguageSkill(t *testing.T) {
	t.Parallel()

	idx := subagentIndex(t)
	cfg := installConfig{absBase: t.TempDir(), global: true}
	set, _, err := resolveLanguages(cfg, loadFacts(&Command{}, cfg, io.Discard))
	if err != nil {
		t.Fatalf("resolveLanguages: %v", err)
	}
	ids, _ := selection.Choice{All: true, Languages: set}.Resolve(idx)
	for _, id := range []string{"go-style", "dart-style", "py-style", "ts-style", "commits"} {
		if !slices.Contains(ids, id) {
			t.Errorf("a global install lacks %s", id)
		}
	}
}
