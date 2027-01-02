package review

import (
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
)

type Findings struct {
	Text   string
	Errors int
	Total  int
	// TimedOut marks a run that gave no result inside its budget, so zero findings mean unknown.
	TimedOut bool
	// Reminders are kept apart from Text: they are said once and count for no threshold.
	Reminders []Reminder
	// News is Text without what isNew says was told before; nil means Text has no parts to drop.
	News func(isTold func(marker.Mark) bool) News
}

type Reminder struct {
	Analyzer, FilePath, Scope    string
	LineNumber                   int
	SignatureStart, SignatureEnd int
	Text, Hint                   string
}

type Set struct {
	Subagent func(dir, projectDir string) Findings
	File     func(dir, file string) Findings
}

func Within(budget time.Duration, run func() Findings) (Findings, bool) {
	done := make(chan Findings, 1)
	// No context reaches the analysis: an expired run is abandoned to die with the process.
	go func() { done <- run() }()
	timer := time.NewTimer(budget)
	defer timer.Stop()
	select {
	case found := <-done:
		return found, true
	case <-timer.C:
		return Findings{TimedOut: true}, false
	}
}
