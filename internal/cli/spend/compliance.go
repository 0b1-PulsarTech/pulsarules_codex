package spend

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/compliance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/transcript"
)

func (cmd *Command) runCompliance(
	out io.Writer, deps Collaborators, project string, since time.Time,
) error {
	base := filepath.Join(deps.claudeDir(), "projects")
	dirs := []string{transcript.Encode(project)}
	if cmd.allProjects {
		entries, err := os.ReadDir(base)
		if err != nil {
			return fmt.Errorf("list projects: %w", err)
		}
		dirs = dirs[:0]
		for _, entry := range entries {
			if entry.IsDir() {
				dirs = append(dirs, entry.Name())
			}
		}
	}
	var merged compliance.Report
	for _, name := range dirs {
		label := filepath.Base(project)
		if cmd.allProjects {
			label = name
		}
		report, err := compliance.Analyze(
			filepath.Join(base, name), label, eventlog.Log{Dir: deps.StateDir}, since,
		)
		if err != nil {
			return fmt.Errorf("compliance of %s: %w", label, err)
		}
		merged.Rows = append(merged.Rows, report.Rows...)
		merged.Unmatched += report.Unmatched
	}
	return compliance.WriteText(out, merged)
}
