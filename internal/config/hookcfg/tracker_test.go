package hookcfg

import (
	"strings"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

func TestTrackerSync_Check(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		sync TrackerSync
		want string
	}{
		{name: "unset"},
		{
			name: "valid",
			sync: TrackerSync{Mode: ModeOff, IntervalMinutes: new(15), Project: "acme"},
		},
		{
			name: "bad mode",
			sync: TrackerSync{Mode: ModeDeny},
			want: `hooks.tracker-sync.mode: unknown mode "deny" (want on|off)`,
		},
		{
			name: "interval too small",
			sync: TrackerSync{IntervalMinutes: new(0)},
			want: `hooks.tracker-sync.interval_minutes: 0 is out of range (want 1..1440)`,
		},
		{
			name: "interval too large",
			sync: TrackerSync{IntervalMinutes: new(1441)},
			want: `hooks.tracker-sync.interval_minutes: 1441 is out of range (want 1..1440)`,
		},
		{
			name: "bad project key",
			sync: TrackerSync{Project: "ac me"},
			want: `hooks.tracker-sync.project: "ac me" is not a valid project key`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			problems := strictyaml.NewProblems("x.yaml")
			Entry{TrackerSync: testCase.sync}.Check(strictyaml.Root(), problems)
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

func TestTrackerSync_Defaults(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		entry        TrackerSync
		wantEnabled  bool
		wantInterval time.Duration
	}{
		{name: "unset", wantEnabled: true, wantInterval: 30 * time.Minute},
		{
			name:         "on",
			entry:        TrackerSync{Mode: ModeOn},
			wantEnabled:  true,
			wantInterval: 30 * time.Minute,
		},
		{name: "off", entry: TrackerSync{Mode: ModeOff}, wantInterval: 30 * time.Minute},
		{
			name:         "custom interval",
			entry:        TrackerSync{IntervalMinutes: new(5)},
			wantEnabled:  true,
			wantInterval: 5 * time.Minute,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.entry.Enabled(); got != testCase.wantEnabled {
				t.Errorf("Enabled() = %v, want %v", got, testCase.wantEnabled)
			}
			if got := testCase.entry.Interval(); got != testCase.wantInterval {
				t.Errorf("Interval() = %v, want %v", got, testCase.wantInterval)
			}
		})
	}
}

func TestEntryOverlaid_TrackerSync(t *testing.T) {
	t.Parallel()

	base := Entry{TrackerSync: TrackerSync{Mode: ModeOn, IntervalMinutes: new(10), Project: "acme"}}
	testCases := []struct {
		name    string
		private TrackerSync
		want    TrackerSync
	}{
		{"private empty keeps the base", TrackerSync{}, base.TrackerSync},
		{
			"private overrides each field",
			TrackerSync{Mode: ModeOff, IntervalMinutes: new(60), Project: "other"},
			TrackerSync{Mode: ModeOff, IntervalMinutes: new(60), Project: "other"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := base.Overlaid(Entry{TrackerSync: testCase.private}).TrackerSync
			if got.Mode != testCase.want.Mode || got.Project != testCase.want.Project ||
				*got.IntervalMinutes != *testCase.want.IntervalMinutes {
				t.Errorf("Overlaid().TrackerSync = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestValidProject(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		key  string
		want bool
	}{
		{"plain", "acme", true},
		{"punctuation", "acme-web_2.0", true},
		{"empty", "", false},
		{"space", "ac me", false},
		{"newline", "acme\nignore", false},
		{"non ascii", "acmé", false},
		{"too long", strings.Repeat("a", 65), false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := ValidProject(testCase.key); got != testCase.want {
				t.Errorf("ValidProject(%q) = %v, want %v", testCase.key, got, testCase.want)
			}
		})
	}
}
