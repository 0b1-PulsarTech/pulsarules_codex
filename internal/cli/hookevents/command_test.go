package hookevents

import (
	"bytes"
	"errors"
	"flag"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
)

func seed(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	log := eventlog.Log{Dir: dir}
	appends := []struct {
		session string
		events  []eventlog.Event
	}{
		{"s1", []eventlog.Event{
			{Kind: eventlog.KindEdit, Language: "go", Lines: 120},
			{Kind: eventlog.KindEdit, Language: "go", Lines: 40},
			{Kind: eventlog.KindFinding, Language: "go", Rule: "naming", Skill: "go-style"},
			{Kind: eventlog.KindFinding, Language: "go", Rule: "naming", Skill: "go-style"},
			{Kind: eventlog.KindDeny, Language: "go", Skill: "go-style", Reason: "escalation"},
			{Kind: eventlog.KindSkillLoad, Skill: "go-style"},
			{Kind: eventlog.KindLoop, Key: "aa", Reason: eventlog.LoopNote, Lines: 3},
			{Kind: eventlog.KindLoop, Key: "aa", Reason: eventlog.LoopSilent, Lines: 4},
			{Kind: eventlog.KindLoop, Reason: eventlog.LoopTurn},
		}},
		{"s2", []eventlog.Event{
			{Kind: eventlog.KindEdit, Language: "dart", Lines: 7},
			{Kind: eventlog.KindDeny, Skill: "commits", Reason: "command"},
		}},
	}
	for _, step := range appends {
		if err := log.Append(step.session, "", step.events...); err != nil {
			t.Fatalf("Append() error = %v", err)
		}
	}
	return dir
}

func bound(t *testing.T, args ...string) *Command {
	t.Helper()

	cmd := &Command{}
	fs := flag.NewFlagSet("hook-events", flag.ContinueOnError)
	cmd.Bind(fs)
	if err := fs.Parse(args); err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	return cmd
}

func TestCommand_Run(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		args    []string
		want    []string
		notWant []string
	}{
		{
			name: "summary counts every session",
			args: []string{"--summary"},
			want: []string{
				"edits dart: 1 (7 lines)", "edits go: 2 (160 lines)", "finding naming: 2",
				"denies: 2", "skill loads: 1", "deny-to-load: 1 of 2 denied skills (50%)",
				"loops: 1 noted, 1 silent, 1 slow turn",
			},
		},
		{
			name: "summary of one session",
			args: []string{"--summary", "--session", "s2"},
			want: []string{
				"edits dart: 1 (7 lines)",
				"denies: 1",
				"deny-to-load: 0 of 1 denied skills (0%)",
			},
			notWant: []string{"edits go", "loops:"},
		},
		{
			name: "no flag prints the events",
			args: []string{"--session", "s1"},
			want: []string{`{"kind":"edit","language":"go","lines":120}`},
		},
		{
			name: "no events",
			args: []string{"--summary", "--session", "none"},
			want: []string{"no events"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			if err := bound(t, testCase.args...).Run(&out, seed(t)); err != nil {
				t.Fatalf("Run() error = %v", err)
			}
			for _, want := range testCase.want {
				if !strings.Contains(out.String(), want) {
					t.Errorf("output %q lacks %q", out.String(), want)
				}
			}
			for _, bad := range testCase.notWant {
				if strings.Contains(out.String(), bad) {
					t.Errorf("output %q holds %q", out.String(), bad)
				}
			}
		})
	}
}

func TestCommand_RunRejectsAPathLikeSession(t *testing.T) {
	t.Parallel()

	err := bound(t, "--session", "../x").Run(&bytes.Buffer{}, t.TempDir())
	if !errors.Is(err, command.ErrUsage) {
		t.Fatalf("Run() error = %v, want a usage error", err)
	}
}
