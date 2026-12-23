package gate

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
)

func TestGoLint(t *testing.T) {
	t.Parallel()
	vxc := filepath.Join(t.TempDir(), "vxc")
	if err := os.WriteFile(vxc, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatalf("write stub: %v", err)
	}
	withVXC := golangcilint.Selection{Runner: golangcilint.RunnerVXC, VXCPath: vxc}
	run := []string{vxc, "lint", "-delegate=false", "./..."}
	const covered = "governance (golangci-lint)"
	testCases := []struct {
		name      string
		file      projectfile.File
		selection golangcilint.Selection
		wantCover string
		wantRun   []string
		wantFault bool
	}{
		{name: "recommended preset is covered", selection: withVXC, wantCover: covered},
		{
			name:      "minimal preset runs the linter",
			file:      projectfile.File{Preset: "minimal"},
			selection: withVXC,
			wantRun:   run,
		},
		{
			name: "own governance step is not coverage",
			file: projectfile.File{
				Gate: gatecfg.Entry{Steps: gatecfg.Steps{{Kind: "governance"}}},
			},
			selection: withVXC,
			wantRun:   run,
		},
		{
			name:      "personally switched off is not coverage",
			file:      projectfile.File{PersonalOff: []string{golangcilint.ID}},
			selection: withVXC,
			wantRun:   run,
		},
		{
			name: "forced linter that is missing is a fault",
			file: projectfile.File{Preset: "minimal"},
			selection: golangcilint.Selection{
				Runner: golangcilint.RunnerVXC, VXCPath: "/nonexistent/vxc",
			},
			wantFault: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := goLint(&testCase.file, testCase.selection, t.TempDir())
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if got.CoveredBy != testCase.wantCover || !slices.Equal(got.Run, testCase.wantRun) ||
				(got.Fault != "") != testCase.wantFault {
				t.Fatalf("lint = %+v", got)
			}
		})
	}
}
