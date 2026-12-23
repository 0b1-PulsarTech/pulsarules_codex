package run

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/gotestjson"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

type attempt struct {
	stream process.StreamResult
	err    error
	log    string
}

func (runner *Runner) runExternal(ctx context.Context, step gate.Step) report.Step {
	att := runner.attempt(ctx, step, step.Run, "")
	status := classify(step, att)
	var flaked []string
	reruns := 0
	for status == report.Fail && reruns < runner.opts.Settings.FlakeReruns {
		failed, isRerunnable := rerunnable(step, att)
		if !isRerunnable {
			break
		}
		reruns++
		argv := step.Run
		if step.Decoder == decoderGoTest {
			flaked = failed
			argv = gotestjson.RerunArgs(step.Run, failed)
		}
		att = runner.attempt(ctx, step, argv, ".rerun")
		status = classify(step, att)
	}
	if status == report.Pass && reruns > 0 {
		status = report.Flaky
	}
	return runner.describe(step, att, status, reruns, flaked)
}

func rerunnable(step gate.Step, att attempt) (failed []string, isRerunnable bool) {
	const normalFailure = 1
	code := att.stream.ExitCode
	if isTimeout(att.err) || code < 0 {
		return nil, false
	}
	if step.Decoder != decoderGoTest {
		return nil, true
	}
	failed = decodeLog(att.log).Failed
	return failed, code == normalFailure && len(failed) > 0
}

func (runner *Runner) attempt(
	ctx context.Context, step gate.Step, argv []string, suffix string,
) (att attempt) {
	if runner.memoryMax > 0 && !strings.ContainsRune(argv[0], filepath.Separator) {
		if _, lookErr := exec.LookPath(argv[0]); lookErr != nil {
			att.err = lookErr
			return att
		}
	}
	var logFile *os.File
	if runner.opts.LogDir != "" {
		path := filepath.Join(runner.opts.LogDir, logName(step.ID)+suffix+".log")
		file, err := createLog(path)
		if err != nil {
			att.err = fmt.Errorf("open step log: %w", err)
			return att
		}
		logFile, att.log = file, path
		defer func() {
			if closeErr := logFile.Close(); closeErr != nil && att.err == nil {
				att.err = fmt.Errorf("close step log: %w", closeErr)
			}
		}()
	}
	cmd := process.Command{
		Name: argv[0], Args: argv[1:], Dir: filepath.Join(runner.opts.Project, step.Dir),
		Timeout: step.Timeout, Env: runner.env(ctx, step), MemoryMax: runner.memoryMax,
		AllowUncapped: true,
	}
	const tailBytes = 8 << 10
	sink := process.Sink{TailBytes: tailBytes}
	if logFile != nil {
		sink.Log = logFile
	}
	att.stream, att.err = runner.opts.Stream(ctx, cmd, sink)
	runner.noteCap(att.stream.Cap)
	return att
}

func createLog(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, fmt.Errorf("create log dir: %w", err)
	}
	//nolint:gosec // G304: the path is under the runner's own log directory.
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, fmt.Errorf("create log: %w", err)
	}
	return file, nil
}

func logName(id string) string {
	return strings.Map(func(char rune) rune {
		if char == '/' || char == '\\' || char == ':' {
			return '_'
		}
		return char
	}, id)
}

func isTimeout(err error) bool { return errors.Is(err, context.DeadlineExceeded) }

func classify(step gate.Step, att attempt) report.Status {
	switch {
	case att.err == nil:
		return report.Pass
	case errors.Is(att.err, exec.ErrNotFound):
		return report.Unavailable
	case slices.Contains(step.SkipExits, att.stream.ExitCode):
		return report.Skip
	}
	return report.Fail
}
