package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/bootstrap"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
)

func (call Invocation) Run(svc bootstrap.Services) error {
	return call.runner.run(svc, call.args)
}

func (call Invocation) HandleBootstrapErr(err error) int {
	if call.bootstrapFailed != nil {
		return call.bootstrapFailed(os.Stderr, err)
	}
	ReportError(os.Stderr, err)
	return 1
}

func ReportError(out io.Writer, err error) {
	_, _ = fmt.Fprintln(out, "pulsarules_cli:", printable.Line(err.Error()))
}

func (call Invocation) BootstrapOptions() bootstrap.Options {
	// The bootstrap package never imports cli, so the translation lives here.
	projectDir := "."
	if anchored, ok := call.runner.command.(anchored); ok {
		projectDir = anchored.ProjectDir()
	}
	return bootstrap.Options{
		Root:          call.root,
		ProjectDir:    projectDir,
		LogLevel:      call.logLevel,
		LogPath:       call.env.LogPath,
		UserConfigDir: call.env.UserConfigDir,
	}
}

func (call Invocation) RunFast(stdin io.Reader) bool {
	if call.Name != "hook" || len(call.args) == 0 || call.args[0] != "tool-calls" {
		return false
	}
	payload, _ := io.ReadAll(stdin)
	if !hook.BumpToolCalls(payload) {
		return true
	}
	if target, ok := call.runner.command.(interface{ Replay(io.Reader) }); ok {
		target.Replay(bytes.NewReader(payload))
	}
	return false
}

func (call Invocation) IsStandalone() bool {
	// A command a git hook starts must not pay for loading the knowledge base.
	_, isStandalone := call.runner.command.(interface{ Standalone() })
	return isStandalone
}
