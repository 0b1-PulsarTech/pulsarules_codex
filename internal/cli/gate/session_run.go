package gate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/run"
)

func (sess session) options(deps Collaborators, rng string) run.Options {
	meta := report.Meta{
		Project: ".", Branch: sess.branch, Target: sess.settings.Target, Range: rng,
		Base:  gitValue(sess.root, "merge-base", sess.settings.Target, "HEAD"),
		Head:  gitValue(sess.root, "rev-parse", "HEAD"),
		Scope: string(ranScope(sess.plan)),
	}
	logs := filepath.Join(sess.commonDir, "pulsarules", "gate")
	return run.Options{
		Meta: meta, Project: sess.root, Binary: deps.Binary, Settings: sess.settings,
		LogDir: filepath.Join(logs, strings.ReplaceAll(sess.branch, "/", "_")),
		TmpDir: sess.tmpDir(deps.ScratchRoot, logs),
	}
}

func (sess session) tmpDir(scratchRoot, fallback string) string {
	if scratchRoot == "" {
		return filepath.Join(fallback, "tmp")
	}
	const keyBytes = 6
	sum := sha256.Sum256([]byte(sess.commonDir))
	return filepath.Join(scratchRoot, "pulsarules-gate", hex.EncodeToString(sum[:keyBytes]))
}

func (sess session) execute(ctx context.Context, deps Collaborators) (report.Report, error) {
	for _, dir := range []string{sess.opts.TmpDir, sess.opts.LogDir} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return report.Report{}, unjudged("create the scratch directory", err)
		}
	}
	if deps.Execute != nil {
		return deps.Execute(ctx, sess.opts, sess.plan), nil
	}
	return run.New(sess.opts).Run(ctx, sess.plan), nil
}

func delegatedIDs(file *projectfile.File) []string {
	ids := make([]string, 0, len(file.Delegated))
	for _, entry := range file.Delegated {
		ids = append(ids, entry.ID)
	}
	return ids
}

func verdictError(rep report.Report) error {
	switch rep.ExitCode() {
	case 0:
		return nil
	case 1:
		return command.ErrFindings
	}
	return fmt.Errorf("%w: a step could not run, see the report", command.ErrUnjudged)
}
