package gate

import (
	"bytes"
	"context"
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/run"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

type fixture struct {
	mainDir string
	featDir string
}

func commitFile(tb testing.TB, dir, name, body string) {
	tb.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
		tb.Fatalf("write %s: %v", name, err)
	}
	vcstest.Git(tb, dir, "add", name)
	vcstest.Git(tb, dir, "commit", "-q", "-m", "add "+name)
}

func newFixture(tb testing.TB) fixture {
	tb.Helper()
	root := tb.TempDir()
	mainDir := filepath.Join(root, "main")
	if err := os.Mkdir(mainDir, 0o750); err != nil {
		tb.Fatalf("mkdir: %v", err)
	}
	vcstest.Init(tb, mainDir)
	vcstest.Git(tb, mainDir, "config", "user.name", "Test Author")
	vcstest.Git(tb, mainDir, "config", "user.email", "author@example.test")
	commitFile(tb, mainDir, "base.txt", "base\n")
	featDir := filepath.Join(root, "feat")
	vcstest.Git(tb, mainDir, "worktree", "add", "-q", "-b", "feat", featDir)
	commitFile(tb, featDir, "feat.txt", "feat\n")
	return fixture{mainDir: mainDir, featDir: featDir}
}

type recorder struct {
	opts   run.Options
	plan   gateplan.Plan
	called int
	result report.Report
	decide func(*recorder) report.Report

	scratchReady bool
	scratchRoot  string
}

func (rec *recorder) execute(
	_ context.Context, opts run.Options, plan gateplan.Plan,
) report.Report {
	rec.called++
	rec.opts, rec.plan = opts, plan
	_, tmpErr := os.Stat(opts.TmpDir)
	_, logErr := os.Stat(opts.LogDir)
	rec.scratchReady = tmpErr == nil && logErr == nil
	rep := rec.result
	if rec.decide != nil {
		rep = rec.decide(rec)
	}
	rep.Meta = opts.Meta
	return rep
}

func passing() report.Report {
	return report.Report{Steps: []report.Step{
		{ID: "governance", Kind: "governance", Status: report.Pass, Duration: time.Second},
	}}
}

func failing() report.Report {
	return report.Report{Steps: []report.Step{
		{ID: "go-test", Kind: "test", Status: report.Fail, Summary: "1 package failed"},
	}}
}

func incomplete() report.Report {
	return report.Report{Steps: []report.Step{
		{ID: "go-build", Kind: "build", Status: report.Unavailable, Summary: "tool missing: go"},
	}}
}

func loadWith(entry gatecfg.Entry) func(string) (*projectfile.File, error) {
	return func(string) (*projectfile.File, error) {
		return &projectfile.File{Gate: entry}, nil
	}
}

func deps(rec *recorder, entry gatecfg.Entry, scratch string) Collaborators {
	rec.scratchRoot = scratch
	return Collaborators{
		OpenRepository: nil,
		LoadConfig:     loadWith(entry),
		Binary:         "pulsarules_cli",
		ScratchRoot:    scratch,
		Execute:        rec.execute,
	}
}

func openAt(dir string) func() (*vcs.Repository, error) {
	return func() (*vcs.Repository, error) { return vcs.Open(dir) }
}

type bindable interface{ Bind(fs *flag.FlagSet) }

func parse(tb testing.TB, cmd bindable, args ...string) []string {
	tb.Helper()
	flagSet := flag.NewFlagSet("gate", flag.ContinueOnError)
	cmd.Bind(flagSet)
	if err := flagSet.Parse(args); err != nil {
		tb.Fatalf("parse flags: %v", err)
	}
	return flagSet.Args()
}

func runGate(
	tb testing.TB, dir string, rec *recorder, entry gatecfg.Entry, args ...string,
) (string, error) {
	tb.Helper()
	cmd := &Command{}
	rest := parse(tb, cmd, append([]string{"--project", dir}, args...)...)
	collab := deps(rec, entry, tb.TempDir())
	collab.OpenRepository = openAt(dir)
	var out bytes.Buffer
	err := cmd.Run(context.Background(), &out, collab, rest)
	return out.String(), err
}
