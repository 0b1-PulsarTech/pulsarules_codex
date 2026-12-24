package report

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Status string

const (
	Pass        Status = "pass"
	Fail        Status = "fail"
	Flaky       Status = "flaky"
	Skip        Status = "skip"
	Unavailable Status = "unavailable"
	Untrusted   Status = "untrusted"
)

const (
	verdictFail       = "fail"
	verdictIncomplete = "incomplete"
)

type Meta struct {
	Project   string
	Branch    string
	Target    string
	Range     string
	Base      string
	Head      string
	MemoryCap string
	Scope     string
	Deferred  string
}

const DeferredLabel = "delegated linters left for merge or --scope full: "

type Step struct {
	ID       string
	Kind     string
	Source   string
	Dir      string
	Status   Status
	Exit     int
	Reruns   int
	Duration time.Duration
	Summary  string
	Log      string
	Tail     string
}

type Report struct {
	Meta
	Steps []Step
}

func (rep Report) Verdict() string {
	const verdictPass = "pass"
	verdict := verdictPass
	for _, step := range rep.Steps {
		switch step.Status {
		case Unavailable, Untrusted:
			return verdictIncomplete
		case Fail:
			verdict = verdictFail
		}
	}
	return verdict
}

func (rep Report) ExitCode() int {
	switch rep.Verdict() {
	case verdictIncomplete:
		return 2
	case verdictFail:
		return 1
	}
	return 0
}

func (rep Report) Text() string {
	const statusWidth, idGap = 12, 2
	idWidth := 0
	for _, step := range rep.Steps {
		idWidth = max(idWidth, len(step.ID))
	}
	var out strings.Builder
	for _, step := range rep.Steps {
		fmt.Fprintf(&out, "%-*s%-*s%s  %s\n",
			statusWidth, strings.ToUpper(string(step.Status)),
			idWidth+idGap, step.ID, step.Duration.Round(time.Millisecond), Redact(step.Summary))
		if step.Status == Fail || step.Status == Untrusted || step.Status == Unavailable {
			writeDetail(&out, step)
		}
	}
	if rep.MemoryCap != "" {
		fmt.Fprintf(&out, "memory cap: %s\n", rep.MemoryCap)
	}
	if rep.Scope != "" {
		fmt.Fprintf(&out, "governance scope: %s\n", rep.Scope)
	}
	if rep.Deferred != "" {
		fmt.Fprintf(&out, "%s%s\n", DeferredLabel, rep.Deferred)
	}
	fmt.Fprintf(&out, "verdict: %s\n", rep.Verdict())
	return out.String()
}

func writeDetail(out *strings.Builder, step Step) {
	if step.Log != "" {
		fmt.Fprintf(out, "    log: %s\n", step.Log)
	}
	for line := range strings.SplitSeq(strings.TrimSpace(Redact(step.Tail)), "\n") {
		if line != "" {
			fmt.Fprintf(out, "    | %s\n", line)
		}
	}
}

type jsonStep struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Source     string `json:"source"`
	Dir        string `json:"dir"`
	Status     Status `json:"status"`
	Exit       int    `json:"exit"`
	Reruns     int    `json:"reruns"`
	DurationMS int64  `json:"duration_ms"`
	Summary    string `json:"summary"`
	Log        string `json:"log,omitempty"`
}

type jsonReport struct {
	Version   int        `json:"version"`
	Project   string     `json:"project"`
	Branch    string     `json:"branch"`
	Target    string     `json:"target"`
	Range     string     `json:"range"`
	Base      string     `json:"base"`
	Head      string     `json:"head"`
	MemoryCap string     `json:"memory_cap"`
	Scope     string     `json:"scope,omitempty"`
	Deferred  string     `json:"deferred_linters,omitempty"`
	Steps     []jsonStep `json:"steps"`
	Verdict   string     `json:"verdict"`
}

func (rep Report) JSON() ([]byte, error) {
	const schemaVersion = 1
	steps := make([]jsonStep, 0, len(rep.Steps))
	for _, step := range rep.Steps {
		steps = append(steps, jsonStep{
			ID: step.ID, Kind: step.Kind, Source: step.Source, Dir: step.Dir,
			Status: step.Status, Exit: step.Exit, Reruns: step.Reruns,
			DurationMS: step.Duration.Milliseconds(), Summary: Redact(step.Summary),
			Log: step.Log,
		})
	}
	out, err := json.MarshalIndent(jsonReport{
		Version: schemaVersion, Project: rep.Project, Branch: rep.Branch,
		Target: rep.Target, Range: rep.Range, Base: rep.Base, Head: rep.Head,
		MemoryCap: rep.MemoryCap, Scope: rep.Scope, Deferred: rep.Deferred,
		Steps: steps, Verdict: rep.Verdict(),
	}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode gate report: %w", err)
	}
	return append(out, '\n'), nil
}
