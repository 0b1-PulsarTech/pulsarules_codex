package review

import "time"

type Findings struct {
	Text   string
	Errors int
	Total  int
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
		return Findings{}, false
	}
}
