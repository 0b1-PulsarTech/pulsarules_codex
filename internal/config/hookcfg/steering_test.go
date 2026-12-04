package hookcfg

import (
	"strings"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestSteeringModeFor(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		entry PreSearch
		level Level
		lang  language.ID
		want  Mode
	}{
		{name: "no level keeps the go default", lang: "go", want: ModeDeny},
		{name: "no level keeps the dart default", lang: "dart", want: ModeNudge},
		{name: "aggressive denies dart", level: LevelAggressive, lang: "dart", want: ModeDeny},
		{name: "aggressive denies go", level: LevelAggressive, lang: "go", want: ModeDeny},
		{name: "aggressive denies python", level: LevelAggressive, lang: "python", want: ModeDeny},
		{name: "no level denies python", lang: "python", want: ModeDeny},
		{name: "no level denies rust", lang: "rust", want: ModeDeny},
		{name: "misuse nudges dart", level: LevelMisuse, lang: "dart", want: ModeNudge},
		{name: "misuse nudges go", level: LevelMisuse, lang: "go", want: ModeNudge},
		{name: "misuse nudges python", level: LevelMisuse, lang: "python", want: ModeNudge},
		{name: "off silences go", level: LevelOff, lang: "go", want: ModeOff},
		{name: "off silences dart", level: LevelOff, lang: "dart", want: ModeOff},
		{
			name:  "pre-search mode beats the level",
			entry: PreSearch{Mode: ModeNudge}, level: LevelOff, lang: "go", want: ModeNudge,
		},
		{
			name: "language mode beats the level",
			entry: PreSearch{
				Languages: map[language.ID]LanguageChoice{"go": {Mode: ModeDeny}},
			},
			level: LevelOff, lang: "go", want: ModeDeny,
		},
		{
			name:  "unsteered language stays off",
			level: LevelAggressive,
			lang:  "vue",
			want:  ModeOff,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := testCase.entry.WithLevel(testCase.level).ModeFor(testCase.lang)
			if got != testCase.want {
				t.Fatalf("ModeFor(%q) at level %q = %q, want %q",
					testCase.lang, testCase.level, got, testCase.want)
			}
		})
	}
}

func TestSteeringRemindDefaults(t *testing.T) {
	t.Parallel()

	var steering Steering
	if got := steering.Calls(); got != 3 {
		t.Errorf("Calls() = %d, want 3", got)
	}
	if got := steering.Span(); got != 5*time.Minute {
		t.Errorf("Span() = %v, want 5m", got)
	}
	steering = Steering{RemindAfterCalls: new(7), RemindAfterMinutes: new(9)}
	if steering.Calls() != 7 || steering.Span() != 9*time.Minute {
		t.Errorf("configured = %d, %v, want 7, 9m", steering.Calls(), steering.Span())
	}
}

func TestSteeringDenyCountDefaultsToTwo(t *testing.T) {
	t.Parallel()

	var steering Steering
	if got := steering.Denies(); got != 2 {
		t.Errorf("Denies() = %d, want 2", got)
	}
	steering = Steering{DenyCount: new(4)}
	if got := steering.Denies(); got != 4 {
		t.Errorf("configured Denies() = %d, want 4", got)
	}
}

func TestSteeringOverlaid(t *testing.T) {
	t.Parallel()

	base := Entry{Steering: Steering{Level: LevelMisuse, RemindAfterCalls: new(4)}}
	private := Entry{Steering: Steering{RemindAfterMinutes: new(8)}}
	got := base.Overlaid(private).Steering
	if got.Level != LevelMisuse || got.Calls() != 4 || got.Span() != 8*time.Minute {
		t.Fatalf("overlaid = %+v, want misuse, 4 calls, 8m", got)
	}
	private = Entry{Steering: Steering{Level: LevelOff}}
	if level := base.Overlaid(private).Steering.Level; level != LevelOff {
		t.Fatalf("private level = %q, want off", level)
	}
}

func TestSteeringCheck(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		steering Steering
		want     string
	}{
		{name: "unset"},
		{name: "valid", steering: Steering{
			Level: LevelOff, RemindAfterCalls: new(50), RemindAfterMinutes: new(120),
		}},
		{
			name:     "unknown level",
			steering: Steering{Level: "bogus"},
			want:     `hooks.steering.level: unknown level "bogus" (want aggressive|misuse|off)`,
		},
		{
			name:     "calls too low",
			steering: Steering{RemindAfterCalls: new(0)},
			want:     `hooks.steering.remind_after_calls: 0 is out of range (want 1..50)`,
		},
		{
			name:     "calls too high",
			steering: Steering{RemindAfterCalls: new(51)},
			want:     `hooks.steering.remind_after_calls: 51 is out of range (want 1..50)`,
		},
		{
			name:     "deny count too low",
			steering: Steering{DenyCount: new(0)},
			want:     `hooks.steering.deny_count: 0 is out of range (want 1..10)`,
		},
		{
			name:     "deny count too high",
			steering: Steering{DenyCount: new(11)},
			want:     `hooks.steering.deny_count: 11 is out of range (want 1..10)`,
		},
		{
			name:     "minutes too high",
			steering: Steering{RemindAfterMinutes: new(121)},
			want:     `hooks.steering.remind_after_minutes: 121 is out of range (want 1..120)`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			problems := strictyaml.NewProblems("x.yaml")
			Entry{Steering: testCase.steering}.Check(strictyaml.Root(), problems)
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
