package gate

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	delegated "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/run"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/discovery"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
)

func (sess *session) options(deps Collaborators, rng string) run.Options {
	meta := report.Meta{
		Project: ".", Branch: sess.branch, Target: sess.settings.Target, Range: rng,
		Base:        gitValue(sess.root, "merge-base", sess.settings.Target, "HEAD"),
		Head:        gitValue(sess.root, "rev-parse", "HEAD"),
		Scope:       string(ranScope(sess.plan)),
		Stage:       string(cmp.Or(sess.stage, gateplan.StageMerge)),
		StageOrigin: string(cmp.Or(sess.layers[gatecfg.KeyStage], gatecfg.LayerProfile)),
		StageArgs: stageFlags(sess.plan, func(step gateplan.Step) []string {
			return step.StageArgs
		}),
		StageLacks: stageFlags(sess.plan, func(step gateplan.Step) []string {
			return step.StageLacks
		}),
	}
	logs := filepath.Join(sess.commonDir, "pulsarules", "gate")
	return run.Options{
		Meta: meta, Project: sess.root, Binary: deps.Binary, Settings: sess.settings,
		LogDir: filepath.Join(logs, strings.ReplaceAll(sess.branch, "/", "_")),
		TmpDir: sess.tmpDir(deps.ScratchRoot, logs),
	}
}

func stageFlags(plan gateplan.Plan, pick func(gateplan.Step) []string) string {
	var named []string
	for _, step := range plan {
		if flags := pick(step); len(flags) > 0 && step.Status != gateplan.StatusSkipped {
			named = append(named, step.ID+" "+strings.Join(flags, " "))
		}
	}
	return strings.Join(named, ", ")
}

func (sess *session) tmpDir(scratchRoot, fallback string) string {
	if scratchRoot == "" {
		return filepath.Join(fallback, "tmp")
	}
	const keyBytes = 6
	sum := sha256.Sum256([]byte(sess.commonDir))
	return filepath.Join(scratchRoot, "pulsarules-gate", hex.EncodeToString(sum[:keyBytes]))
}

func (sess *session) execute(ctx context.Context, deps Collaborators) (report.Report, error) {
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

func (sess *session) deferLinters(
	file *projectfile.File, repo discovery.Lister, has func(language.ID) bool,
) error {
	if ranScope(sess.plan) != gateplan.ScopeChanged {
		return nil
	}
	cfg, err := loader.Build(file, "")
	if err != nil {
		return unjudged("list the delegated linters", err)
	}
	walkSkips, gitSkips := projectfacts.SkipSets(cfg.SkipDirs)
	sources, _ := discovery.Listed(repo, walkSkips, gitSkips, slog.Default())
	var applies func(...language.ID) bool
	if has != nil {
		applies = func(langs ...language.ID) bool { return slices.ContainsFunc(langs, has) }
	}
	ids := delegated.WholeRepoIDs(cfg.Analysis(), sources, applies)
	sess.opts.Meta.Deferred = strings.Join(ids, ", ")
	return nil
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
