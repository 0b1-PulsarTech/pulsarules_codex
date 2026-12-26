package overlay

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk/disktest"
)

func mkdir(tb testing.TB, dir string) {
	tb.Helper()

	if err := os.MkdirAll(dir, 0o755); err != nil {
		tb.Fatalf("mkdir %s: %v", dir, err)
	}
}

func TestResolve(t *testing.T) {
	t.Parallel()

	configDir := disktest.PhysicalTempDir(t)
	project := t.TempDir()
	named := filepath.Join(configDir, "pulsarules", "overlays", "demo")
	mkdir(t, named)
	outside := disktest.PhysicalTempDir(t)
	inside := filepath.Join(project, "overlay")
	mkdir(t, inside)

	testCases := []struct {
		name    string
		spec    string
		want    string
		wantErr string
	}{
		{"name under the overlays dir", "demo", named, ""},
		{"absolute dir outside the project", outside, outside, ""},
		{
			"missing name names the searched path", "nope",
			"", filepath.Join(configDir, "pulsarules", "overlays", "nope"),
		},
		{"dir inside the project is refused", inside, "", "inside the project"},
		{"project root itself is refused", project, "", "inside the project"},
		{"relative dir is refused", "sub/dir", "", "absolute"},
		{"dot-dot name is refused", "..", "", "absolute"},
		{"empty spec is refused", "", "", "empty"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := Resolve(testCase.spec, configDir, project)
			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			if got != testCase.want {
				t.Errorf("dir = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestResolve_NoConfigDir(t *testing.T) {
	t.Parallel()

	if _, err := Resolve("demo", "", t.TempDir()); err == nil {
		t.Fatal("expected an error when there is no user config dir")
	}
}

func TestResolve_NoProjectRootSkipsTheInsideCheck(t *testing.T) {
	t.Parallel()

	dir := disktest.PhysicalTempDir(t)
	got, err := Resolve(dir, t.TempDir(), "")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got != dir {
		t.Errorf("dir = %q, want %q", got, dir)
	}
}

func TestResolve_NamedSymlinkIsResolvedAndChecked(t *testing.T) {
	t.Parallel()

	configDir, project, outside := t.TempDir(), t.TempDir(), disktest.PhysicalTempDir(t)
	inside := filepath.Join(project, "overlay")
	mkdir(t, inside)
	overlays := filepath.Join(configDir, "pulsarules", "overlays")
	mkdir(t, overlays)
	for name, target := range map[string]string{"in": inside, "out": outside} {
		if err := os.Symlink(target, filepath.Join(overlays, name)); err != nil {
			t.Fatalf("symlink: %v", err)
		}
	}

	testCases := []struct {
		name    string
		spec    string
		want    string
		wantErr string
	}{
		{"link into the project is refused", "in", "", "inside the project"},
		{"link outside resolves to its target", "out", outside, ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := Resolve(testCase.spec, configDir, project)
			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil || got != testCase.want {
				t.Fatalf("Resolve = %q, %v, want %q", got, err, testCase.want)
			}
		})
	}
}
