package gitrun

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

type Call struct {
	Dir     string
	Index   string
	Timeout time.Duration
	Args    []string
}

func (call Call) Run(ctx context.Context) (string, error) {
	// Shell out to git: callers must match git's own status, rename and listing output.
	result, err := process.Run(ctx, process.Command{
		Name:    "git",
		Args:    append([]string{"-C", call.Dir}, call.Args...),
		Timeout: call.Timeout,
		Env:     call.pinned(),
		DropEnv: selectors(),
	})
	if err != nil {
		return "", fmt.Errorf("run git: %w", err)
	}
	return strings.TrimRight(result.Stdout, "\n"), nil
}

func (call Call) Environ() []string {
	return append(process.EnvironWithout(selectors()), call.pinned()...)
}

func (call Call) pinned() []string {
	env := []string{
		// Git translates diagnostics per locale, and callers match the C wording.
		"LC_ALL=C",
		// A replace ref must not hide what a push would publish.
		"GIT_NO_REPLACE_OBJECTS=1",
	}
	env = append(env, inheritedRepository(call.Dir)...)
	if call.Index != "" {
		env = append(env, indexVariable+"="+call.Index)
	}
	return env
}
