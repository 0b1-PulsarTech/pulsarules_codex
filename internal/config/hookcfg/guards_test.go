package hookcfg

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

func TestGuards_Defaults(t *testing.T) {
	t.Parallel()

	if !(Guards{}).BlocksEnvRead() {
		t.Error("env-read is off by default, want deny")
	}
	if (Guards{}).BlocksReadOnlyGit() {
		t.Error("read-only-git is on by default, want off")
	}
	if !(Guards{ReadOnlyGit: ModeDeny}).BlocksReadOnlyGit() {
		t.Error("read-only-git: deny does not block")
	}
	if (Guards{}).BlocksPublish() {
		t.Error("publish is on by default, want off")
	}
	if !(Guards{Publish: ModeDeny}).BlocksPublish() {
		t.Error("publish: deny does not block")
	}
	if (Guards{}).BlocksSubagentModel() {
		t.Error("subagent-model is on by default, want off")
	}
	if !(Guards{SubagentModel: ModeDeny}).BlocksSubagentModel() {
		t.Error("subagent-model: deny does not block")
	}
	if (Guards{EnvRead: ModeOff}).BlocksEnvRead() {
		t.Error("env-read: off still blocks")
	}
}

func TestGuards_Overlaid(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		base Guards
		over Guards
		want Guards
	}{
		{
			"private wins",
			Guards{EnvRead: ModeDeny},
			Guards{EnvRead: ModeOff},
			Guards{EnvRead: ModeOff},
		},
		{
			"each guard is laid over on its own",
			Guards{EnvRead: ModeOff, SubagentModel: ModeDeny},
			Guards{ReadOnlyGit: ModeDeny, Publish: ModeDeny},
			Guards{
				EnvRead: ModeOff, ReadOnlyGit: ModeDeny, Publish: ModeDeny, SubagentModel: ModeDeny,
			},
		},
		{"unset keeps the base", Guards{EnvRead: ModeOff}, Guards{}, Guards{EnvRead: ModeOff}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := Entry{Guards: testCase.base}.Overlaid(Entry{Guards: testCase.over}).Guards
			if got != testCase.want {
				t.Errorf("Overlaid() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestGuards_Check(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		guards Guards
		want   string
	}{
		{name: "valid", guards: Guards{EnvRead: ModeOff}},
		{
			name: "nudge is not offered", guards: Guards{EnvRead: ModeNudge},
			want: `hooks.guards.env-read: unknown mode "nudge" (want deny|off)`,
		},
		{
			name: "publish is checked", guards: Guards{Publish: "ask"},
			want: `hooks.guards.publish: unknown mode "ask" (want deny|off)`,
		},
		{
			name: "subagent-model is checked", guards: Guards{SubagentModel: "haiku"},
			want: `hooks.guards.subagent-model: unknown mode "haiku" (want deny|off)`,
		},
		{
			name: "read-only-git is checked", guards: Guards{ReadOnlyGit: "yes"},
			want: `hooks.guards.read-only-git: unknown mode "yes" (want deny|off)`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			problems := strictyaml.NewProblems("x.yaml")
			Entry{Guards: testCase.guards}.Check(strictyaml.Root(), problems)
			err := problems.Err()
			if testCase.want == "" {
				if err != nil {
					t.Fatalf("Check() = %v, want none", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("Check() = %v, want %q", err, testCase.want)
			}
		})
	}
}
