package gate

import (
	"cmp"
	"context"
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/run"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/overlay"
)

type (
	Executor func(ctx context.Context, opts run.Options, plan gateplan.Plan) report.Report

	Collaborators struct {
		OpenRepository func() (*vcs.Repository, error)
		LoadConfig     func(root string) (*projectfile.File, error)
		Binary         string
		ScratchRoot    string
		Overlays       string
		Execute        Executor
		Linter         golangcilint.Selection
	}

	session struct {
		root      string
		commonDir string
		branch    string
		stage     gateplan.Stage
		settings  gatecfg.Settings
		layers    map[gatecfg.Key]gatecfg.Layer
		plan      gateplan.Plan
		opts      run.Options
	}
)

func unjudged(action string, err error) error {
	return fmt.Errorf("%w: %s: %w", command.ErrUnjudged, action, err)
}

func prepare(deps Collaborators, judge judgement, branch, rng string) (session, error) {
	repo, err := deps.OpenRepository()
	if err != nil {
		return session{}, unjudged("open repository", err)
	}
	sess := session{root: repo.Root(), branch: branch, stage: gateplan.Stage(judge.stage)}
	if sess.commonDir, err = vcs.CommonDir(sess.root); err != nil {
		return session{}, unjudged("find the git directory", err)
	}
	file, err := deps.LoadConfig(sess.root)
	if err != nil {
		return session{}, unjudged("load config", err)
	}
	if file == nil {
		file = &projectfile.File{}
	}
	sess.settings = file.Gate.Settings()
	if judge.failOn != "" {
		sess.settings.FailOn = judge.failOn
	}
	if sess.branch == "" {
		if sess.branch, err = repo.CurrentBranch(); err != nil {
			return session{}, unjudged("read the branch", err)
		}
	}
	target, err := resolveTarget(sess.root, judge.target, sess.settings.Target)
	if err != nil {
		return session{}, err
	}
	sess.settings.Target = target
	rng = strings.TrimSpace(rng)
	sess.layers = judge.layers(file.Gate.Layers, rng)
	if rng == "" {
		rng = target + "..HEAD"
	}
	found := detectRoots(repo)
	var lint gateplan.GoLint
	if len(found.roots[language.Go]) > 0 {
		if lint, err = goLint(file, deps.Linter, repo); err != nil {
			return session{}, unjudged("decide the go lint step", err)
		}
		if !judge.selects("governance") && lint.CoveredBy != "" {
			lint.CoveredBy, lint.Covered = "", nil
			lint.Uncovered = gateplan.Origin{
				Layer: gatecfg.LayerFlag, Key: judge.dropKey("governance"),
			}
		}
	}
	input := gateplan.Input{
		Settings: sess.settings, Steps: file.Gate.Steps, Targets: file.Gate.Targets,
		Env: file.Gate.LayerEnvs, Disable: file.Gate.Disable,
		Roots: found.roots, Flutter: found.flutter, GoWork: found.goWork, Range: rng,
		Delegated:  delegatedIDs(file),
		Scope:      cmp.Or(gateplan.Scope(judge.scope), judge.byDefault),
		Stage:      sess.stage,
		HasOverlay: len(overlay.Specs(nil, deps.Overlays)) > 0,
		GoLint:     lint,
		Layers:     sess.layers,
	}
	if sess.plan, err = judge.planned(input); err != nil {
		return session{}, err
	}
	sess.opts = sess.options(deps, rng)
	err = sess.deferLinters(file, repo, found.has)
	return sess, err
}
