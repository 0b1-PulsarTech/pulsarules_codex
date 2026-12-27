package process

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

var (
	ErrOutputExceeded = errors.New("output limit exceeded")
	ErrCapUnavailable = errors.New("memory cap unavailable")
)

type Result struct {
	Stdout string
	Stderr string
	Cap    CapStatus
}

type Error struct {
	Name   string
	Args   []string
	Stderr string
	Err    error
}

func (execErr *Error) Error() string {
	return fmt.Sprintf(
		"%s %s: %v: %s",
		execErr.Name, strings.Join(execErr.Args, " "), execErr.Err, execErr.Stderr,
	)
}

func (execErr *Error) Unwrap() error { return execErr.Err }

type Command struct {
	Name          string
	Args          []string
	Dir           string
	Timeout       time.Duration
	Env           []string
	DropEnv       []string
	MaxOutput     int
	MemoryMax     int64
	AllowUncapped bool
}

func Run(ctx context.Context, cmd Command) (Result, error) {
	// A zero Timeout leaves the caller's own deadline in control.
	runCtx, cancel := boundedContext(ctx, cmd.Timeout)
	defer cancel()

	prep, err := buildExec(runCtx, cmd)
	if err != nil {
		return Result{Cap: prep.cap}, &Error{Name: cmd.Name, Args: cmd.Args, Err: err}
	}

	stdout := &cappedBuffer{limit: cmd.MaxOutput, onExceed: cancel}
	stderr := &cappedBuffer{limit: cmd.MaxOutput, onExceed: cancel}

	runErr := launch(prep.exec, prep.lim, outputs{stdout: stdout, stderr: stderr})
	// Stdout stays raw for callers to trim; Stderr is pre-trimmed for a readable message.
	result := Result{
		Stdout: stdout.buf.String(), Stderr: strings.TrimSpace(stderr.buf.String()),
		Cap: prep.cap,
	}
	if stdout.exceeded || stderr.exceeded {
		runErr = fmt.Errorf("%d bytes: %w", cmd.MaxOutput, ErrOutputExceeded)
	} else if runErr != nil && runCtx.Err() != nil && !errors.Is(runErr, runCtx.Err()) {
		runErr = fmt.Errorf("%w: %w", runCtx.Err(), runErr)
	}
	if runErr != nil {
		return result, &Error{Name: cmd.Name, Args: cmd.Args, Stderr: result.Stderr, Err: runErr}
	}
	return result, nil
}

func boundedContext(
	ctx context.Context, timeout time.Duration,
) (context.Context, context.CancelFunc) {
	if timeout > 0 {
		return context.WithTimeout(ctx, timeout)
	}
	return context.WithCancel(ctx)
}

type cappedBuffer struct {
	buf      bytes.Buffer
	limit    int
	exceeded bool
	onExceed func()
}

func (capped *cappedBuffer) Write(chunk []byte) (int, error) {
	kept := chunk
	if capped.limit > 0 && len(chunk) > capped.limit-capped.buf.Len() {
		kept = chunk[:capped.limit-capped.buf.Len()]
		if !capped.exceeded {
			capped.exceeded = true
			capped.onExceed()
		}
	}
	// Never fails past the cap: a failed copy would leave the child blocked on the pipe.
	capped.buf.Write(kept)
	return len(chunk), nil
}

type prepared struct {
	exec *exec.Cmd
	lim  limiter
	cap  CapStatus
}

func buildExec(ctx context.Context, cmd Command) (prepared, error) {
	name, args := cmd.Name, cmd.Args
	spec := capSpec{}
	status := CapStatus{}
	if cmd.MemoryMax > 0 {
		status = MemoryCap(cmd.MemoryMax)
		if status.Enforced {
			spec = newCapSpec(cmd.MemoryMax)
			name, args = capArgs(name, args, spec)
		} else if !cmd.AllowUncapped {
			return prepared{cap: status}, fmt.Errorf("%w: %s", ErrCapUnavailable, status.Note)
		}
	}
	// The name and args come from this codebase's own callers (git, golangci-lint,
	// gopls) or from a project's own delegated command list, run without a shell.
	//nolint:gosec // G204: no shell; callers pass fixed subcommands or the project's own list.
	execCmd := exec.CommandContext(ctx, name, args...)
	execCmd.Dir = cmd.Dir
	// Kept as a backstop for a platform whose pipes are not ours.
	execCmd.WaitDelay = ioWaitGrace
	KillGroupOnCancel(execCmd)
	lim := newLimiter(execCmd, spec)
	if len(cmd.Env) > 0 || len(cmd.DropEnv) > 0 {
		// Extra pairs extend the inherited environment instead of replacing it.
		// They extend Environ, read while Env is nil, as os/exec sets the PWD of Dir only then.
		execCmd.Env = append(without(execCmd.Environ(), cmd.DropEnv), cmd.Env...)
	}
	return prepared{exec: execCmd, lim: lim, cap: status}, nil
}

func EnvironWithout(names []string) []string {
	return without(os.Environ(), names)
}

func without(environ, names []string) []string {
	return slices.DeleteFunc(environ, func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return slices.Contains(names, name)
	})
}
