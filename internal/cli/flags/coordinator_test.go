package flags

import (
	"errors"
	"flag"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/hookset"
)

func parseCoordinator(t *testing.T, args []string) (Coordinator, bool) {
	t.Helper()
	var coordinator Coordinator
	flagSet := flag.NewFlagSet("install", flag.ContinueOnError)
	isGlobal := flagSet.Bool("global", false, "")
	_ = flagSet.String("project", "", "")
	coordinator.Bind(flagSet)
	if err := flagSet.Parse(args); err != nil {
		t.Fatalf("Parse(%q): %v", args, err)
	}
	return coordinator, *isGlobal
}

func TestCoordinator_Setting(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		args    []string
		want    hookset.Coordinator
		wantErr error
	}{
		{"unset", []string{"--global"}, hookset.Coordinator{}, nil},
		{
			"global with both",
			[]string{
				"--global",
				"--coordinator-dir",
				"/srv/acme/bots/",
				"--coordinator-tracker",
				"acme",
			},
			hookset.Coordinator{Dir: "/srv/acme/bots", Tracker: "acme"},
			nil,
		},
		{
			"a project install",
			[]string{
				"--project",
				"/r",
				"--coordinator-dir",
				"/bots",
				"--coordinator-tracker",
				"acme",
			},
			hookset.Coordinator{},
			command.ErrUsage,
		},
		{
			"a dir without a tracker",
			[]string{"--global", "--coordinator-dir", "/bots"},
			hookset.Coordinator{},
			command.ErrUsage,
		},
		{
			"a tracker without a dir",
			[]string{"--global", "--coordinator-tracker", "acme"},
			hookset.Coordinator{},
			command.ErrUsage,
		},
		{
			"a relative dir",
			[]string{"--global", "--coordinator-dir", "bots", "--coordinator-tracker", "acme"},
			hookset.Coordinator{},
			command.ErrUsage,
		},
		{
			"the root dir",
			[]string{"--global", "--coordinator-dir", "/", "--coordinator-tracker", "acme"},
			hookset.Coordinator{},
			command.ErrUsage,
		},
		{
			"an invalid tracker name",
			[]string{"--global", "--coordinator-dir", "/bots", "--coordinator-tracker", "a__b"},
			hookset.Coordinator{},
			command.ErrUsage,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			coordinator, isGlobal := parseCoordinator(t, testCase.args)
			parsed := coordinator
			got, err := coordinator.Setting(isGlobal)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if got != testCase.want {
				t.Fatalf("got %+v, want %+v", got, testCase.want)
			}
			if coordinator != parsed {
				t.Fatalf("flags = %+v, want them left as %+v", coordinator, parsed)
			}
		})
	}
}
