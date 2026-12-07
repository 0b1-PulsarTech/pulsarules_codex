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
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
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

func writeTools(out io.Writer, file *projectfile.File, res *projectfacts.Resolver) error {
	var has func(language.ID) bool
	if langs, err := res.Languages(); err == nil {
		has = langs.Has
	}
	var text strings.Builder
	for _, status := range tools.Probe(knownTools(file), exec.LookPath, has) {
		switch {
		case status.NotApplicable:
			fmt.Fprintf(&text, "tool: %s not applicable (no %s files)\n",
				status.Name, languageList(status.Languages))
		case status.Found:
			fmt.Fprintf(&text, "tool: %s found at %s\n", status.Name, status.Path)
		default:
			fmt.Fprintf(&text, "tool: %s missing; analyzers without it: %s\n",
				status.Name, strings.Join(status.Analyzers, ", "))
		}
	}
	if _, err := io.WriteString(out, text.String()); err != nil {
		return fmt.Errorf("write tools: %w", err)
	}
	return nil
}

func languageList(langs []language.ID) string {
	names := make([]string, 0, len(langs))
	for _, lang := range langs {
		names = append(names, string(lang))
	}
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " or " + names[last]
}
