package hookcfg

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

func TestLoopGuard_Defaults(t *testing.T) {
	t.Parallel()

	got := LoopGuard{}
	if got.ModeOrDefault() != ModeNudge || got.Repeats() != 3 || got.TurnPercent() != 250 {
		t.Fatalf("defaults = %v %d %d, want nudge 3 250",
			got.ModeOrDefault(), got.Repeats(), got.TurnPercent())
	}
	set := LoopGuard{Mode: ModeOff, Max: new(5), Turn: new(400)}
	if set.Enabled() || set.Repeats() != 5 || set.TurnPercent() != 400 {
		t.Fatalf("explicit = %+v, want off 5 400", set)
	}
}

func TestLoopGuard_Overlaid(t *testing.T) {
	t.Parallel()

	got := Entry{LoopGuard: LoopGuard{Max: new(4)}}.
		Overlaid(Entry{LoopGuard: LoopGuard{Mode: ModeOff}}).LoopGuard
	if got.Mode != ModeOff || got.Repeats() != 4 {
		t.Fatalf("Overlaid() = %+v, want mode off and max 4", got)
	}
}

func TestLoopGuard_Check(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		guard LoopGuard
		want  string
	}{
		{name: "valid", guard: LoopGuard{Mode: ModeNudge, Max: new(3), Turn: new(250)}},
		{
			name: "deny is not offered", guard: LoopGuard{Mode: ModeDeny},
			want: `hooks.loop-guard.mode: unknown mode "deny" (want nudge|off)`,
		},
		{
			name: "repeats out of range", guard: LoopGuard{Max: new(0)},
			want: `hooks.loop-guard.max_repeats: 0 is out of range (want 1..20)`,
		},
		{
			name: "turn out of range", guard: LoopGuard{Turn: new(20000)},
			want: `hooks.loop-guard.turn_percent: 20000 is out of range (want 1..10000)`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			problems := strictyaml.NewProblems("x.yaml")
			Entry{LoopGuard: testCase.guard}.Check(strictyaml.Root(), problems)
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
