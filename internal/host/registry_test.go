package host

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRegistryHas(t *testing.T) {
	t.Parallel()
	reg := NewRegistry()

	testCases := []struct {
		name    string
		target  string
		wantHas bool
	}{
		{"claude registered", "claude", true},
		{"opencode registered", "opencode", true},
		{"agents registered", "agents", true},
		{"cursor registered", "cursor", true},
		{"antigravity registered", "antigravity", true},
		{"unknown not registered", "bogus", false},
		{"empty not registered", "", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := reg.Has(testCase.target); got != testCase.wantHas {
				t.Fatalf("Has(%q) = %v, want %v", testCase.target, got, testCase.wantHas)
			}
		})
	}
}

func TestRegistryNames(t *testing.T) {
	t.Parallel()
	want := []string{"agents", "antigravity", "claude", "codex", "cursor", "opencode"}
	if got := NewRegistry().Names(); !slices.Equal(got, want) {
		t.Fatalf("Names() = %v, want %v", got, want)
	}
}

func TestRegistryInstall(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		target   string
		wantErr  bool
		wantFile string
	}{
		{
			"claude dispatch",
			"claude",
			false,
			filepath.Join(".claude", "skills", "go-style", "SKILL.md"),
		},
		{"opencode dispatch", "opencode", false, "opencode.json"},
		{"agents dispatch", "agents", false, "AGENTS.md"},
		{
			"cursor dispatch",
			"cursor",
			false,
			filepath.Join(".cursor", "rules", "go-style.mdc"),
		},
		{
			"antigravity dispatch",
			"antigravity",
			false,
			filepath.Join(".agents", "skills", "go-style", "SKILL.md"),
		},
		{"unknown target errors", "bogus", true, ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			base := t.TempDir()
			ctx := newTestContext(t, base, []string{"go-style"})

			_, err := NewRegistry().Install(testCase.target, ctx)
			if testCase.wantErr {
				if err == nil {
					t.Fatalf("expected error for target %q", testCase.target)
				}
				return
			}
			if err != nil {
				t.Fatalf("Install(%q): %v", testCase.target, err)
			}
			if _, statErr := os.Stat(filepath.Join(base, testCase.wantFile)); statErr != nil {
				t.Fatalf(
					"target %q did not write %q: %v",
					testCase.target,
					testCase.wantFile,
					statErr,
				)
			}
		})
	}
}

func TestRegistryUninstall(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		target  string
		wantErr bool
	}{
		{"claude dispatch", "claude", false},
		{"opencode dispatch", "opencode", false},
		{"agents dispatch", "agents", false},
		{"cursor dispatch", "cursor", false},
		{"unknown target errors", "bogus", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			uctx := UninstallContext{
				Base:          t.TempDir(),
				SettingsFiles: []string{"settings.json"},
			}
			_, err := NewRegistry().Uninstall(testCase.target, uctx)
			if testCase.wantErr {
				if err == nil {
					t.Fatalf("expected error for target %q", testCase.target)
				}
				return
			}
			if err != nil {
				t.Fatalf("Uninstall(%q): %v", testCase.target, err)
			}
		})
	}
}

func TestRegistryDetectTargets(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		dirs  []string
		files []string
		want  []string
	}{
		{
			name: "both layouts present",
			dirs: []string{".claude", ".opencode"},
			want: []string{"claude", "opencode"},
		},
		{
			name: "only claude",
			dirs: []string{".claude"},
			want: []string{"claude"},
		},
		{
			name:  "opencode.json without .opencode dir",
			files: []string{"opencode.json"},
			want:  []string{"opencode"},
		},
		{
			name:  "root AGENTS.md only",
			files: []string{"AGENTS.md"},
			want:  []string{"agents"},
		},
		{
			name:  "AGENTS.md written alongside opencode dir",
			dirs:  []string{".opencode"},
			files: []string{"AGENTS.md"},
			want:  []string{"opencode"},
		},
		{
			name:  "codex dir with AGENTS.md",
			dirs:  []string{".codex"},
			files: []string{"AGENTS.md"},
			want:  []string{"codex"},
		},
		{
			name: "cursor rules only",
			dirs: []string{filepath.Join(".cursor", "rules")},
			want: []string{"cursor"},
		},
		{
			name: "untouched project",
			want: nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			base := t.TempDir()
			for _, dir := range testCase.dirs {
				if err := os.MkdirAll(filepath.Join(base, dir), 0o750); err != nil {
					t.Fatalf("mkdir %q: %v", dir, err)
				}
			}
			for _, file := range testCase.files {
				if err := os.WriteFile(
					filepath.Join(base, file), []byte("{}"), 0o600,
				); err != nil {
					t.Fatalf("seed %q: %v", file, err)
				}
			}
			if got := NewRegistry().DetectTargets(base); !slices.Equal(got, testCase.want) {
				t.Errorf("DetectTargets(%q) = %v, want %v", base, got, testCase.want)
			}
		})
	}
}

func TestRegistry_Check(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		targets []string
		wantErr string
	}{
		{name: "none", targets: nil},
		{name: "known", targets: []string{"claude", "cursor"}},
		{
			name:    "unknown rejected",
			targets: []string{"claude", "vim"},
			wantErr: `invalid --target "vim"`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := NewRegistry().Check(testCase.targets)
			if testCase.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("err = %v, want containing %q", err, testCase.wantErr)
			}
		})
	}
}

func TestRegistryCheckGlobal(t *testing.T) {
	t.Parallel()
	reg := NewRegistry()

	testCases := []struct {
		name    string
		targets []string
		wantErr string
	}{
		{name: "claude has a global layout", targets: []string{"claude"}},
		{name: "codex has a global layout", targets: []string{"codex"}},
		{name: "none given", targets: nil},
		{
			name:    "opencode",
			targets: []string{"opencode"},
			wantErr: `target "opencode": supports only --project`,
		},
		{
			name:    "agents",
			targets: []string{"agents"},
			wantErr: `target "agents": supports only --project`,
		},
		{
			name:    "cursor",
			targets: []string{"cursor"},
			wantErr: `target "cursor": supports only --project`,
		},
		{
			name:    "one project-only target among good ones",
			targets: []string{"claude", "cursor"},
			wantErr: `target "cursor": supports only --project`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := reg.CheckGlobal(testCase.targets)
			if testCase.wantErr == "" {
				if err != nil {
					t.Fatalf("CheckGlobal = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, ErrProjectOnly) || err.Error() != testCase.wantErr {
				t.Errorf("CheckGlobal = %v, want %q wrapping ErrProjectOnly", err, testCase.wantErr)
			}
		})
	}
}

func TestRegistryInstall_GlobalRefusesProjectOnlyTargets(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"opencode", "agents", "cursor"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			home := t.TempDir()
			ctx := newTestContext(t, home, []string{"go-style"})
			ctx.Global = true
			_, err := NewRegistry().Install(name, ctx)
			if !errors.Is(err, ErrProjectOnly) {
				t.Fatalf("Install = %v, want ErrProjectOnly", err)
			}
			entries, readErr := os.ReadDir(home)
			if readErr != nil || len(entries) != 0 {
				t.Errorf("home = %v, %v, want it untouched", entries, readErr)
			}
		})
	}
}
