package hookcfg

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

func TestWholeRead_Defaults(t *testing.T) {
	t.Parallel()

	if got := (WholeRead{}); got.ModeOrDefault() != ModeDeny || got.Threshold() != 300 {
		t.Fatalf("defaults = %v %d, want deny 300", got.ModeOrDefault(), got.Threshold())
	}
	got := WholeRead{Mode: ModeNudge, Lines: new(120)}
	if got.ModeOrDefault() != ModeNudge || got.Threshold() != 120 {
		t.Fatalf("explicit = %v %d, want nudge 120", got.ModeOrDefault(), got.Threshold())
	}
}

func TestWholeRead_Overlaid(t *testing.T) {
	t.Parallel()

	got := Entry{WholeRead: WholeRead{Lines: new(80)}}.
		Overlaid(Entry{WholeRead: WholeRead{Mode: ModeOff}}).WholeRead
	if got.Mode != ModeOff || got.Threshold() != 80 {
		t.Fatalf("Overlaid() = %+v, want mode off and lines 80", got)
	}
}

func TestWholeRead_Check(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		read WholeRead
		want string
	}{
		{name: "valid", read: WholeRead{Mode: ModeNudge, Lines: new(300)}},
		{
			name: "bad mode", read: WholeRead{Mode: "wild"},
			want: `hooks.whole-read.mode: unknown mode "wild" (want deny|nudge|off)`,
		},
		{
			name: "lines out of range", read: WholeRead{Lines: new(0)},
			want: `hooks.whole-read.lines: 0 is out of range (want 1..100000)`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			problems := strictyaml.NewProblems("x.yaml")
			Entry{WholeRead: testCase.read}.Check(strictyaml.Root(), problems)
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
