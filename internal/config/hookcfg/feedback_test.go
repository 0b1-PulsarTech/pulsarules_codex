package hookcfg

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

func TestFeedback_Defaults(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		entry        Entry
		wantSubagent Mode
		wantPostEdit bool
	}{
		{name: "unset", wantSubagent: ModeReport, wantPostEdit: true},
		{
			name: "chosen",
			entry: Entry{
				SubagentStop: SubagentStop{Mode: ModeDeny},
				PostEdit:     PostEdit{Mode: ModeOff},
			},
			wantSubagent: ModeDeny,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.entry.SubagentStop.ModeOrDefault(); got != testCase.wantSubagent {
				t.Errorf("ModeOrDefault() = %q, want %q", got, testCase.wantSubagent)
			}
			if got := testCase.entry.PostEdit.Enabled(); got != testCase.wantPostEdit {
				t.Errorf("Enabled() = %v, want %v", got, testCase.wantPostEdit)
			}
		})
	}
}

func TestFeedback_Check(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		entry Entry
		want  string
	}{
		{name: "valid", entry: Entry{
			SubagentStop: SubagentStop{Mode: ModeReport}, PostEdit: PostEdit{Mode: ModeOn},
		}},
		{
			name:  "bad subagent mode",
			entry: Entry{SubagentStop: SubagentStop{Mode: ModeNudge}},
			want:  `hooks.subagent-stop.mode: unknown mode "nudge" (want deny|report|off)`,
		},
		{
			name:  "bad post-edit mode",
			entry: Entry{PostEdit: PostEdit{Mode: ModeDeny}},
			want:  `hooks.post-edit-analysis.mode: unknown mode "deny" (want on|off)`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			problems := strictyaml.NewProblems("x.yaml")
			testCase.entry.Check(strictyaml.Root(), problems)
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

func TestFeedback_Overlaid(t *testing.T) {
	t.Parallel()

	base := Entry{SubagentStop: SubagentStop{Mode: ModeDeny}, PostEdit: PostEdit{Mode: ModeOn}}
	got := base.Overlaid(Entry{PostEdit: PostEdit{Mode: ModeOff}})
	if got.SubagentStop.Mode != ModeDeny || got.PostEdit.Mode != ModeOff {
		t.Errorf("Overlaid() = %+v, want deny kept and post-edit off", got)
	}
}
