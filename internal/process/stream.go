package process

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"
)

type Sink struct {
	Log       io.Writer
	TailBytes int
}

type StreamResult struct {
	Tail     string
	ExitCode int
	Cap      CapStatus
}

type tail struct {
	mu    sync.Mutex
	buf   []byte
	limit int
}

func newTail(limit int) *tail { return &tail{limit: limit} }

func (keep *tail) Write(chunk []byte) (int, error) {
	keep.mu.Lock()
	defer keep.mu.Unlock()
	keep.buf = append(keep.buf, chunk...)
	if over := len(keep.buf) - keep.limit; over > 0 {
		keep.buf = keep.buf[over:]
	}
	return len(chunk), nil
}

func (keep *tail) String() string {
	keep.mu.Lock()
	defer keep.mu.Unlock()
	return string(keep.buf)
}

func Stream(ctx context.Context, cmd Command, sink Sink) (StreamResult, error) {
	runCtx, cancel := boundedContext(ctx, cmd.Timeout)
	defer cancel()

	prep, err := buildExec(runCtx, cmd)
	if err != nil {
		return StreamResult{Cap: prep.cap}, &Error{Name: cmd.Name, Args: cmd.Args, Err: err}
	}
	keep := newTail(sink.TailBytes)
	var out io.Writer = keep
	if sink.Log != nil {
		out = io.MultiWriter(sink.Log, keep)
	}
	// One shared writer for both streams keeps stdout and stderr in arrival order.
	runErr := launch(prep.exec, prep.lim, outputs{stdout: out, stderr: out})
	result := StreamResult{Tail: keep.String(), Cap: prep.cap}
	if runErr == nil {
		return result, nil
	}
	if exitErr, ok := errors.AsType[*exec.ExitError](runErr); ok {
		result.ExitCode = exitErr.ExitCode()
	}
	if runCtx.Err() != nil && !errors.Is(runErr, runCtx.Err()) {
		runErr = fmt.Errorf("%w: %w", runCtx.Err(), runErr)
	}
	return result, &Error{Name: cmd.Name, Args: cmd.Args, Stderr: result.Tail, Err: runErr}
}
