package integrate

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func git(ctx context.Context, dir, verb string, args ...string) (string, error) {
	out, err := vcs.RunGit(ctx, 0, dir, append([]string{verb}, args...)...)
	if err != nil {
		return "", fmt.Errorf("git %s: %w", verb, withStderr(err))
	}
	return out, nil
}

func withStderr(err error) error {
	execErr, ok := errors.AsType[*process.Error](err)
	if !ok {
		return err
	}
	text := strings.TrimSpace(execErr.Stderr)
	if text == "" {
		return execErr.Err
	}
	return fmt.Errorf("%w: %s", execErr.Err, text)
}
