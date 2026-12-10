package skillgate

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/asynccheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
)

const (
	namingReport = "\nGovernance checks:\n  [warning] naming: 1 finding(s)\n    a.go:1 x\n"
)

func smallEdit(file string) Call {
	return Call{Session: "s1", Tool: "Edit", ProjectDir: "/repo", FilePath: file, Content: "x\n"}
}

func TestGate_ObserveEscalatesFromTheLog(t *testing.T) {
	t.Parallel()

	edits := 3
	named := review.Findings{Text: namingReport, Total: 1}
	const otherNaming = "\nGovernance checks:\n  [warning] naming: 1 finding(s)\n    a.go:2 y\n"
	another := review.Findings{Text: otherNaming, Total: 1}
	const sizeReport = "\nGovernance checks:\n  [warning] file-size: 1 finding(s)\n    a.go is long\n"
	sized := review.Findings{Text: sizeReport, Total: 1}
	clean := review.Findings{}
	testCases := []struct {
		name      string
		config    hookcfg.SkillGate
		observed  []review.Findings
		wantQuote string
	}{
		{
			name:      "two new findings of the same rule",
			observed:  []review.Findings{named, another},
			wantQuote: "naming",
		},
		{
			name:     "the same finding reported twice stays quiet",
			observed: []review.Findings{named, named},
		},
		{
			name:     "two different rules stay quiet",
			observed: []review.Findings{named, sized},
		},
		{
			name:      "enough edits after one finding",
			config:    hookcfg.SkillGate{Edits: &edits},
			observed:  []review.Findings{named, clean, clean},
			wantQuote: "naming",
		},
		{
			name:     "enough clean edits never escalate",
			config:   hookcfg.SkillGate{Edits: &edits},
			observed: []review.Findings{clean, clean, clean, clean},
		},
		{
			name:     "one edit below the count stays quiet",
			config:   hookcfg.SkillGate{Edits: &edits},
			observed: []review.Findings{named, clean},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			gate := embeddedGate(t)
			gate.Config = testCase.config
			for _, found := range testCase.observed {
				if err := gate.Observe(smallEdit("/repo/pkg/a.go"), found); err != nil {
					t.Fatalf("Observe() error = %v", err)
				}
			}
			need, _ := gate.Needed(editCall("/repo/pkg/b.go"))
			if (testCase.wantQuote == "") != (need.Skill == "") ||
				!strings.Contains(need.Reason, testCase.wantQuote) {
				t.Fatalf("Needed() = %+v, want a hold quoting %q", need, testCase.wantQuote)
			}
		})
	}
}

func TestGate_ObserveStartsOneAsyncCheckWhenAnalysisTimesOut(t *testing.T) {
	t.Parallel()

	edits := 2
	var jobs []asynccheck.Job
	gate := embeddedGate(t)
	gate.Config = hookcfg.SkillGate{Edits: &edits}
	gate.Spawn = func(job asynccheck.Job) error {
		jobs = append(jobs, job)
		return nil
	}
	timedOut := review.Findings{TimedOut: true}
	for _, file := range []string{"/repo/pkg/a.go", "/repo/pkg/b.go", "/repo/pkg/b.go"} {
		if err := gate.Observe(smallEdit(file), timedOut); err != nil {
			t.Fatalf("Observe() error = %v", err)
		}
	}
	want := []asynccheck.Job{{
		Session: "s1", Language: "go", Skill: "go-style", ProjectDir: "/repo",
		Files: []string{"pkg/a.go", "pkg/b.go"},
	}}
	if len(jobs) != 1 || jobs[0].Session != want[0].Session || jobs[0].Skill != "go-style" ||
		!slices.Equal(jobs[0].Files, want[0].Files) {
		t.Fatalf("spawned %+v, want %+v", jobs, want)
	}
	if need, held := gate.Needed(editCall("/repo/pkg/d.go")); held {
		t.Fatalf("Needed() = %+v before the check reported, want no hold", need)
	}
}

func TestGate_NeededReadsFindingsWrittenByTheAsyncCheck(t *testing.T) {
	t.Parallel()

	edits := 2
	gate := embeddedGate(t)
	gate.Config = hookcfg.SkillGate{Edits: &edits}
	gate.Spawn = func(asynccheck.Job) error { return nil }
	for range 2 {
		if err := gate.Observe(
			smallEdit("/repo/pkg/a.go"),
			review.Findings{TimedOut: true},
		); err != nil {
			t.Fatalf("Observe() error = %v", err)
		}
	}
	child := eventlog.Event{
		Kind:     eventlog.KindFinding,
		Language: "go",
		Rule:     "naming",
		Skill:    "go-style",
	}
	if err := gate.events().Append("s1", "", child); err != nil {
		t.Fatalf("Append() error = %v", err)
	}
	need, held := gate.Needed(editCall("/repo/pkg/b.go"))
	if !held || need.Skill != "go-style" || !strings.Contains(need.Reason, "naming") {
		t.Fatalf("Needed() = %+v, %v; want the go-style hold naming the rule", need, held)
	}
	if need.Language != "go" || need.Cause != CauseEscalation {
		t.Fatalf("Needed() = %+v, want the escalation cause for go", need)
	}
}

func TestGate_RecordsDeniesAndLoads(t *testing.T) {
	t.Parallel()

	gate := embeddedGate(t)
	call := editCall("/repo/pkg/a_test.go")
	need, held := gate.Needed(call)
	if !held {
		t.Fatal("Needed() = no hold, want the test skill")
	}
	if err := gate.Denied(call, need); err != nil {
		t.Fatalf("Denied() error = %v", err)
	}
	if err := gate.Loaded(call, need.Skill); err != nil {
		t.Fatalf("Loaded() error = %v", err)
	}
	want := []eventlog.Event{
		{Kind: eventlog.KindDeny, Language: "go", Skill: need.Skill, Reason: string(CausePath)},
		{Kind: eventlog.KindSkillLoad, Skill: need.Skill},
	}
	if got := gate.events().Read("s1", ""); !slices.Equal(got, want) {
		t.Fatalf("events = %+v, want %+v", got, want)
	}
}

func TestGate_EventLogHoldsNoContentOrCommandText(t *testing.T) {
	t.Parallel()

	gate := embeddedGate(t)
	secret := "supersecret_token_value"
	call := Call{
		Session: "s1", Tool: "Write", ProjectDir: "/repo", FilePath: "/repo/pkg/a.go",
		Content: "package a // " + secret + "\n", Command: "echo " + secret,
	}
	found := review.Findings{Text: namingReport + "  a.go:9 [naming] " + secret + "\n", Total: 1}
	if err := gate.Observe(call, found); err != nil {
		t.Fatalf("Observe() error = %v", err)
	}
	body, err := os.ReadFile(gate.events().Path("s1", ""))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), secret) {
		t.Fatalf("event log holds file or command text: %s", body)
	}
}
