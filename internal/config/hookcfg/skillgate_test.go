package hookcfg

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

func TestSkillGate_ModeFor(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		gate  SkillGate
		skill string
		want  Mode
	}{
		{name: "unset defaults to deny", skill: "commits", want: ModeDeny},
		{name: "global mode", gate: SkillGate{Mode: ModeWarn}, skill: "commits", want: ModeWarn},
		{
			name: "per-skill mode wins",
			gate: SkillGate{
				Mode: ModeWarn, Skills: map[string]SkillChoice{"commits": {Mode: ModeOff}},
			},
			skill: "commits",
			want:  ModeOff,
		},
		{
			name: "another skill keeps the global mode",
			gate: SkillGate{
				Mode: ModeWarn, Skills: map[string]SkillChoice{"commits": {Mode: ModeOff}},
			},
			skill: "build",
			want:  ModeWarn,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.gate.ModeFor(testCase.skill); got != testCase.want {
				t.Fatalf("ModeFor(%q) = %q, want %q", testCase.skill, got, testCase.want)
			}
		})
	}
}

func TestSkillGate_LinesOrDefault(t *testing.T) {
	t.Parallel()

	chosen := 40
	testCases := []struct {
		name string
		gate SkillGate
		want int
	}{
		{name: "unset", want: 150},
		{name: "chosen", gate: SkillGate{Lines: &chosen}, want: 40},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.gate.LinesOrDefault(); got != testCase.want {
				t.Fatalf("LinesOrDefault() = %d, want %d", got, testCase.want)
			}
		})
	}
}

func TestSkillGate_EditsOrDefault(t *testing.T) {
	t.Parallel()

	chosen := 3
	testCases := []struct {
		name string
		gate SkillGate
		want int
	}{
		{name: "unset", want: 8},
		{name: "chosen", gate: SkillGate{Edits: &chosen}, want: 3},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.gate.EditsOrDefault(); got != testCase.want {
				t.Fatalf("EditsOrDefault() = %d, want %d", got, testCase.want)
			}
		})
	}
}

func TestSkillGate_Check(t *testing.T) {
	t.Parallel()

	zero := 0
	testCases := []struct {
		name string
		gate SkillGate
		want string
	}{
		{name: "valid", gate: SkillGate{
			Mode: ModeWarn, Skills: map[string]SkillChoice{"commits": {Mode: ModeOff}},
		}},
		{
			name: "bad mode",
			gate: SkillGate{Mode: ModeNudge},
			want: `hooks.skill-gate.mode: unknown mode "nudge" (want deny|warn|off)`,
		},
		{
			name: "bad skill mode",
			gate: SkillGate{Skills: map[string]SkillChoice{"commits": {Mode: ModeReport}}},
			want: `hooks.skill-gate.skills.commits.mode: unknown mode "report" (want deny|warn|off)`,
		},
		{
			name: "lines out of range",
			gate: SkillGate{Lines: &zero},
			want: "hooks.skill-gate.lines: 0 is out of range",
		},
		{
			name: "edits out of range",
			gate: SkillGate{Edits: &zero},
			want: "hooks.skill-gate.edits: 0 is out of range",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			problems := strictyaml.NewProblems("x.yaml")
			Entry{SkillGate: testCase.gate}.Check(strictyaml.Root(), problems)
			err := problems.Err()
			if testCase.want == "" {
				if err != nil {
					t.Fatalf("Check() = %v, want no problem", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("Check() = %v, want containing %q", err, testCase.want)
			}
		})
	}
}

func TestSkillGate_Overlaid(t *testing.T) {
	t.Parallel()

	lines, edits := 60, 4
	base := Entry{SkillGate: SkillGate{
		Mode: ModeWarn, Skills: map[string]SkillChoice{"commits": {Mode: ModeOff}},
	}}
	gate := base.Overlaid(Entry{SkillGate: SkillGate{
		Lines: &lines, Edits: &edits, Skills: map[string]SkillChoice{"build": {Mode: ModeWarn}},
	}}).SkillGate
	type outcome struct {
		mode, commits, build Mode
		lines, edits         int
	}
	got := outcome{
		gate.Mode, gate.ModeFor("commits"), gate.ModeFor("build"), gate.LinesOrDefault(),
		gate.EditsOrDefault(),
	}
	if want := (outcome{ModeWarn, ModeOff, ModeWarn, 60, 4}); got != want {
		t.Fatalf("Overlaid() = %+v, want %+v", got, want)
	}
}
