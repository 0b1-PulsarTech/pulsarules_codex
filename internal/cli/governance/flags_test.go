package governance

import (
	"flag"
	"reflect"
	"strings"
	"testing"

	delegated "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/formatdrift"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
)

func TestCommand_Bind(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		args []string
		want Command
	}{
		{
			name: "defaults keep preset and config unset",
			want: Command{
				scope: "full", maxLocations: 5, format: "text",
				baseline: baselineOpts{mode: "use", file: ".pulsarules-baseline.json"},
			},
		},
		{
			name: "every flag",
			args: []string{
				"--project",
				"p",
				"--preset",
				"strict",
				"--config",
				"c.yaml",
				"--scope",
				"commit",
				"--golangci-config",
				"g.yml",
				"--range",
				"main..HEAD",
				"--typographic-severity",
				"info",
				"--branch-extra-types",
				"a,b",
				"--all-files",
				"--include-generated",
				"--full",
				"--changed-lines",
				"--require-tools",
				"--max-locations",
				"3",
				"--format",
				"sarif",
			},
			want: Command{
				project:          "p",
				preset:           "strict",
				config:           "c.yaml",
				scope:            "commit",
				golangciConfig:   "g.yml",
				rng:              "main..HEAD",
				allFiles:         true,
				includeGenerated: true,
				full:             true,
				changedLines:     true,
				requireTools:     true,
				maxLocations:     3,
				format:           "sarif",
				baseline:         baselineOpts{mode: "use", file: ".pulsarules-baseline.json"},
				tuning: flags.Tuning{
					TypographicSeverity: "info",
					BranchExtraTypes:    "a,b",
				},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var cmd Command
			fs := flag.NewFlagSet("governance", flag.ContinueOnError)
			cmd.Bind(fs)
			if err := fs.Parse(testCase.args); err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if !reflect.DeepEqual(cmd, testCase.want) {
				t.Errorf("Command = %+v, want %+v", cmd, testCase.want)
			}
		})
	}
}

func TestCommand_ProjectDir(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		cmd  *Command
		want string
	}{
		{
			name: "the flag wins over the env",
			cmd:  &Command{project: "/explicit", env: flags.Environment{ProjectDir: "/from-env"}},
			want: "/explicit",
		},
		{
			name: "falls back to the env var",
			cmd:  New(flags.Environment{ProjectDir: "/from-env"}),
			want: "/from-env",
		},
		{
			name: "with neither it reports nothing rather than guessing",
			cmd:  New(flags.Environment{}),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.cmd.ProjectDir(); got != testCase.want {
				t.Errorf("ProjectDir() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestCommand_Bind_EnumUsageReadsTheTables(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		flag string
		want []string
	}{
		{flag: "scope", want: governance.ScopeNames()},
		{flag: "preset", want: config.Presets()},
	}
	for _, testCase := range testCases {
		t.Run(testCase.flag, func(t *testing.T) {
			t.Parallel()

			flagSet := flag.NewFlagSet("governance", flag.ContinueOnError)
			(&Command{}).Bind(flagSet)
			found := flagSet.Lookup(testCase.flag)
			if found == nil {
				t.Fatalf("flag %q is not bound", testCase.flag)
			}
			if want := strings.Join(testCase.want, "|"); !strings.Contains(found.Usage, want) {
				t.Errorf("usage %q does not list %q", found.Usage, want)
			}
		})
	}
}

func TestWithoutWorktreeTools(t *testing.T) {
	t.Parallel()

	cfg := &config.GovernanceConfig{Analyzers: map[string]pass.AnalyzerConfig{
		golangcilint.ID: {Enabled: true},
		delegated.ID:    {Enabled: true},
	}}
	got := withoutWorktreeTools(cfg)

	testCases := []struct {
		name string
		id   string
		from *config.GovernanceConfig
		want bool
	}{
		{name: "lint stays on in the copy", id: golangcilint.ID, from: got, want: true},
		{name: "delegated commands are off in the copy", id: delegated.ID, from: got},
		{name: "format drift is off in the copy", id: formatdrift.ID, from: got},
		{name: "the run's own config is untouched", id: delegated.ID, from: cfg, want: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if isOn := testCase.from.Analyzers[testCase.id].Enabled; isOn != testCase.want {
				t.Errorf("enabled = %v, want %v", isOn, testCase.want)
			}
		})
	}
}
