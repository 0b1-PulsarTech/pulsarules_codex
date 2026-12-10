package asynccheck

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func Spawn(exe string, job Job) error {
	body, err := job.Encode()
	if err != nil {
		return err
	}
	child := exec.CommandContext(
		context.Background(),
		exe,
		"hook",
		Mode,
	) //nolint:gosec // exe is this binary.
	child.Env = append(os.Environ(), EnvJob+"="+string(body),
		"PULSARULES_PROJECT_DIR="+job.ProjectDir)
	process.Detach(child)
	if err = child.Start(); err != nil {
		return fmt.Errorf("start async check: %w", err)
	}
	// The child outlives this hook process, so nothing waits for it.
	return child.Process.Release() //nolint:wrapcheck // os reports its own cause.
}
