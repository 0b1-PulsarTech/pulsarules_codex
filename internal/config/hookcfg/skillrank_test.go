package hookcfg

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

func TestSkillRank_Defaults(t *testing.T) {
	t.Parallel()

	rank := SkillRank{}
	if !rank.Enabled() || rank.Limit() != 3 || rank.TurnWindow() != 6 || !rank.UsesThinking() {
		t.Fatalf("defaults = %v %d %d %v", rank.Enabled(), rank.Limit(), rank.TurnWindow(),
			rank.UsesThinking())
	}
	off := SkillRank{Mode: ModeOff, TopK: new(5), TailTurns: new(2), Thinking: new(false)}
	if off.Enabled() || off.Limit() != 5 || off.TurnWindow() != 2 || off.UsesThinking() {
		t.Fatalf("explicit = %v %d %d %v", off.Enabled(), off.Limit(), off.TurnWindow(),
			off.UsesThinking())
	}
}

func TestSkillRank_Overlaid(t *testing.T) {
	t.Parallel()

	got := Entry{SkillRank: SkillRank{TopK: new(2)}}.
		Overlaid(Entry{SkillRank: SkillRank{Mode: ModeOff}}).SkillRank
	if got.Mode != ModeOff || got.Limit() != 2 {
		t.Fatalf("Overlaid() = %+v, want mode off and top_k 2", got)
	}
}

func TestSkillRank_Check(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		rank SkillRank
		want string
	}{
		{name: "unset"},
		{name: "valid", rank: SkillRank{Mode: ModeOff, TopK: new(5), TailTurns: new(40)}},
		{
			name: "bad mode", rank: SkillRank{Mode: ModeDeny},
			want: `hooks.skill-rank.mode: unknown mode "deny" (want on|off)`,
		},
		{
			name: "top_k zero", rank: SkillRank{TopK: new(0)},
			want: `hooks.skill-rank.top_k: 0 is out of range (want 1..5)`,
		},
		{
			name: "top_k six", rank: SkillRank{TopK: new(6)},
			want: `hooks.skill-rank.top_k: 6 is out of range (want 1..5)`,
		},
		{
			name: "tail_turns large", rank: SkillRank{TailTurns: new(41)},
			want: `hooks.skill-rank.tail_turns: 41 is out of range (want 1..40)`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			problems := strictyaml.NewProblems("x.yaml")
			Entry{SkillRank: testCase.rank}.Check(strictyaml.Root(), problems)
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
