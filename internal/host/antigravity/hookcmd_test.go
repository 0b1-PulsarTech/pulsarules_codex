package antigravity

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/hookset"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/selfbin"
)

func writeExecutable(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(body), 0o700); err != nil { //nolint:gosec // test.
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestHookCommand_GlobalDefersOnlyToARunnableProjectHook(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		hasProject bool
		hasBin     bool
		want       string
	}{
		{name: "script and binary", hasProject: true, hasBin: true, want: ""},
		{name: "script without binary", hasProject: true, want: "global\n"},
		{name: "no project hook", want: "global\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			home, project := t.TempDir(), t.TempDir()
			scope := Scope{Base: home, Global: true}
			scriptName := filepath.Join(hookset.HooksSubdir, hookset.ScriptName)
			writeExecutable(t, filepath.Join(scope.Root(), scriptName), "echo global\n")
			if testCase.hasProject {
				writeExecutable(t, filepath.Join(project, ProjectDir, scriptName), "echo project\n")
			}
			if testCase.hasBin {
				binPath := filepath.Join(project, ProjectDir, hookset.BinSubdir, selfbin.Name)
				writeExecutable(t, binPath, "")
			}
			cmd := exec.CommandContext( //nolint:gosec // test.
				t.Context(), "sh", "-c", scope.hookCommand("stop"),
			)
			cmd.Dir, cmd.Env = project, []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
			got, err := cmd.Output()
			if err != nil {
				t.Fatalf("run hook command: %v", err)
			}
			if string(got) != testCase.want {
				t.Errorf("output = %q, want %q", got, testCase.want)
			}
		})
	}
}
