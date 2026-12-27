package report

import (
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

type StageNote struct {
	Stage       string `json:"stage,omitempty"`
	StageOrigin string `json:"stage_origin,omitempty"`
	StageArgs   string `json:"stage_args,omitempty"`
	StageLacks  string `json:"stage_lacks,omitempty"`
}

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
	StageNote
}

const (
	DeferredLabel   = "delegated linters left for merge or --scope full: "
	StageArgsLabel  = "stage adds: "
	StageLacksLabel = "stage lacks, step replaced by the repo: "
)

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
	// Reminders are findings that decide nothing, so they show whatever the status.
	Reminders string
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
		writeQuoted(&out, step.Reminders)
	}
	if rep.MemoryCap != "" {
		fmt.Fprintf(&out, "memory cap: %s\n", rep.MemoryCap)
	}
	if rep.Scope != "" {
		fmt.Fprintf(&out, "governance scope: %s\n", rep.Scope)
	}
	if rep.Stage != "" {
		fmt.Fprintf(&out, "stage: %s (%s)\n", rep.Stage, rep.StageOrigin)
	}
	if rep.StageArgs != "" {
		fmt.Fprintf(&out, "%s%s\n", StageArgsLabel, rep.StageArgs)
	}
	if rep.StageLacks != "" {
		fmt.Fprintf(&out, "%s%s\n", StageLacksLabel, rep.StageLacks)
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
	writeQuoted(out, step.Tail)
}

func writeQuoted(out *strings.Builder, text string) {
	for line := range strings.SplitSeq(strings.TrimSpace(Redact(text)), "\n") {
		if line != "" {
			fmt.Fprintf(out, "    | %s\n", line)
		}
	}
}
