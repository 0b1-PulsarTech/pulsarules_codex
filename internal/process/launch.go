package process

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

const ioWaitGrace = 5 * time.Second

type outputs struct {
	stdout io.Writer
	stderr io.Writer
}

type feed struct {
	children []*os.File
	readers  []*os.File
	copies   sync.WaitGroup
}

func (pipes *feed) open(dest io.Writer) (*os.File, error) {
	reader, writer, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("open pipe: %w", err)
	}
	pipes.children = append(pipes.children, writer)
	pipes.readers = append(pipes.readers, reader)
	pipes.copies.Go(func() { _, _ = io.Copy(dest, reader) })
	return writer, nil
}

func (pipes *feed) closeChildEnds() {
	for _, child := range pipes.children {
		_ = child.Close()
	}
	pipes.children = nil
}

func (pipes *feed) drain() {
	pipes.closeChildEnds()
	done := make(chan struct{})
	go func() {
		pipes.copies.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(ioWaitGrace):
		for _, reader := range pipes.readers {
			_ = reader.Close()
		}
		<-done
	}
	for _, reader := range pipes.readers {
		_ = reader.Close()
	}
}

func (pipes *feed) wire(execCmd *exec.Cmd, outs outputs) error {
	stdout, err := pipes.open(outs.stdout)
	if err != nil {
		return err
	}
	execCmd.Stdout, execCmd.Stderr = stdout, stdout
	if outs.stderr != outs.stdout {
		if execCmd.Stderr, err = pipes.open(outs.stderr); err != nil {
			return err
		}
	}
	return nil
}

func launch(execCmd *exec.Cmd, lim limiter, outs outputs) error {
	pipes := &feed{}
	defer pipes.drain()
	if err := pipes.wire(execCmd, outs); err != nil {
		lim.release()
		return err
	}
	runErr := start(execCmd, lim)
	// The pipes are our own files, so Wait returns at the leader's exit: the tree is
	// swept before a surviving child can hold anything open.
	killTree(execCmd)
	lim.release()
	return runErr
}

func OnPath(binary string) bool {
	_, err := exec.LookPath(binary)
	return err == nil
}

func start(execCmd *exec.Cmd, lim limiter) error {
	if err := execCmd.Start(); err != nil {
		return err //nolint:wrapcheck // Run and Stream wrap it in *Error.
	}
	if attachErr := lim.attach(execCmd.Process); attachErr != nil {
		_ = execCmd.Process.Kill()
		_ = execCmd.Wait()
		return fmt.Errorf("limit process: %w", attachErr)
	}
	return execCmd.Wait() //nolint:wrapcheck // Run and Stream wrap it in *Error.
}
