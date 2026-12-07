package facts

import (
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/formatdrift"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/tools"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
)

func knownTools(file *projectfile.File) []tools.Tool {
	known := slices.Concat(golangcilint.Tools(), command.Tools())
	if file == nil {
		return slices.Concat(known, formatdrift.Tools())
	}
	for _, entry := range file.Delegated {
		if len(entry.Run) > 0 {
			known = append(known, tools.Tool{Name: entry.Run[0], Analyzer: entry.ID})
		}
	}
	return slices.Concat(known, formatdrift.Tools())
}

func writeTools(out io.Writer, file *projectfile.File) error {
	var text strings.Builder
	for _, status := range tools.Probe(knownTools(file), exec.LookPath) {
		if status.Found {
			fmt.Fprintf(&text, "tool: %s found at %s\n", status.Name, status.Path)
			continue
		}
		fmt.Fprintf(&text, "tool: %s missing; analyzers without it: %s\n",
			status.Name, strings.Join(status.Analyzers, ", "))
	}
	if _, err := io.WriteString(out, text.String()); err != nil {
		return fmt.Errorf("write tools: %w", err)
	}
	return nil
}
