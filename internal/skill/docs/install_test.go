package docs

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk/disktest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

func TestInstallWorkflows(t *testing.T) {
	t.Parallel()

	idx, rnd := loadFixture(t)
	dest := t.TempDir()

	result, err := InstallWorkflows(
		idx,
		rnd,
		dest,
		InstallRequest{IDs: []string{"refactoring", "ghost-wf"}},
	)
	if err != nil {
		t.Fatalf("InstallWorkflows: %v", err)
	}
	if len(result.BackedUp) != 0 {
		t.Errorf("backedUp = %v, want none (fresh dest)", result.BackedUp)
	}
	if len(result.Installed) != 1 || result.Installed[0] != "refactoring" {
		t.Errorf("installed = %v, want [refactoring]", result.Installed)
	}
	if len(result.Skipped) != 1 || result.Skipped[0] != "ghost-wf" {
		t.Errorf("skipped = %v, want [ghost-wf]", result.Skipped)
	}
	if _, err = os.Stat(filepath.Join(dest, "refactoring", "WORKFLOW.md")); err != nil {
		t.Errorf("WORKFLOW.md not written: %v", err)
	}
	giContent, readErr := os.ReadFile(filepath.Join(dest, "refactoring", ".gitignore"))
	if readErr != nil {
		t.Fatalf("read workflow .gitignore: %v", readErr)
	}
	if want := "# " + ownedfile.Marker + "\nWORKFLOW.md\n.gitignore\n"; string(
		giContent,
	) != want {
		t.Errorf("workflow .gitignore content = %q, want %q", string(giContent), want)
	}
}

func TestInstall_RouterAndUnknown(t *testing.T) {
	t.Parallel()

	idx, rnd := loadFixture(t)
	dest := t.TempDir()

	result, err := Install(
		idx,
		rnd,
		dest,
		InstallRequest{IDs: []string{"project-router", "ghost"}},
	)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	assertIDs(t, "backedUp", result.BackedUp)
	assertIDs(t, "installed", result.Installed, "project-router")
	assertIDs(t, "skipped", result.Skipped, "ghost")
	assertPresent(t, filepath.Join(dest, "project-router", "SKILL.md"))
	disktest.AssertContent(
		t,
		filepath.Join(dest, "project-router", ".gitignore"),
		"# "+ownedfile.Marker+"\nSKILL.md\n.gitignore\n",
	)
	disktest.AssertMissing(t, filepath.Join(dest, "ghost"))
}

func TestInstallDocs_RenderFailureLeavesPriorFiles(t *testing.T) {
	t.Parallel()

	dest := t.TempDir()
	wantErr := errors.New("boom")
	render := func(id string) (string, bool, error) {
		if id == "broken" {
			return "", true, wantErr
		}
		return "body for " + id, true, nil
	}

	result, err := installDocs(
		dest,
		"SKILL.md",
		InstallRequest{IDs: []string{"good", "broken", "unreached"}},
		render,
	)
	if !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}
	if len(result.Skipped) != 0 {
		t.Errorf("skipped = %v, want none", result.Skipped)
	}
	if len(result.Installed) != 1 || result.Installed[0] != "good" {
		t.Errorf("installed = %v, want [good]", result.Installed)
	}
	if _, statErr := os.Stat(filepath.Join(dest, "good", "SKILL.md")); statErr != nil {
		t.Errorf("expected good/SKILL.md to remain after a later failure, stat err = %v", statErr)
	}
	if _, statErr := os.Stat(filepath.Join(dest, "broken")); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("broken must not have written a partial dir, stat err = %v", statErr)
	}
	if _, statErr := os.Stat(
		filepath.Join(dest, "unreached"),
	); !errors.Is(
		statErr,
		fs.ErrNotExist,
	) {
		t.Errorf("unreached must never be processed, stat err = %v", statErr)
	}
}

func TestInstallDocs_WriteFailure(t *testing.T) {
	t.Parallel()

	dest := t.TempDir()
	blocked := filepath.Join(dest, "blocked")
	if err := os.WriteFile(blocked, []byte("x"), 0o600); err != nil {
		t.Fatalf("seed blocker: %v", err)
	}
	render := func(id string) (string, bool, error) {
		return "body for " + id, true, nil
	}

	result, err := installDocs(
		dest,
		"SKILL.md",
		InstallRequest{IDs: []string{"good", "blocked"}},
		render,
	)
	if err == nil {
		t.Fatal("installDocs: expected an error from the blocked destination")
	}
	if len(result.Skipped) != 0 {
		t.Errorf("skipped = %v, want none (a write error is not an unknown id)", result.Skipped)
	}
	if len(result.Installed) != 1 || result.Installed[0] != "good" {
		t.Errorf("installed = %v, want [good]", result.Installed)
	}
	if _, statErr := os.Stat(filepath.Join(dest, "good", "SKILL.md")); statErr != nil {
		t.Errorf("expected good/SKILL.md to remain after a later failure, stat err = %v", statErr)
	}
}

func TestInstall_WriteFailureLeavesPriorFiles(t *testing.T) {
	t.Parallel()

	idx, rnd := loadFixture(t)
	dest := t.TempDir()
	blocked := filepath.Join(dest, "code-minimalism")
	if err := os.WriteFile(blocked, []byte("x"), 0o600); err != nil {
		t.Fatalf("seed blocker: %v", err)
	}

	result, err := Install(
		idx,
		rnd,
		dest,
		InstallRequest{IDs: []string{"project-router", "code-minimalism"}},
	)
	if err == nil {
		t.Fatal("Install: expected an error from the blocked destination")
	}
	if len(result.Skipped) != 0 {
		t.Errorf("skipped = %v, want none", result.Skipped)
	}
	if len(result.Installed) != 1 || result.Installed[0] != "project-router" {
		t.Errorf("installed = %v, want [project-router]", result.Installed)
	}
	if _, statErr := os.Stat(filepath.Join(dest, "project-router", "SKILL.md")); statErr != nil {
		t.Errorf(
			"expected project-router/SKILL.md to remain after a later failure, stat err = %v",
			statErr,
		)
	}
}

func TestInstallWorkflows_WriteFailure(t *testing.T) {
	t.Parallel()

	idx, rnd := loadFixture(t)
	dest := t.TempDir()
	blocked := filepath.Join(dest, "refactoring")
	if err := os.WriteFile(blocked, []byte("x"), 0o600); err != nil {
		t.Fatalf("seed blocker: %v", err)
	}

	result, err := InstallWorkflows(
		idx,
		rnd,
		dest,
		InstallRequest{IDs: []string{"code-review", "refactoring"}},
	)
	if err == nil {
		t.Fatal("InstallWorkflows: expected an error from the blocked destination")
	}
	if len(result.Skipped) != 0 {
		t.Errorf("skipped = %v, want none", result.Skipped)
	}
	if len(result.Installed) != 1 || result.Installed[0] != "code-review" {
		t.Errorf("installed = %v, want [code-review]", result.Installed)
	}
	if _, statErr := os.Stat(filepath.Join(dest, "code-review", "WORKFLOW.md")); statErr != nil {
		t.Errorf(
			"expected code-review/WORKFLOW.md to remain after a later failure, stat err = %v",
			statErr,
		)
	}
}

func TestInstallDocs_WriteFailureBackups(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("root bypasses directory permissions")
	}
	dest := t.TempDir()
	idDir := filepath.Join(dest, "security")
	docName := filepath.Join("nested", "SKILL.md")
	docPath := filepath.Join(idDir, docName)
	seedFile(t, docPath, "# my own security notes\n")
	if err := os.Chmod(idDir, 0o500); err != nil {
		t.Fatalf("lock id dir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(idDir, 0o750) })
	render := func(_ string) (string, bool, error) { return "body", true, nil }

	result, err := installDocs(dest, docName, InstallRequest{IDs: []string{"security"}}, render)
	if err == nil {
		t.Fatal("installDocs: expected a write error from the read-only id dir")
	}
	wantBackup := ownedfile.BackupMessage(docPath, docPath+ownedfile.BackupSuffix)
	assertIDs(t, "backedUp", result.BackedUp, wantBackup)
	assertIDs(t, "installed", result.Installed)
}

func TestInstall_RouterFilter(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		routerFilter []string
		wantListed   bool
	}{
		{name: "no filter lists every skill", wantListed: true},
		{name: "filter drops uninstalled skills", routerFilter: []string{"go-style"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			idx, rnd := loadFixture(t)
			dest := t.TempDir()
			request := InstallRequest{
				IDs:          []string{"project-router"},
				RouterFilter: testCase.routerFilter,
			}
			if _, err := Install(idx, rnd, dest, request); err != nil {
				t.Fatalf("Install: %v", err)
			}
			body, err := os.ReadFile(filepath.Join(dest, "project-router", "SKILL.md"))
			if err != nil {
				t.Fatalf("read router: %v", err)
			}
			listed := strings.Contains(string(body), "database-persistence")
			if listed != testCase.wantListed {
				t.Errorf("lists database-persistence = %v, want %v", listed, testCase.wantListed)
			}
		})
	}
}

func TestInstall_ReportsOwnedSkillsOutsideTheSelection(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		second  []string
		foreign bool
		keep    []string
		want    []string
	}{
		{"same selection leaves nothing stale", []string{"project-router"}, false, nil, nil},
		{"an earlier skill left behind", []string{"ghost"}, false, nil, []string{"project-router"}},
		{
			"a user's own directory is not ours",
			[]string{"ghost"},
			true,
			nil,
			[]string{"project-router"},
		},
		{
			"a kept skill is not stale",
			[]string{"ghost"},
			false,
			[]string{"project-router"},
			nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			idx, rnd := loadFixture(t)
			dest := t.TempDir()
			if _, err := Install(
				idx,
				rnd,
				dest,
				InstallRequest{IDs: []string{"project-router"}},
			); err != nil {
				t.Fatalf("first Install: %v", err)
			}
			if testCase.foreign {
				mine := filepath.Join(dest, "mine")
				if err := os.MkdirAll(mine, 0o755); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
				if err := os.WriteFile(
					filepath.Join(mine, "SKILL.md"),
					[]byte("mine"),
					0o600,
				); err != nil {
					t.Fatalf("write: %v", err)
				}
			}

			result, err := Install(
				idx,
				rnd,
				dest,
				InstallRequest{IDs: testCase.second, Keep: testCase.keep},
			)
			if err != nil {
				t.Fatalf("second Install: %v", err)
			}
			assertIDs(t, "stale", result.Stale, testCase.want...)
		})
	}
}
