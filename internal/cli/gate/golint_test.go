package gate

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

type emptyRepo string

func (repo emptyRepo) Root() string { return string(repo) }

func (repo emptyRepo) ListFiles() ([]string, error) { return nil, nil }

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
		wantDirs  []string
		wantRun   []string
		wantFault bool
	}{
		{
			name:      "recommended preset is covered at the root module",
			selection: withVXC,
			wantCover: covered,
			wantDirs:  []string{"."},
			wantRun:   run,
		},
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
			got, err := goLint(&testCase.file, testCase.selection, emptyRepo(t.TempDir()))
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if got.CoveredBy != testCase.wantCover || !slices.Equal(got.Run, testCase.wantRun) ||
				!slices.Equal(got.Covered, testCase.wantDirs) ||
				(got.Fault != "") != testCase.wantFault {
				t.Fatalf("lint = %+v", got)
			}
		})
	}
}

func TestCommand_GoLintCoverage(t *testing.T) {
	t.Parallel()
	vxc := filepath.Join(t.TempDir(), "vxc")
	if err := os.WriteFile(vxc, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatalf("write stub: %v", err)
	}
	testCases := []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "governance in the run covers every module",
			want: []string{"go-lint/skipped"},
		},
		{
			name: "skipping governance lints every module",
			args: []string{"--skip", "governance"},
			want: []string{"go-lint@a/ready", "go-lint@tools/ready"},
		},
		{
			name: "asking for one lint step runs it",
			args: []string{"--step", "go-lint@a"},
			want: []string{"go-lint@a/ready", "go-lint@tools/skipped"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := newFixture(t)
			const goMod = "module example.test/m\n\ngo 1.25\n"
			for name, body := range map[string]string{
				"go.work": "go 1.25\n\nuse ./a\n", "a/go.mod": goMod, "tools/go.mod": goMod,
			} {
				path := filepath.Join(fix.featDir, name)
				if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
				if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
					t.Fatalf("write: %v", err)
				}
			}
			vcstest.Git(t, fix.featDir, "add", ".")
			vcstest.Git(t, fix.featDir, "commit", "-q", "-m", "add workspace")
			cmd, rec := &Command{}, &recorder{result: passing()}
			rest := parse(t, cmd, append([]string{"--project", fix.featDir}, testCase.args...)...)
			collab := deps(rec, gatecfg.Entry{}, t.TempDir())
			collab.OpenRepository = openAt(fix.featDir)
			collab.Linter = golangcilint.Selection{Runner: golangcilint.RunnerVXC, VXCPath: vxc}
			if err := cmd.Run(context.Background(), io.Discard, collab, rest); err != nil {
				t.Fatalf("run: %v", err)
			}
			var got []string
			for _, step := range rec.plan {
				line := step.ID + "/" + string(step.Status)
				if step.Kind == gateplan.KindLint {
					got = append(got, line)
				}
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("lint steps = %q, want %q", got, testCase.want)
			}
		})
	}
}
