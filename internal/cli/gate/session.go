package gate

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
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

	judgement struct {
		target string
		failOn string
		steps  []string
		skips  []string
	}

	session struct {
		root      string
		commonDir string
		branch    string
		settings  gatecfg.Settings
		layers    map[gatecfg.Key]gatecfg.Layer
		plan      gateplan.Plan
		opts      run.Options
	}
)

func (judge *judgement) bind(fs *flag.FlagSet, targetFlag string) {
	fs.StringVar(
		&judge.target,
		targetFlag,
		"",
		"target branch `REF` (default: gate.target, else main, else master)",
	)
	fs.StringVar(
		&judge.failOn,
		"fail-on",
		"",
		"lowest governance severity that fails (default: any finding) `info|warning|error`",
	)
	fs.Var(flags.NewRepeatable(&judge.steps), "step", "run only this step `ID` (repeatable)")
	fs.Var(flags.NewRepeatable(&judge.skips), "skip", "skip this step `ID` (repeatable)")
}

func (judge judgement) check() error {
	if err := finding.ValidateSeverityName(judge.failOn); err != nil {
		return fmt.Errorf("%w: --fail-on: %w", command.ErrUsage, err)
	}
	return nil
}

func (judge judgement) layers(
	recorded map[gatecfg.Key]gatecfg.Layer, rng string,
) map[gatecfg.Key]gatecfg.Layer {
	layers := maps.Clone(recorded)
	if layers == nil {
		layers = map[gatecfg.Key]gatecfg.Layer{}
	}
	for key, isFlagged := range map[gatecfg.Key]bool{
		gatecfg.KeyFailOn: judge.failOn != "",
		gatecfg.KeyTarget: judge.target != "",
		gatecfg.KeyRange:  rng != "",
	} {
		if isFlagged {
			layers[key] = gatecfg.LayerFlag
		}
	}
	return layers
}

func (judge judgement) selects(id string) bool {
	return !slices.Contains(judge.skips, id) &&
		(len(judge.steps) == 0 || slices.Contains(judge.steps, id))
}

func (judge judgement) dropKey(id string) gatecfg.Key {
	if slices.Contains(judge.skips, id) {
		return gatecfg.KeySkip
	}
	return gatecfg.KeyStep
}

func unjudged(action string, err error) error {
	return fmt.Errorf("%w: %s: %w", command.ErrUnjudged, action, err)
}

func prepare(deps Collaborators, judge judgement, branch, rng string) (session, error) {
	repo, err := deps.OpenRepository()
	if err != nil {
		return session{}, unjudged("open repository", err)
	}
	sess := session{root: repo.Root(), branch: branch}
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
		HasOverlay: len(overlay.Specs(nil, deps.Overlays)) > 0,
		GoLint:     lint,
		Layers:     sess.layers,
	}
	if sess.plan, err = judge.planned(input); err != nil {
		return session{}, err
	}
	sess.opts = sess.options(deps, rng)
	return sess, nil
}
