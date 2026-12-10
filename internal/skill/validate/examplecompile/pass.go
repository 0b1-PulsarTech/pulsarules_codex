package examplecompile

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

type shape struct {
	dir    string
	prefix string
	suffix string
}

type hit struct {
	index int
	item  command.Diagnostic
}

func (opts Options) pass(tool spec, form shape, examples []Example) ([]hit, string) {
	const toolTimeout = 5 * time.Minute

	dir := filepath.Join(opts.Scratch, form.dir)
	if err := writeFiles(dir, tool, form, examples); err != nil {
		return nil, fmt.Sprintf("%s examples: %v", tool.lang, err)
	}
	cmd := process.Command{Name: tool.tool, Args: tool.args, Dir: dir, Timeout: toolTimeout}
	if tool.env != nil {
		cmd.Env = tool.env(dir)
	}
	result, err := opts.Run(cmd)
	outcome, _ := command.Classify(err, command.ReportingExits(tool.format))
	if outcome != command.Completed && outcome != command.Reported {
		return nil, fmt.Sprintf("%s failed: %v: %s", tool.tool, err, result.Stderr)
	}
	found, err := command.DecodeOutput(tool.format, []byte(result.Stdout))
	if err != nil {
		return nil, fmt.Sprintf("%s output: %v", tool.tool, err)
	}
	hits := make([]hit, 0, len(found))
	for _, item := range found {
		if !tool.skips(item.Code) {
			hits = append(
				hits,
				hit{index: exampleIndex(tool, filepath.Base(item.File)), item: item},
			)
		}
	}
	return hits, ""
}

func writeFiles(dir string, tool spec, form shape, examples []Example) error {
	if err := os.MkdirAll(dir, disk.ModeDirPrivate); err != nil {
		return fmt.Errorf("create scratch dir: %w", err)
	}
	for name, content := range tool.support {
		if err := os.WriteFile(
			filepath.Join(dir, name),
			[]byte(content),
			disk.ModeFilePrivate,
		); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
	}
	for index, example := range examples {
		path := filepath.Join(dir, tool.fileName(index+1))
		text := form.prefix + example.Text + form.suffix
		if err := os.WriteFile(path, []byte(text), disk.ModeFilePrivate); err != nil {
			return fmt.Errorf("write example: %w", err)
		}
	}
	return nil
}

func exampleIndex(tool spec, base string) int {
	digits, found := strings.CutPrefix(base, "ex_")
	digits, trimmed := strings.CutSuffix(digits, tool.ext)
	number, err := strconv.Atoi(digits)
	if !found || !trimmed || err != nil || number < 1 {
		return -1
	}
	return number - 1
}
