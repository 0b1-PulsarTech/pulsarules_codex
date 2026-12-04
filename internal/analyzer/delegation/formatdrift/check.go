package formatdrift

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

type job struct {
	path    string
	content []byte
	dir     string
	rel     string
	mod     []byte
	// confName is the file mod is staged as; empty means go.mod.
	confName string
}

func checked(work job, commands [][]string, timeout time.Duration) (found []finding.Finding) {
	defer func() {
		if recovered := recover(); recovered != nil {
			reporter := finding.NewReporter(ID, finding.SeverityError, finding.CatProject)
			found = []finding.Finding{
				note(reporter, work.path, "formatter", fmt.Sprintf("panic: %v", recovered)),
			}
		}
	}()
	return checkFile(work, commands, timeout)
}

func checkFile(work job, commands [][]string, timeout time.Duration) []finding.Finding {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	reporter := finding.NewReporter(ID, finding.SeverityError, finding.CatProject)
	copyPath := filepath.Join(work.dir, filepath.FromSlash(work.rel))
	var findings []finding.Finding
	for _, command := range commands {
		if !formats(command, work.path) {
			continue
		}
		if err := stage(work, copyPath); err != nil {
			return append(findings, note(reporter, work.path, command[0], err.Error()))
		}
		isDrifted, err := drifts(ctx, command, copyPath, work)
		switch {
		case err != nil:
			findings = append(findings, note(reporter, work.path, command[0], err.Error()))
		case isDrifted:
			findings = append(findings, reporter.At(
				work.path, 0, filepath.Base(command[0])+" would reformat this file",
				"run the formatter on the file and commit the result",
			))
		}
	}
	return findings
}

func stage(work job, copyPath string) error {
	// A fresh copy per command, so an in-place formatter never feeds the next one.
	if err := os.MkdirAll(filepath.Dir(copyPath), 0o700); err != nil {
		return fmt.Errorf("make copy dir: %w", err)
	}
	if work.mod != nil {
		name := cmp.Or(work.confName, "go.mod")
		if err := os.WriteFile(filepath.Join(work.dir, name), work.mod, 0o600); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
	}
	if err := os.WriteFile(copyPath, work.content, 0o600); err != nil {
		return fmt.Errorf("write copy: %w", err)
	}
	return nil
}

func drifts(ctx context.Context, command []string, copyPath string, work job) (bool, error) {
	const maxOutput = 1 << 20
	result, err := process.Run(ctx, process.Command{
		Name:      command[0],
		Args:      append(command[1:len(command):len(command)], copyPath),
		Dir:       work.dir,
		MaxOutput: maxOutput,
	})
	if err != nil {
		return false, fmt.Errorf("run: %w", err)
	}
	//nolint:gosec // G304: path under our own MkdirTemp directory.
	after, err := os.ReadFile(copyPath)
	if err != nil {
		return false, fmt.Errorf("read copy: %w", err)
	}
	return strings.TrimSpace(result.Stdout) != "" || !bytes.Equal(after, work.content), nil
}

func note(reporter finding.Reporter, path, name, reason string) finding.Finding {
	hit := reporter.At(
		path,
		0,
		fmt.Sprintf("%s failed, so format drift is unchecked: %s", filepath.Base(name), reason),
		"fix the formatter or its input",
	)
	hit.Severity = finding.SeverityInfo
	return hit
}
